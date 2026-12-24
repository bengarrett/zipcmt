package main_test

import (
	"encoding/binary"
	"errors"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/gookit/color"
)

func buildCLI(t *testing.T) string {
	t.Helper()

	name := "zipcmt"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", bin, ".")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}
	return bin
}

func runCLI(t *testing.T, bin string, args ...string) (string, int) {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), bin, args...)
	out, err := cmd.CombinedOutput()
	clean := color.ClearCode(string(out))
	if err == nil {
		return clean, 0
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return clean, exitErr.ExitCode()
	}
	t.Fatalf("exec %v failed: %v", args, err)
	return "", -1
}

func TestCLI(t *testing.T) { //nolint:funlen
	t.Parallel()

	bin := buildCLI(t)
	tests := []struct {
		name        string
		args        []string
		wantCode    int
		wantContain []string
		wantAbsent  []string
	}{
		{"version", []string{"-q", "--version"}, 0, []string{"zipcmt v"}, nil},
		{"help", []string{"-h"}, 0, []string{"Usage:", "Saving:", "Filter:", "Comments:", "Misc:", "Info:"}, nil},
		{"no args", nil, 2, []string{"requires at least one directory"}, nil},
		{
			"default",
			[]string{"testdata"},
			0,
			[]string{"Scanned 24 archives", "6 unique comments", "example test comment"},
			nil,
		},
		{"all", []string{"-all", "testdata"}, 0, []string{"Scanned 24 archives", "20 comments"}, nil},
		{"norecursive", []string{"-norecursive", "testdata"}, 0, []string{"Scanned 2 archives", "1 unique comment"}, nil},
		{"quiet", []string{"-quiet", "testdata"}, 0, []string{"example test comment"}, []string{"Scanned"}},
		{
			"noprint",
			[]string{"-noprint", "testdata"},
			0,
			[]string{"Scanned 24 archives"},
			[]string{"example test comment"},
		},
		{"raw", []string{"-raw", "testdata"}, 0, []string{"example test comment"}, nil},
		{"raw short", []string{"-e", "testdata"}, 0, []string{"example test comment"}, nil},
		{"combined short", []string{"-qa", "testdata"}, 0, []string{"example test comment"}, []string{"Scanned"}},
		{"flags after dir", []string{"testdata", "--raw"}, 0, []string{"example test comment"}, nil},
		{"arc", []string{"testdata/arc"}, 0, []string{"Scanned 3 archives", "defacto2.net"}, nil},
		{"dms", []string{"testdata/dms"}, 0, []string{"Scanned 3 archives", "2 unique comments", "defacto2.net"}, nil},
		{"lha", []string{"testdata/lha"}, 0, []string{"Scanned 2 archives", "ジップコメント"}, nil},
		{"zoo", []string{"testdata/zoo"}, 0, []string{"Scanned 2 archives", "defacto2.net"}, nil},
		{"arj", []string{"testdata/arj"}, 0, []string{"Scanned 2 archives", "defacto2.net"}, nil},
		{"rar", []string{"testdata/rar"}, 0, []string{"Scanned 3 archives", "1 unique comment", "defacto2.net"}, nil},
		{"wrp", []string{"testdata/wrp"}, 0, []string{"Scanned 2 archives", "1 unique comment", "defacto2.net"}, nil},
		{"scan zoo", []string{"-scan=zoo", "testdata"}, 0, []string{"Scanned 2 archives", "defacto2.net"}, nil},
		{"scan lha,zoo", []string{"-scan=lha,zoo", "testdata"}, 0, []string{"Scanned 4 archives"}, nil},
		{
			"scan bad",
			[]string{"-scan=ace", "testdata"},
			2,
			[]string{"unsupported archive type", "Scanned 0 archives"},
			nil,
		},
		{
			"bad save",
			[]string{"-save=/no/such/directory", "testdata"},
			0,
			[]string{"export directory cannot be found", "Scanned 0 archives"},
			nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			out, code := runCLI(t, bin, tt.args...)
			if code != tt.wantCode {
				t.Errorf("exit code = %d, want %d\noutput:\n%s", code, tt.wantCode, out)
			}
			for _, want := range tt.wantContain {
				if !strings.Contains(out, want) {
					t.Errorf("output missing %q\noutput:\n%s", want, out)
				}
			}
			for _, absent := range tt.wantAbsent {
				if strings.Contains(out, absent) {
					t.Errorf("output unexpectedly contains %q\noutput:\n%s", absent, out)
				}
			}
		})
	}
}

func TestCLISave(t *testing.T) {
	t.Parallel()

	bin := buildCLI(t)
	saveDir := t.TempDir()
	out, code := runCLI(t, bin, "-noprint", "-save="+saveDir, "testdata")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\noutput:\n%s", code, out)
	}
	saved := filepath.Join(saveDir, "test-with-comment-zipcomment.txt")
	info, err := os.Stat(saved)
	if err != nil {
		t.Fatalf("saved file missing: %v", err)
	}
	if info.Size() == 0 {
		t.Errorf("saved file is empty")
	}

	out, code = runCLI(t, bin, "-noprint", "-overwrite", "-now", "-save="+saveDir, "testdata")
	if code != 0 {
		t.Fatalf("overwrite exit code = %d, want 0\noutput:\n%s", code, out)
	}
}

func TestCLIArc(t *testing.T) {
	t.Parallel()

	bin := buildCLI(t)
	dir := t.TempDir()

	const (
		headerMark  = 0x1A
		methodEOF   = 0
		methodInfo  = 20
		subtypeCmt  = 0
		infoLenSize = 2
		filePerm    = 0o600
	)
	writeARC := func(filename, comment string) {
		t.Helper()
		recLen := 1 + len(comment)
		if recLen < 0 || recLen > math.MaxUint16 {
			t.Fatalf("comment too large: %d", recLen)
			return
		}
		var lenBuf [infoLenSize]byte
		binary.LittleEndian.PutUint16(lenBuf[:], uint16(recLen))
		out := make([]byte, 0, infoLenSize+infoLenSize+recLen+infoLenSize)
		out = append(out, headerMark, methodInfo)
		out = append(out, lenBuf[:]...)
		out = append(out, subtypeCmt)
		out = append(out, comment...)
		out = append(out, headerMark, methodEOF)
		if err := os.WriteFile(filepath.Join(dir, filename), out, filePerm); err != nil {
			t.Fatal(err)
		}
	}

	writeARC("sample.arc", "hello from arc")
	writeARC("sample.pak", "hello from pak")

	out, code := runCLI(t, bin, "-scan=arc", dir)
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\noutput:\n%s", code, out)
	}
	for _, want := range []string{"Scanned 2 archives", "hello from arc", "hello from pak"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q\noutput:\n%s", want, out)
		}
	}
}
