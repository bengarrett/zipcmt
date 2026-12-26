// © Ben Garrett https://github.com/bengarrett/zipcmt

//nolint:gochecknoglobals
package app_test

import (
	"archive/zip"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bengarrett/zipcmt/app"
	"github.com/gookit/color"
)

var testdata = filepath.Join("..", "testdata")

func TestMain(m *testing.M) {
	color.Enable = false
	os.Exit(m.Run())
}

func testf(t *testing.T, name string) string {
	t.Helper()

	return filepath.Join(testdata, name)
}

func TestConfig_Clean(t *testing.T) {
	t.Parallel()
	type fields struct {
		SaveName  string
		Export    bool
		Dupes     bool
		Overwrite bool
		Raw       bool
		Print     bool
		Quiet     bool
		zips      int
		cmmts     int
	}
	tests := []struct {
		name    string
		fields  fields
		wantErr bool
	}{
		{"empty", fields{}, false},
		{"missing", fields{SaveName: "/no/such/directory"}, true},
		{"file", fields{SaveName: testf(t, "test.txt")}, true},
		{"dir", fields{SaveName: testdata}, false},
		{"home", fields{SaveName: "~"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &app.Config{
				SaveName:  tt.fields.SaveName,
				Export:    tt.fields.Export,
				Dupes:     tt.fields.Dupes,
				Overwrite: tt.fields.Overwrite,
				Raw:       tt.fields.Raw,
				Print:     tt.fields.Print,
				Quiet:     tt.fields.Quiet,
			}
			c.Zips = tt.fields.zips
			c.Cmmts = tt.fields.cmmts
			if err := c.Clean(); (err != nil) != tt.wantErr {
				t.Errorf("Config.Clean() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfig_Scans(t *testing.T) {
	t.Parallel()
	type fields struct {
		SaveName  string
		Export    bool
		Dupes     bool
		Overwrite bool
		Raw       bool
		Print     bool
		Quiet     bool
		zips      int
		cmmts     int
	}
	tests := []struct {
		name    string
		fields  fields
		root    string
		wantErr bool
	}{
		{"no root", fields{}, "", true},
		{"bad root", fields{}, filepath.Join(testdata, "missing"), true},
		{"test dir", fields{Dupes: true}, testdata, false},
		{"exportdir", fields{Dupes: true, SaveName: t.TempDir()}, testdata, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := &app.Config{
				SaveName:  tt.fields.SaveName,
				Export:    tt.fields.Export,
				Dupes:     tt.fields.Dupes,
				Overwrite: tt.fields.Overwrite,
				Raw:       tt.fields.Raw,
				Print:     tt.fields.Print,
				Quiet:     tt.fields.Quiet,
			}
			c.Zips = tt.fields.zips
			c.Cmmts = tt.fields.cmmts
			if err := c.WalkDir(tt.root); (err != nil) != tt.wantErr {
				t.Errorf("Config.Scans() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfig_separator(t *testing.T) {
	t.Parallel()
	type fields struct {
		SaveName  string
		Export    bool
		Dupes     bool
		Overwrite bool
		Raw       bool
		Print     bool
		Quiet     bool
		zips      int
		cmmts     int
	}
	tests := []struct {
		name   string
		fields fields
		fname  string
		want   string
	}{
		{"empty", fields{}, "", ""},
		{
			"print",
			fields{Print: true},
			"somefile.zip", "── somefile.zip ──────────────────────────────────────────────────────────────┐",
		},
		{"quiet", fields{Print: true, Quiet: true}, "somefile.zip", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := app.Config{
				SaveName:  tt.fields.SaveName,
				Export:    tt.fields.Export,
				Dupes:     tt.fields.Dupes,
				Overwrite: tt.fields.Overwrite,
				Raw:       tt.fields.Raw,
				Print:     tt.fields.Print,
				Quiet:     tt.fields.Quiet,
			}
			c.Zips = tt.fields.zips
			c.Cmmts = tt.fields.cmmts
			if got := strings.TrimSpace(c.Separator(tt.fname)); got != tt.want {
				t.Errorf("Config.Separator() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfig_Status(t *testing.T) {
	t.Parallel()
	type fields struct {
		SaveName  string
		Export    bool
		Dupes     bool
		Overwrite bool
		Raw       bool
		Print     bool
		Quiet     bool
		zips      int
		cmmts     int
	}
	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{"none", fields{}, "Scanned 0 archives and found 0 unique comments"},
		{"one", fields{zips: 1, cmmts: 1}, "Scanned 1 archive and found 1 unique comment"},
		{"multi", fields{zips: 5, cmmts: 2}, "Scanned 5 archives and found 2 unique comments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			c := app.Config{
				SaveName:  tt.fields.SaveName,
				Export:    tt.fields.Export,
				Dupes:     tt.fields.Dupes,
				Overwrite: tt.fields.Overwrite,
				Raw:       tt.fields.Raw,
				Print:     tt.fields.Print,
				Quiet:     tt.fields.Quiet,
			}
			c.Zips = tt.fields.zips
			c.Cmmts = tt.fields.cmmts
			c.SetTest()
			if got := strings.TrimSpace(c.Status()); got != tt.want {
				t.Errorf("Config.Status() = \ngot:  %v,\nwant: %v", got, tt.want)
			}
		})
	}
}

func TestNoWalk(t *testing.T) {
	t.Parallel()

	c := &app.Config{
		NoWalk: true,
		Quiet:  true,
	}
	c.SetTest()
	if err := c.WalkDir(testdata); err != nil {
		t.Fatalf("WalkDir() error = %v", err)
	}
	if c.Zips != 2 {
		t.Errorf("WalkDir() Zips = %d, want 2", c.Zips)
	}
	if c.Cmmts != 1 {
		t.Errorf("WalkDir() Cmmts = %d, want 1", c.Cmmts)
	}
}

func TestWalkDirsBadSave(t *testing.T) {
	t.Parallel()

	c := &app.Config{
		Dirs:     []string{testdata},
		SaveName: "/no/such/directory",
		Quiet:    true,
	}
	c.SetTest()
	c.WalkDirs()
	if c.Zips != 0 {
		t.Errorf("WalkDirs() Zips = %d, want 0", c.Zips)
	}
}

func TestSep(t *testing.T) {
	t.Parallel()

	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("cannot determine home dir:", err)
	}

	c := &app.Config{Print: true}
	sibling := home + "jamin" + string(os.PathSeparator) + "file.zip"
	got := c.Separator(sibling)
	if strings.Contains(got, "~jamin") {
		t.Errorf("Separator(%q) corrupted sibling path: %q", sibling, got)
	}
}

func TestSave(t *testing.T) {
	t.Parallel()

	out := t.TempDir()
	c := &app.Config{
		SaveName: out,
		Quiet:    true,
	}
	c.SetTest()
	if err := c.WalkDir(testdata); err != nil {
		t.Fatalf("WalkDir() error = %v", err)
	}

	saved := filepath.Join(out, "test-with-comment-zipcomment.txt")
	info, err := os.Stat(saved)
	if err != nil {
		t.Fatalf("saved file missing: %v", err)
	}
	if info.Size() == 0 {
		t.Errorf("saved file is empty")
	}

	// Second run without Overwrite should skip the existing file.
	c2 := &app.Config{
		SaveName:  out,
		Overwrite: false,
		Quiet:     true,
	}
	c2.SetTest()
	if err := c2.WalkDir(testdata); err != nil {
		t.Fatalf("second WalkDir() error = %v", err)
	}

	// Third run with Overwrite and Now should rewrite the file.
	c3 := &app.Config{
		SaveName:  out,
		Overwrite: true,
		Now:       true,
		Quiet:     true,
	}
	c3.SetTest()
	if err := c3.WalkDir(testdata); err != nil {
		t.Fatalf("third WalkDir() error = %v", err)
	}
}

func makeZip(t *testing.T, name, comment string) string {
	t.Helper()

	p := filepath.Join(t.TempDir(), name)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	if err := w.SetComment(comment); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	return p
}

func TestReadModes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		comment string
		raw     bool
		want    string
	}{
		{"raw", "hello\xfe", true, "hello\xfe"},
		{"torrentzip", "TORRENTZIPPED-12345678", false, ""},
		{"whitespace", "   \r\n\t  ", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := makeZip(t, tt.name+".zip", tt.comment)
			got, err := app.Read(p, tt.raw)
			if err != nil {
				t.Fatalf("Read() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestWriteLog(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmp)
	t.Setenv("HOME", tmp)
	t.Setenv("LOCALAPPDATA", tmp)

	c := &app.Config{
		Log:      true,
		SaveName: tmp,
	}
	c.SetTimer()
	if err := c.WriteLog("test entry"); err != nil {
		t.Fatalf("WriteLog() error = %v", err)
	}
	logPath := c.LogName()
	if logPath == "" {
		t.Fatal("LogName() is empty after WriteLog")
	}

	root, err := os.OpenRoot(filepath.Dir(logPath))
	if err != nil {
		t.Fatalf("OpenRoot() error = %v", err)
	}
	defer root.Close()

	data, err := root.ReadFile(filepath.Base(logPath))
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "Zip Comment Log") || !strings.Contains(content, "test entry") {
		t.Errorf("unexpected log content: %q", content)
	}
	if c.Timer() <= 0 {
		t.Errorf("Timer() = %v, want > 0", c.Timer())
	}
}

func writeLHA(t *testing.T, filename string, comment []byte) string {
	t.Helper()

	const (
		extComment  = 0x3F
		extTail     = 2
		methodStart = 2
		methodEnd   = 7
		baseLen     = 26
		levelIdx    = 20
		level2      = 2
		extSizeOff  = 24
		filePerm    = 0o600
	)

	ext := make([]byte, 1+len(comment)+extTail)
	ext[0] = extComment
	copy(ext[1:], comment)
	binary.LittleEndian.PutUint16(ext[len(ext)-extTail:], 0)

	base := make([]byte, baseLen)
	totalLen := len(base) + len(ext)
	if totalLen < 0 || totalLen > math.MaxUint16 {
		t.Fatalf("header too large: %d", totalLen)
		return ""
	}
	extLen := len(ext)
	if extLen < 0 || extLen > math.MaxUint16 {
		t.Fatalf("ext header too large: %d", extLen)
		return ""
	}
	binary.LittleEndian.PutUint16(base[0:extTail], uint16(totalLen))
	copy(base[methodStart:methodEnd], "-lh5-")
	base[levelIdx] = level2
	binary.LittleEndian.PutUint16(base[extSizeOff:baseLen], uint16(extLen))

	data := make([]byte, 0, len(base)+len(ext)+extTail)
	data = append(data, base...)
	data = append(data, ext...)
	data = append(data, 0x00, 0x00)

	p := filepath.Join(t.TempDir(), filename)
	if err := os.WriteFile(p, data, filePerm); err != nil {
		t.Fatal(err)
	}

	return p
}

func TestReadLHA(t *testing.T) {
	t.Parallel()

	// Shift-JIS for "こんにちは"
	sjis := []byte{0x82, 0xB1, 0x82, 0xF1, 0x82, 0xC9, 0x82, 0xBF, 0x82, 0xCD}
	// CP437 box-drawing "───" (0xC4 repeated)
	cp437 := []byte{0xC4, 0xC4, 0xC4}

	tests := []struct {
		name    string
		file    string
		comment []byte
		raw     bool
		want    string
	}{
		{"sjis", "jp.lzh", sjis, false, "こんにちは"},
		{"cp437", "bbs.lha", cp437, false, "───"},
		{"raw", "raw.lha", sjis, true, string(sjis)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := writeLHA(t, tt.file, tt.comment)
			got, err := app.Read(p, tt.raw)
			if err != nil {
				t.Fatalf("Read() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReadBytes(t *testing.T) {
	t.Parallel()

	files := []struct {
		name string
		path string
		want string
	}{
		{"zip", filepath.Join("..", "testdata", "test-with-comment.zip"), "example test comment"},
		{"lha", filepath.Join("..", "testdata", "lha", "japanese.lzh"), "ジップコメント"},
		{"arj", filepath.Join("..", "testdata", "arj", "defacto2-txt.arj"), "defacto2.net"},
		{"rar", filepath.Join("..", "testdata", "rar", "rar5.rar"), "defacto2.net"},
		{"zoo", filepath.Join("..", "testdata", "zoo", "defacto2-txt.zoo"), "defacto2.net"},
	}

	for _, tt := range files {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			root, err := os.OpenRoot(filepath.Dir(tt.path))
			if err != nil {
				t.Fatal(err)
			}
			defer root.Close()

			data, err := root.ReadFile(filepath.Base(tt.path))
			if err != nil {
				t.Fatal(err)
			}
			got, err := app.ReadBytes(tt.path, data, false)
			if err != nil {
				t.Fatalf("ReadBytes() error = %v", err)
			}
			if !strings.Contains(got, tt.want) {
				t.Errorf("ReadBytes() = %q, want substring %q", got, tt.want)
			}
		})
	}
}

func Test_Read(t *testing.T) {
	t.Parallel()
	type fields struct {
		Save      string
		Export    bool
		Dupes     bool
		Overwrite bool
		Raw       bool
		Print     bool
		Quiet     bool
	}
	tests := []struct {
		name     string
		fields   fields
		fname    string
		wantCmmt bool
		wantErr  bool
	}{
		{"empty", fields{}, "", false, true},
		{"bad file", fields{}, "../missing/no_such_files.zip", false, true},
		{"no comment file", fields{}, testf(t, "test-no-comment.zip"), false, false},
		{"file with comment", fields{}, testf(t, "test-with-comment.zip"), true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotCmmt, err := app.Read(tt.fname, tt.fields.Raw)
			if (err != nil) != tt.wantErr {
				t.Errorf("Read() error = %v, wantErr %v", err, tt.wantErr)

				return
			}
			if len(gotCmmt) > 0 != tt.wantCmmt {
				t.Errorf("Read() = %v, want %v", gotCmmt, tt.wantCmmt)
			}
		})
	}
}

func TestSaveCaseCollision(t *testing.T) {
	t.Parallel()

	srcDir := t.TempDir()
	saveDir := t.TempDir()
	dirA := filepath.Join(srcDir, "a")
	dirB := filepath.Join(srcDir, "b")
	if err := os.MkdirAll(dirA, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dirB, 0o750); err != nil {
		t.Fatal(err)
	}

	writeZip := func(path, comment string) {
		t.Helper()
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		w := zip.NewWriter(f)
		if err := w.SetComment(comment); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}

	writeZip(filepath.Join(dirA, "Sample.zip"), "first comment")
	writeZip(filepath.Join(dirB, "sample.zip"), "second comment")

	c := &app.Config{
		SaveName: saveDir,
		Quiet:    true,
	}
	c.SetTest()
	if err := c.WalkDir(srcDir); err != nil {
		t.Fatalf("WalkDir() error = %v", err)
	}

	entries, err := os.ReadDir(saveDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("saved %d files, want 2", len(entries))
	}
}
