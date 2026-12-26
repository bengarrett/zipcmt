// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package wrp reads embedded banner comments from Amiga Warp v1.1 disk images
// using github.com/bengarrett/library/disk/wrp.
package wrp

import (
	"fmt"
	"io"
	"os"
	"strings"

	libwrp "github.com/bengarrett/library/disk/wrp"
)

// Read extracts the embedded banners from r and joins them with a blank line.
func Read(r io.Reader) (string, error) {
	banners, err := ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.Join(banners, "\n\n"), nil
}

// ReadFile opens name and returns its embedded banners joined with a blank line.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open: %w", err)
	}
	defer f.Close()
	return Read(f)
}

// ReadAll extracts each embedded banner from r.
func ReadAll(r io.Reader) ([]string, error) {
	banners, err := libwrp.ReadBanners(r)
	if err != nil {
		return nil, fmt.Errorf("banners: %w", err)
	}
	return banners, nil
}

// ReadAllFile opens name and returns each embedded banner.
func ReadAllFile(name string) ([]string, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open: %w", err)
	}
	defer f.Close()
	return ReadAll(f)
}
