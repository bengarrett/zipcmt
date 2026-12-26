// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package lha reads embedded comments from LHA and LZH archives
// using github.com/bengarrett/library/lha.
package lha

import (
	"fmt"
	"io"
	"os"

	liblha "github.com/bengarrett/library/lha"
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
	comment, err := liblha.ReadComment(r)
	if err != nil {
		return "", fmt.Errorf("comment: %w", err)
	}
	return comment, nil
}
