// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package zoo reads embedded comments from ZOO archives
// using github.com/bengarrett/library/zoo.
package zoo

import (
	"fmt"
	"io"
	"os"

	libzoo "github.com/bengarrett/library/zoo"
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
	comment, err := libzoo.ReadComment(r)
	if err != nil {
		return "", fmt.Errorf("comment: %w", err)
	}
	return comment, nil
}
