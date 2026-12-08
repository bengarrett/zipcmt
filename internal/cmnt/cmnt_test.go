//nolint:funlen
package cmnt_test

import (
	"maps"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bengarrett/zipcmt/internal/cmnt"
)

func TestExportName(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		path string
		want string
	}{
		{"empty", "", ""},
		{"name", "myfile.zip", "myfile-zipcomment.txt"},
		{"windows", "C:\\Users\\retro\\myfile.zip", "C:\\Users\\retro\\myfile-zipcomment.txt"},
		{"*nix", "/home/retro/myfile.zip", "/home/retro/myfile-zipcomment.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := cmnt.ExportName(tt.path); got != tt.want {
				t.Errorf("ExportName() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExportFind(t *testing.T) {
	t.Parallel()

	files := cmnt.Export{
		"file.txt":   true,
		"file_1.txt": true,
		"file_2.txt": true,
		"file_3.txt": true,
	}
	tests := []struct {
		name  string
		e     cmnt.Export
		fname string
		want  string
	}{
		{"none", files, "", ""},
		{"unique", files, "somefile.txt", "somefile.txt"},
		{"conflict", files, "file.txt", "file_4.txt"},
		{"conflict 1", files, "file_1.txt", "file_4.txt"},
		{"conflict 2", files, "file_2.txt", "file_4.txt"},
		{"conflict 3", files, "file_3.txt", "file_4.txt"},
		{"conflict 4", files, "file_4.txt", "file_4.txt"},
		{"underscores", files, "file_000_1.txt", "file_000_1.txt"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			done := make(chan string, 1)
			go func() {
				done <- tt.e.Find(tt.fname)
			}()
			select {
			case got := <-done:
				if got != tt.want {
					t.Errorf("ExportFind() = %v, want %v", got, tt.want)
				}
			case <-time.After(100 * time.Millisecond):
				t.Fatalf("ExportFind(%q) timed out", tt.fname)
			}
		})
	}
}

func TestSelf(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		wantErr bool
	}{
		{"expected", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			_, err := cmnt.Self()
			if (err != nil) != tt.wantErr {
				t.Errorf("Self() error = %v, wantErr %v", err, tt.wantErr)

				return
			}
		})
	}
}

func TestValid(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		fname string
		want  bool
	}{
		{"empty", "", false},
		{"dir", "/somedir/", false},
		{"file", "/somedir/somefile.txt", false},
		{"zip", "somedir/somefile.zip", true},
		{"lha", "somedir/somefile.lha", true},
		{"lzh", "somedir/SOMEFILE.LZH", true},
		{"zoo", "somedir/somefile.zoo", true},
		{"arj", "somedir/somefile.arj", true},
		{"rar", "somedir/somefile.rar", true},
		{"arc", "somedir/somefile.arc", true},
		{"dms", "somedir/somefile.dms", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := cmnt.ExtValid(tt.fname); got != tt.want {
				t.Errorf("Valid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestExport_Unique(t *testing.T) {
	t.Parallel()
	dest := t.TempDir()
	tests := []struct {
		name         string
		existing     cmnt.Export
		zipPath      string
		dest         string
		wantContains string
		wantCount    int
	}{
		{
			name:         "first unique file",
			existing:     make(cmnt.Export),
			zipPath:      "test.zip",
			dest:         dest,
			wantContains: "test-zipcomment.txt",
			wantCount:    1,
		},
		{
			name:         "duplicate filename",
			existing:     cmnt.Export{filepath.Join(dest, "test-zipcomment.txt"): true},
			zipPath:      "test.zip",
			dest:         dest,
			wantContains: "test",
			wantCount:    1,
		},
		{
			name: "multiple duplicates",
			existing: cmnt.Export{
				filepath.Join(dest, "test-zipcomment.txt"):   true,
				filepath.Join(dest, "test_1-zipcomment.txt"): true,
			},
			zipPath:      "test.zip",
			dest:         dest,
			wantContains: "test",
			wantCount:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Make a copy of the original existing map for comparison
			originalExisting := make(cmnt.Export, len(tt.existing))
			maps.Copy(originalExisting, tt.existing)

			initialCount := len(originalExisting)
			gotPath := tt.existing.Unique(tt.zipPath, tt.dest)

			// Check that the path contains expected parts
			if !strings.Contains(gotPath, tt.wantContains) {
				t.Errorf("Unique() path %s doesn't contain %s", gotPath, tt.wantContains)
			}

			// Check that the path is in the correct directory
			if !strings.HasPrefix(gotPath, tt.dest) {
				t.Errorf("Unique() path %s doesn't start with expected dest %s", gotPath, tt.dest)
			}

			// Check that the export map was updated
			finalCount := len(tt.existing)
			if finalCount != initialCount+tt.wantCount {
				t.Errorf("Unique() export map count = %d, want %d", finalCount, initialCount+tt.wantCount)
			}

			// Check that the returned path is in the export map
			if !tt.existing[gotPath] {
				t.Errorf("Unique() path %s not found in export map", gotPath)
			}

			// For duplicate cases, check that the new path is different from originally existing ones
			if len(originalExisting) > 0 {
				for existingPath := range originalExisting {
					if gotPath == existingPath {
						t.Errorf("Unique() path %s should be different from original existing path %s", gotPath, existingPath)
					}
				}
			}
		})
	}
}
