package cmnt

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

type (
	Export map[string]bool
)

const Filename = "-zipcomment.txt"

// Unique checks the destination path against an export map.
// The map contains a unique collection of previously used destination
// paths, to avoid creating duplicate text filenames while using the
// SaveName config.
func (e Export) Unique(zipPath, dest string) string {
	base := filepath.Base(zipPath)
	name := strings.TrimSuffix(base, filepath.Ext(base)) + Filename

	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		name = strings.ToLower(name)
	}

	path := e.Find(filepath.Join(dest, name))
	e[path] = true

	return path
}

// Find searches for the name in the export map.
// If no matches exist, the name is unique and returned.
// Otherwise find attempts to append a `_1` suffix to the
// name. If the name already has this suffix, the digit
// is incrementally increased until a unique name is returned.
func (e Export) Find(name string) string {
	if !e[name] {
		return name
	}

	const maximum = 9999
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	i := 1

	if a := strings.Split(base, "_"); len(a) > 1 {
		n, err := strconv.Atoi(a[len(a)-1])
		if err == nil {
			i = n + 1
			base = strings.Join(a[:len(a)-1], "_")
		}
	}

	for ; i <= maximum; i++ {
		s := base + "_" + strconv.Itoa(i) + ext
		if !e[s] {
			return s
		}
	}

	return ""
}

// ExportName returns a text file path for the Export config.
func ExportName(path string) string {
	if path == "" {
		return ""
	}

	return strings.TrimSuffix(path, filepath.Ext(path)) + Filename
}

// Self returns the path for the zipcmt executable.
func Self() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		const format = "self error: %w"

		return "", fmt.Errorf(format, err)
	}

	return exe, nil
}

// ExtValid checks that the named file is a supported archive.
//
// Supported extensions: .zip, .arc, .pak, .arj, .dms, .lha, .lzh, .rar, .wrp, and .zoo.
func ExtValid(name string) bool {
	switch filepath.Ext(strings.ToLower(name)) {
	case ".zip", ".arc", ".pak", ".arj", ".dms", ".lha", ".lzh", ".rar", ".wrp", ".zoo":
		return true
	default:
		return false
	}
}
