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

// Read extracts the embedded banner from a Warp v1.1 stream.
//
// It supports all 4 Warp compression modes:
//   - stored
//   - LZW+RLE
//   - Huffman+RLE
//   - RLE.
func Read(r io.Reader) (string, error) {
	var hdr [headerLen]byte
	_, err := io.ReadFull(r, hdr[:])
	if err != nil {
		return "", ErrInvalid
	}
	if !bytes.Equal(hdr[:magicLen], signature) || hdr[algoHiIdx] != 0 || hdr[algoLoIdx] > byte(algoRLE) {
		return "", ErrInvalid
	}
	if binary.BigEndian.Uint16(hdr[trackStart:trackEnd]) != trackBan {
		return "", nil
	}

	size := binary.BigEndian.Uint32(hdr[sizeStart:sizeEnd])
	if size == 0 || size > maxBanner {
		return "", nil
	}

	raw := make([]byte, size)
	_, err = io.ReadFull(r, raw)
	if err != nil {
		return "", ErrInvalid
	}

	return decodeBanner(raw, algo(hdr[algoLoIdx])), nil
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
