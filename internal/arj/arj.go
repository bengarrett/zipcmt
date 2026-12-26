// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package arj reads embedded comments from ARJ archives
// using github.com/bengarrett/library/arj.
package arj

import (
	"fmt"
	"io"
	"os"

	libarj "github.com/bengarrett/library/arj"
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
func Read(r io.Reader) (string, error) {
	comment, err := libarj.ReadComment(r)
	if err != nil {
		return "", fmt.Errorf("comment: %w", err)
	}
	return comment, nil
}
