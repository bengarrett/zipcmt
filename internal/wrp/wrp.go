// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package wrp reads embedded banner comments (track 0xFFFF) from Amiga
// Warp v1.1 (.wrp) disk images without decompressing disk tracks.
//
//nolint:gochecknoglobals
package wrp

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	headerLen  = 26        // 10-byte magic + 16-byte track metadata
	magicLen   = 10        // length of "Warp v1.1\x00"
	trackStart = 10        // start offset of uint16 BE track number
	trackEnd   = 12        // end offset of track number
	trackBan   = 0xFFFF    // special track number for embedded BBS banner
	algoHiIdx  = 18        // high byte of uint16 BE algorithm ID (must be 0)
	algoLoIdx  = 19        // low byte of uint16 BE algorithm ID (0..3)
	sizeStart  = 22        // start offset of uint32 BE payload size
	sizeEnd    = 26        // end offset of payload size
	maxBanner  = 64 * 1024 // safety cap on decoded banner size (64 KiB)
)

type algo byte

const (
	algoStore   algo = iota // 0: stored uncompressed
	algoLZW                 // 1: 12-bit Unix LZW (block mode) + RLE
	algoHuffman             // 2: ARC unsqueeze (Huffman) + RLE
	algoRLE                 // 3: RLE only
)

var ErrInvalid = errors.New("wrp: invalid archive")

var signature = []byte("Warp v1.1\x00")

// ReadFile opens the named Warp v1.1 (.wrp) file and returns its embedded banner.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open wrp: %w", err)
	}
	defer f.Close()

	return Read(f)
}

// ReadAllFile opens the named Warp v1.1 (.wrp) file and returns each embedded
// banner as a separate slice element.
func ReadAllFile(name string) ([]string, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open wrp: %w", err)
	}
	defer f.Close()

	return ReadAll(f)
}

// Read extracts all embedded banners from a Warp v1.1 stream joined by "\n\n".
//
// It walks the block headers without decompressing disk tracks (using Seek
// when r implements io.ReadSeeker) and supports all 4 Warp compression modes:
//   - stored
//   - LZW+RLE
//   - Huffman+RLE
//   - RLE.
func Read(r io.Reader) (string, error) {
	banners, err := ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.Join(banners, "\n\n"), nil
}

// ReadAll extracts each embedded banner (track 0xFFFF) from a Warp v1.1 stream
// as a separate slice element without decompressing disk tracks.
func ReadAll(r io.Reader) ([]string, error) {
	seeker, canSeek := r.(io.ReadSeeker)
	var (
		hdr     [headerLen]byte
		banners []string
		blocks  int
	)

	for {
		_, err := io.ReadFull(r, hdr[:])
		if err != nil {
			if blocks == 0 {
				return nil, ErrInvalid
			}
			break
		}
		if !bytes.Equal(hdr[:magicLen], signature) || hdr[algoHiIdx] != 0 || hdr[algoLoIdx] > byte(algoRLE) {
			if blocks == 0 {
				return nil, ErrInvalid
			}
			break
		}
		blocks++

		size := binary.BigEndian.Uint32(hdr[sizeStart:sizeEnd])
		if binary.BigEndian.Uint16(hdr[trackStart:trackEnd]) != trackBan || size == 0 || size > maxBanner {
			skipErr := skipPayload(r, seeker, canSeek, int64(size))
			if skipErr != nil {
				break
			}
			continue
		}

		raw := make([]byte, size)
		_, err = io.ReadFull(r, raw)
		if err != nil {
			if blocks == 1 {
				return nil, ErrInvalid
			}
			break
		}

		if ban := strings.TrimRight(decodeBanner(raw, algo(hdr[algoLoIdx])), "\x00"); ban != "" {
			banners = append(banners, ban)
		}
	}

	return banners, nil //nolint:nilerr
}

func skipPayload(r io.Reader, seeker io.ReadSeeker, canSeek bool, n int64) error {
	if n <= 0 {
		return nil
	}
	if canSeek {
		_, err := seeker.Seek(n, io.SeekCurrent)
		if err != nil {
			return fmt.Errorf("seek wrp block: %w", err)
		}
		return nil
	}
	_, err := io.CopyN(io.Discard, r, n)
	if err != nil {
		return fmt.Errorf("skip wrp block: %w", err)
	}
	return nil
}

func decodeBanner(raw []byte, a algo) string {
	switch a {
	case algoStore:
		return string(raw)
	case algoLZW:
		out, ok := unpackLZW(raw)
		if !ok {
			return ""
		}
		return string(out)
	case algoHuffman:
		out, ok := unpackHuffman(raw)
		if !ok {
			return ""
		}
		return string(out)
	case algoRLE:
		out, ok := unpackRLE(raw)
		if !ok {
			return ""
		}
		return string(out)
	default:
		return ""
	}
}
