package main_test

import (
	"errors"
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
		{
			name:        "version",
			args:        []string{"-q", "--version"},
			wantCode:    0,
			wantContain: []string{"zipcmt v"},
		},
		{
			name:        "help",
			args:        []string{"-h"},
			wantCode:    0,
			wantContain: []string{"Usage:", "Output:", "Scanning:", "Saving:"},
		},
		{
			name:        "no args",
			args:        nil,
			wantCode:    2,
			wantContain: []string{"requires at least one directory"},
		},
		{
			name:        "default",
			args:        []string{"testdata"},
			wantCode:    0,
			wantContain: []string{"Scanned 4 zip archives", "1 unique comment", "example test comment"},
		},
		{
			name:        "all",
			args:        []string{"-all", "testdata"},
			wantCode:    0,
			wantContain: []string{"Scanned 4 zip archives", "2 comments"},
		},
		{
			name:        "norecursive",
			args:        []string{"-norecursive", "testdata"},
			wantCode:    0,
			wantContain: []string{"Scanned 2 zip archives", "1 unique comment"},
		},
		{
			name:        "quiet",
			args:        []string{"-quiet", "testdata"},
			wantCode:    0,
			wantContain: []string{"example test comment"},
			wantAbsent:  []string{"Scanned"},
		},
		{
			name:        "noprint",
			args:        []string{"-noprint", "testdata"},
			wantCode:    0,
			wantContain: []string{"Scanned 4 zip archives"},
			wantAbsent:  []string{"example test comment"},
		},
		{
			name:        "raw",
			args:        []string{"-raw", "testdata"},
			wantCode:    0,
			wantContain: []string{"example test comment"},
		},
		{
			name:        "bad save",
			args:        []string{"-save=/no/such/directory", "testdata"},
			wantCode:    0,
			wantContain: []string{"export directory cannot be found", "Scanned 0 zip archives"},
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

	t.Run("save", func(t *testing.T) {
		t.Parallel()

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

		// Re-run with overwrite and now.
		out, code = runCLI(t, bin, "-noprint", "-overwrite", "-now", "-save="+saveDir, "testdata")
		if code != 0 {
			t.Fatalf("overwrite exit code = %d, want 0\noutput:\n%s", code, out)
		}
	})
}
