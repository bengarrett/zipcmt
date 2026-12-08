// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package app is a viewer and an extractor of zip archive comments.
package app

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/bengarrett/retrotxtgo/byter"
	"github.com/bengarrett/sauce"
	"github.com/bengarrett/zipcmt/internal/arc"
	"github.com/bengarrett/zipcmt/internal/arj"
	"github.com/bengarrett/zipcmt/internal/cmnt"
	"github.com/bengarrett/zipcmt/internal/dms"
	"github.com/bengarrett/zipcmt/internal/lha"
	"github.com/bengarrett/zipcmt/internal/rar"
	"github.com/bengarrett/zipcmt/internal/zoo"
	humanize "github.com/dustin/go-humanize"
	"github.com/gookit/color"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
)

// Archive bits of supported archive formats to scan.
// A zero value scans all supported formats.
type Archive uint8

const (
	ZIP Archive = 1 << iota // .zip
	ARC                     // .arc, .pak
	ARJ                     // .arj
	DMS                     // .dms
	LHA                     // .lha, .lzh
	RAR                     // .rar
	ZOO                     // .zoo
)

const (
	aarc = ".arc"
	aarj = ".arj"
	adms = ".dms"
	alha = ".lha"
	alzh = ".lzh"
	apak = ".pak"
	arar = ".rar"
	azip = ".zip"
	azoo = ".zoo"
)

// Config zipcmt to walk one or more directories.
type Config struct {
	internal

	Dirs      []string // Dirs are the directory paths to walk.
	SaveName  string   // SaveName is an optional directory path to save any found comments as uniquely named text files.
	Archives  Archive  // Archives limits scanning to specific archive formats (0 scans all).
	Scan      string   // Deprecated: Use Archives instead.
	Dupes     bool     // Dupes shows all comments, including duplicates found in multiple zips.
	Export    bool     // Export the comments as text files stored alongside the source zip files.
	Log       bool     // Log creates a logfile for debugging.
	Overwrite bool     // Overwrite any previously exported comment text files.
	Now       bool     // Now ignores the zip file last modification date.
	NoWalk    bool     // NoWalk ignores all subdirectories while scanning for zip archives.
	Raw       bool     // Raw uses the original comment text encoding instead of Unicode.
	Regular   bool     // Regular files only.
	Print     bool     // Print found comments to stdout.
	Quiet     bool     // Quiet suppresses the scan activity feedback to stdout.
	Zips      int      // Zips is the number of zip files scanned.
	Cmmts     int      // Cmmts is the number of zip comments found.
}

type internal struct {
	test    bool
	log     string
	names   uint
	saved   int
	exports cmnt.Export
	hashes  hash
	timer   time.Time
}

// SetLog sets the full path to a new log file with a name based on the current date and time.
func (i *internal) SetLog() {
	i.log = logName()
}

// SetTest toggles the unit test mode flag.
func (i *internal) SetTest() {
	i.test = true
}

// SetTimer initializes a timer for process time.
func (i *internal) SetTimer() {
	i.timer = time.Now()
}

// LogName returns the full path to the log file.
func (i *internal) LogName() string {
	return i.log
}

// Timer returns the time since the SetTimer was triggered.
func (i *internal) Timer() time.Duration {
	return time.Since(i.timer)
}

type (
	hash map[[32]byte]bool
	save struct {
		name string
		src  string
		cmmt string
		mod  time.Time
		ow   bool
	}
)

var (
	ErrDirExist = errors.New("directory does not exist")
	ErrFlag     = errors.New("this option is used after a directory, it must be placed before any directories are listed")
	ErrIsFile   = errors.New("directory is a file")
	ErrLog      = errors.New("log name not set")
	ErrMissing  = errors.New("directory cannot be found")
	ErrPath     = errors.New("directory path cannot be found or points to a file")
	ErrPerm     = errors.New("directory access is blocked due to its permissions")
	ErrRead     = errors.New("skip named zip file due to read error")
	ErrScan     = errors.New("unsupported archive type")
	ErrValid    = errors.New("the operating system reports this directory is invalid")
)

// Read the named archive and return its comment.
// The raw bool will return the comment in its original legacy encoding.
// Otherwise the comment is returned as Unicode text.
//
// Supported extensions: .zip, .arc, .arj, .lha, .lzh, .pak, .rar, and .zoo.
//
// For performance, archive types are matched by file extension only,
// without magic-byte detection.
func Read(name string, raw bool) (string, error) {
	cmmt, err := readRaw(name)
	if err != nil {
		return "", ErrRead
	}

	return decodeRaw(name, cmmt, raw)
}

// ReadBytes reads an archive comment from an in-memory byte slice
// and is used for WASM support.
// The archive format is selected by the file extension of name.
func ReadBytes(name string, data []byte, raw bool) (string, error) {
	cmmt, err := readRawBytes(name, data)
	if err != nil {
		return "", ErrRead
	}

	return decodeRaw(name, cmmt, raw)
}

func decodeRaw(name, cmmt string, raw bool) (string, error) {
	if cmmt == "" {
		return "", nil
	}

	const prefix = "TORRENTZIPPED-"
	if strings.HasPrefix(cmmt, prefix) {
		return "", nil
	}

	if strings.TrimSpace(cmmt) == "" {
		return "", nil
	}

	if raw {
		return cmmt, nil
	}

	// Amiga DMS banners use 8-bit CSI (0x9B) instead of 7-bit ESC [.
	if filepath.Ext(strings.ToLower(name)) == adms {
		cmmt = strings.ReplaceAll(cmmt, "\x9b\x9b", "\x9b")
		cmmt = strings.ReplaceAll(cmmt, "\x9b", "\x1b[")
		cmmt = strings.TrimPrefix(cmmt, "\x0c")
	}

	p := []byte(cmmt)
	if ok := sauce.Contains(p); ok {
		cmmt = string(sauce.Trim(p))
	}
	// Strip DOS Ctrl-Z (0x1A) EOF marker and any trailing sector padding.
	if before, _, ok := strings.Cut(cmmt, "\x1a"); ok {
		cmmt = before
	}

	if hasHighBytes(cmmt) && utf8.ValidString(cmmt) {
		return cmmt, nil
	}

	if decoded := tryShiftJIS([]byte(cmmt)); decoded != "" {
		return decoded, nil
	}

	b, err := byter.Decode(charmap.CodePage437, cmmt)
	if err != nil {
		return "", fmt.Errorf("codepage 437 decoder: %w", err)
	}

	return string(b), nil
}

func readRawBytes(name string, data []byte) (string, error) {
	br := bytes.NewReader(data)
	switch filepath.Ext(strings.ToLower(name)) {
	case aarc, apak:
		cmmt, err := arc.Read(br)
		if err != nil {
			return "", fmt.Errorf("read arc: %w", err)
		}
		return cmmt, nil
	case aarj:
		cmmt, err := arj.Read(br)
		if err != nil {
			return "", fmt.Errorf("read arj: %w", err)
		}
		return cmmt, nil
	case adms:
		cmmt, err := dms.Read(br)
		if err != nil {
			return "", fmt.Errorf("read dms: %w", err)
		}
		return cmmt, nil
	case alha, alzh:
		cmmt, err := lha.Read(br)
		if err != nil {
			return "", fmt.Errorf("read lha: %w", err)
		}
		return cmmt, nil
	case arar:
		cmmt, err := rar.Read(br)
		if err != nil {
			return "", fmt.Errorf("read rar: %w", err)
		}
		return cmmt, nil
	case azoo:
		cmmt, err := zoo.Read(br)
		if err != nil {
			return "", fmt.Errorf("read zoo: %w", err)
		}
		return cmmt, nil
	default:
		r, err := zip.NewReader(br, int64(len(data)))
		if err != nil {
			return "", fmt.Errorf("open zip: %w", err)
		}

		return r.Comment, nil
	}
}

func readRaw(name string) (string, error) {
	switch filepath.Ext(strings.ToLower(name)) {
	case aarc, apak:
		cmmt, err := arc.ReadFile(name)
		if err != nil {
			return "", fmt.Errorf("read arc: %w", err)
		}
		return cmmt, nil
	case aarj:
		cmmt, err := arj.ReadFile(name)
		if err != nil {
			return "", fmt.Errorf("read arj: %w", err)
		}
		return cmmt, nil
	case adms:
		cmmt, err := dms.ReadFile(name)
		if err != nil {
			return "", fmt.Errorf("read dms: %w", err)
		}
		return cmmt, nil
	case alha, alzh:
		cmmt, err := lha.ReadFile(name)
		if err != nil {
			return "", fmt.Errorf("read lha: %w", err)
		}
		return cmmt, nil
	case arar:
		cmmt, err := rar.ReadFile(name)
		if err != nil {
			return "", fmt.Errorf("read rar: %w", err)
		}
		return cmmt, nil
	case azoo:
		cmmt, err := zoo.ReadFile(name)
		if err != nil {
			return "", fmt.Errorf("read zoo: %w", err)
		}
		return cmmt, nil
	default:
		r, err := zip.OpenReader(name)
		if err != nil {
			return "", fmt.Errorf("open zip: %w", err)
		}
		defer r.Close()

		return r.Comment, nil
	}
}

func hasHighBytes(s string) bool {
	for i := range len(s) {
		if s[i] >= utf8.RuneSelf {
			return true
		}
	}

	return false
}

// tryShiftJIS decodes b as Shift-JIS if it is valid Shift-JIS containing
// more full-width Japanese runes (Hiragana, Katakana, CJK) than half-width
// katakana (0xFF61..0xFF9F, which overlaps CP437 box-drawing 0xA1..0xDF).
func tryShiftJIS(b []byte) string {
	const (
		katakanaStart = 0x30A0
		katakanaEnd   = 0x30FF
		halfKataStart = 0xFF61
		halfKataEnd   = 0xFF9F
		minFullWidth  = 2
	)

	hasHigh := false
	for _, c := range b {
		if c >= utf8.RuneSelf {
			hasHigh = true
			break
		}
	}
	if !hasHigh {
		return ""
	}

	decoded, err := japanese.ShiftJIS.NewDecoder().Bytes(b)
	if err != nil {
		return ""
	}

	var fullWidth, halfWidth int
	for _, r := range string(decoded) {
		if r == utf8.RuneError {
			return ""
		}
		if unicode.In(r, unicode.Hiragana, unicode.Han) || (r >= katakanaStart && r <= katakanaEnd) {
			fullWidth++
		} else if r >= halfKataStart && r <= halfKataEnd {
			halfWidth++
		}
	}
	if fullWidth >= minFullWidth && fullWidth > halfWidth {
		return string(decoded)
	}

	return ""
}

// WalkDirs walks the directories provided by the Arg slice for zip archives to extract any found comments.
func (c *Config) WalkDirs() {
	c.init()

	// sanitize the export directory
	err := c.Clean()
	if err != nil {
		c.Error(err)
		return
	}

	// walk through the directories provided
	for _, root := range c.Dirs {
		_ = c.WalkDir(root)
	}
}

// WalkDir walks the root directory for zip archives and to extract any found comments.
// The returned error is only used for testing purposes.
func (c *Config) WalkDir(root string) error { //nolint: cyclop,funlen,gocognit
	c.init()

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrPermission) {
				// skip permission errors for subdirectories
				// but return an error if the root is inaccessible
				if root != path {
					return nil
				}
			}

			return err
		}

		// skip directories and non-zip files
		if d.IsDir() {
			if c.NoWalk && path != root {
				return filepath.SkipDir
			}

			return nil
		}
		if !c.validExt(d.Name()) {
			return nil
		}
		// if flag is set, skip non-regular files such as symlinks
		if c.Regular && !d.Type().IsRegular() {
			return nil
		}

		c.Zips++
		if !c.test && !c.Print && !c.Quiet {
			fmt.Fprint(os.Stdout, "\r", color.Secondary.Sprint("Scanned "),
				color.Primary.Sprintf("%d archives", c.Zips))
		}
		// read zip file comment
		cmmt, err := Read(path, c.Raw)
		if err != nil {
			if !errors.Is(err, ErrRead) {
				c.Error(err)
			}
			return nil
		}
		if cmmt == "" {
			return nil
		}
		// hash the comment
		if !c.Dupes {
			hash := sha256.Sum256([]byte(strings.TrimSpace(cmmt)))
			if c.hashes[hash] {
				return nil
			}
			c.hashes[hash] = true
		}
		c.Cmmts++
		// print the comment
		fmt.Fprint(os.Stdout, c.Separator(path))
		if c.Print {
			stdout(cmmt)
		}
		// save the comment to a text file
		c.comment(d, cmmt, path)
		return err
	})

	errs := walkErrs(root, err)
	if errs != nil {
		color.Error.Tips(fmt.Sprint(errs))
	}
	if err != nil {
		return fmt.Errorf("walk dir %w: %s", err, root)
	}

	return nil
}

func walkErrs(root string, err error) error {
	if _, ok := errors.AsType[*os.PathError](err); ok {
		if strings.HasPrefix(root, "-") {
			return fmt.Errorf("%w: %s", ErrFlag, root)
		}
	}

	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %s", ErrDirExist, root)
	}

	if errors.Is(err, fs.ErrPermission) {
		f, err := os.Stat(root)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrPerm, root)
		}
		return fmt.Errorf("%w: %s, %s", ErrPerm, f.Mode(), root)
	}
	if err != nil {
		const format = "walk directory: %s, %w %T"
		return fmt.Errorf(format, root, err, err)
	}

	return nil
}

// Clean the syntax and check the usability of the SaveName directory path and Scan filter.
func (c *Config) Clean() error {
	if c.Archives == 0 && c.Scan != "" {
		a, err := ParseArchives(c.Scan)
		if err != nil {
			return err
		}
		c.Archives = a
	}

	const format = "%s: export %w"
	name := c.SaveName
	if name == "" {
		return nil
	}

	name = filepath.Clean(name)
	before, _, _ := strings.Cut(name, string(filepath.Separator))
	if before == "~" {
		dir, err := os.UserHomeDir()
		if err != nil {
			return fmt.Errorf(format, name, err)
		}
		name = strings.Replace(name, "~", dir, 1)
	}

	s, err := os.Stat(name)
	if errors.Is(err, fs.ErrInvalid) {
		return fmt.Errorf(format, name, ErrValid)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf(format, name, ErrMissing)
	}
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Errorf(format, name, ErrPerm)
	}
	if err != nil {
		return fmt.Errorf(format, name, err)
	}
	if !s.IsDir() {
		return fmt.Errorf(format, name, ErrIsFile)
	}

	c.SaveName = name
	return nil
}

// Separator prints and stylises the named file.
func (c *Config) Separator(name string) string {
	if !c.Print || c.Quiet {
		return ""
	}

	width := separatorWidth()
	const pointer = " \u2500\u2500 "
	dir, err := os.UserHomeDir()
	if err == nil {
		prefix := dir + string(os.PathSeparator)
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			name = "~" + string(os.PathSeparator) + rest
		}
	}

	l := utf8.RuneCountInString(pointer) + utf8.RuneCountInString(name)
	if l >= width {
		return fmt.Sprintf("\n%s%s\n", color.Secondary.Sprint(pointer), name)
	}

	rule := strings.Repeat("\u2500", width-l) + "\u2510"
	return fmt.Sprintf("\n%s%s %s\n", color.Secondary.Sprint(pointer), name, color.Secondary.Sprint(rule))
}

func separatorWidth() int {
	const (
		defaultWidth = 78
		margin       = 2
	)
	if w := termWidth(); w > margin {
		return min(w-margin, defaultWidth)
	}
	if cols := os.Getenv("COLUMNS"); cols != "" {
		w, err := strconv.Atoi(cols)
		if err == nil && w > margin {
			return min(w-margin, defaultWidth)
		}
	}

	return defaultWidth
}

// Status summarizes the zip files scan.
func (c *Config) Status() string {
	if c.Log {
		if c.SaveName != "" {
			s := fmt.Sprintf("Saved %d comments from %d finds", c.saved, c.Cmmts)
			_ = c.WriteLog(s)
		}
		s := fmt.Sprintf("Scan finished, time taken: %s", c.Timer())
		_ = c.WriteLog(s)
	}

	if c.Quiet {
		return ""
	}

	a, cm, unq := "archive", "comment", ""
	if c.Zips != 1 {
		a += "s"
	}
	if c.Cmmts != 1 {
		cm += "s"
	}
	if !c.Dupes {
		unq = "unique "
	}
	s := "\n"
	if !c.test && !c.Print {
		s = "\r"
	}
	s += color.Secondary.Sprint("Scanned ") +
		color.Primary.Sprintf("%d %s", c.Zips, a)
	if c.SaveName != "" && c.saved != c.Cmmts {
		s += color.Secondary.Sprint(", saved ") +
			color.Primary.Sprintf("%d text files", c.saved)
	}
	s += color.Secondary.Sprint(" and found ") +
		color.Primary.Sprintf("%d %s%s", c.Cmmts, unq, cm)
	if !c.test {
		s += color.Secondary.Sprint(", taking ") +
			color.Primary.Sprintf("%s", c.Timer()) + "\n"
	}

	return s
}

// init initialise the Config maps.
func (c *Config) init() {
	if c.exports == nil {
		c.exports = make(cmnt.Export)
	}
	if c.hashes == nil {
		c.hashes = make(hash)
	}
	if c.Archives == 0 && c.Scan != "" {
		a, err := ParseArchives(c.Scan)
		if err == nil {
			c.Archives = a
		}
	}
}

func (c *Config) validExt(name string) bool {
	if c.Archives == 0 {
		return cmnt.ExtValid(name)
	}

	switch filepath.Ext(strings.ToLower(name)) {
	case azip:
		return c.Archives&ZIP != 0
	case aarc, apak:
		return c.Archives&ARC != 0
	case aarj:
		return c.Archives&ARJ != 0
	case adms:
		return c.Archives&DMS != 0
	case alha, alzh:
		return c.Archives&LHA != 0
	case arar:
		return c.Archives&RAR != 0
	case azoo:
		return c.Archives&ZOO != 0
	default:
		return false
	}
}

// ParseArchives parses a comma-separated list of archive format names
// (zip, arc, pak, arj, lha, lzh, rar, zoo, or all) into an Archive bitmask.
func ParseArchives(s string) (Archive, error) {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" || strings.EqualFold(trimmed, "all") {
		return 0, nil
	}

	var mask Archive
	for part := range strings.SplitSeq(trimmed, ",") {
		key := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(part)), ".")
		switch key {
		case "":
			continue
		case "zip":
			mask |= ZIP
		case "arc", "pak":
			mask |= ARC
		case "arj":
			mask |= ARJ
		case "dms":
			mask |= DMS
		case "lha", "lzh":
			mask |= LHA
		case "rar":
			mask |= RAR
		case "zoo":
			mask |= ZOO
		default:
			return 0, fmt.Errorf("%w: %s", ErrScan, part)
		}
	}

	return mask, nil
}

// lastMod preserves the zip file's last modification date.
func (c *Config) lastMod(file fs.DirEntry) time.Time {
	zero := time.Date(0o001, 1, 1, 0o0, 0o0, 0o0, 0o0, time.UTC)
	if c.Now {
		return zero
	}

	i, err := file.Info()
	if err != nil {
		c.Error(err)
		return zero
	}

	return i.ModTime()
}

// save a zip cmmt to the file path.
// Unless the overwrite argument is set, any previous cmmt text files are skipped.
func (c *Config) save(dat save) bool {
	// name, cmmt string, mod time.Time, ow bool
	if dat.cmmt == "" {
		return false
	}

	if !dat.ow {
		file, err := os.Stat(dat.name)
		if err == nil {
			s := max(file.Size(), 0)
			size := humanize.Bytes(uint64(s))
			const format = "export skipped, file already exists: %s (%s)"
			info := fmt.Sprintf(format, dat.name, size)
			color.Info.Tips(info)
			_ = c.WriteLog(fmt.Sprintf("SKIP (exists): %s (%s)", dat.name, size))
			return false
		}
	}

	dst, err := os.Create(dat.name)
	if err != nil {
		c.Error(fmt.Errorf("%s: %w", dat.name, err))
		return false
	}
	// Defer Chtimes before Close so the file is closed first;
	// on Windows, closing an open handle can fail Chtimes or overwrite the mtime.
	if !dat.mod.IsZero() {
		defer func() {
			err := os.Chtimes(dat.name, time.Now(), dat.mod)
			if err != nil {
				c.Error(fmt.Errorf("%s: %w", dat.name, err))
			}
		}()
	}
	defer dst.Close()
	if dat.cmmt[len(dat.cmmt)-1:] != "\n" {
		dat.cmmt += "\n"
	}

	const size = 4 * 1024
	buf := make([]byte, size)
	_, err = io.CopyBuffer(dst, strings.NewReader(dat.cmmt), buf)
	if err != nil {
		c.Error(fmt.Errorf("%s: %w", dat.name, err))
		return false
	}

	return true
}

func (c *Config) comment(d fs.DirEntry, cmmt, path string) {
	// save the comment to a text file
	dat := save{
		name: "",
		src:  path,
		cmmt: cmmt,
		mod:  c.lastMod(d),
		ow:   c.Overwrite,
	}

	if c.Export {
		dat.name = cmnt.ExportName(path)
		if c.save(dat) {
			_ = c.WriteLog("SAVED: " + dat.name + " " + humanize.Bytes(uint64(len(cmmt))))
			c.saved++
		}
	}

	if c.SaveName != "" {
		dat.name = c.exports.Unique(path, c.SaveName)
		c.names += uint(len(dat.name))
		if c.save(dat) {
			_ = c.WriteLog(fmt.Sprintf("SAVED: %s (%s) << %s",
				dat.name, humanize.Bytes(uint64(len(cmmt))), path))
			c.saved++
		}
	}
}

// stdout prints the cmmt with an ANSI reset command.
func stdout(cmmt string) {
	const resetCmd = "\033[0m"
	fmt.Fprintf(os.Stdout, "%s%s\n", cmmt, resetCmd)
}
