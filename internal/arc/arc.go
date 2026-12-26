// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package arc reads embedded comments from ARC and PAK archives
// using github.com/bengarrett/library/arc.
package arc

import (
	"fmt"
	"io"
	"os"

	libarc "github.com/bengarrett/library/arc"
)

// ReadFile opens name and returns its embedded archive comment.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open: %w", err)
	}
	defer f.Close()
	return Read(f)
}

// Read extracts the embedded archive comment from r.
func Read(r io.ReadSeeker) (string, error) {
	comment, err := libarc.ReadComment(r)
	if err != nil {
		return "", fmt.Errorf("comment: %w", err)
	}
	return comment, nil
}
