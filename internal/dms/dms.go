// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package dms reads embedded banner comments from Amiga
// DMS (Disk Masher System) disk images without decompressing disk tracks.
//
//nolint:gochecknoglobals
package dms

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	// DMS archive header layout (56 bytes, big-endian).
	header    = 56 // 4-byte "DMS!" magic + 52-byte archive header
	signature = 4  // length of "DMS!" signature

	// DMS track header layout (20 bytes, big-endian).
	trkHdrLen   = 20        // track header size
	trkMagic0   = 'T'       // first track header magic byte
	trkMagic1   = 'R'       // second track header magic byte
	trkNumStart = 2         // start offset of uint16 BE track number
	trkNumEnd   = 4         // end offset of track number
	trkBanner   = 0xFFFF    // special track number for embedded BBS banner
	packStart   = 6         // start offset of uint16 BE packed length
	packEnd     = 8         // end offset of packed length
	rleStart    = 8         // start offset of uint16 BE RLE-stage length
	rleEnd      = 10        // end offset of RLE-stage length
	unpStart    = 10        // start offset of uint16 BE unpacked length
	unpEnd      = 12        // end offset of unpacked length
	modeIdx     = 13        // byte offset of compression mode
	rleEscape   = 0x90      // RLE escape byte
	rleLong     = 0xFF      // RLE long-run marker (followed by val + uint16 BE count)
	maxBanner   = 64 * 1024 // safety cap on decoded banner size (64 KiB)
)

type mode byte

const (
	modeStore  mode = iota // NOCOMP: stored uncompressed
	modeRLE                // SIMPLE: 0x90 RLE compression
	modeQuick              // QUICK: 256-byte window LZSS (+ optional RLE)
	modeMedium             // MEDIUM: 16 KiB window LZSS (+ optional RLE)
)

var ErrInvalid = errors.New("dms: invalid archive")

var sigDMS = []byte("DMS!")

// ReadFile opens the named DMS file and returns its embedded banner if stored or RLE.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open dms: %w", err)
	}
	defer f.Close()

	return Read(f)
}

// Read extracts the embedded banner from track 0xFFFF of a DMS stream.
//
// Supports NOCOMP (0), SIMPLE (1), QUICK (2), and MEDIUM (3) banners;
// DEEP and HEAVY banners (modes 4-6) are skipped cleanly.
func Read(r io.Reader) (string, error) {
	var hdr [header]byte
	_, err := io.ReadFull(r, hdr[:])
	if err != nil {
		return "", ErrInvalid
	}
	if !bytes.Equal(hdr[:signature], sigDMS) {
		return "", ErrInvalid
	}

	return readBannerTrack(r)
}

func readBannerTrack(r io.Reader) (string, error) {
	var trk [trkHdrLen]byte
	_, err := io.ReadFull(r, trk[:])
	if err != nil {
		if errors.Is(err, io.EOF) {
			return "", nil
		}
		return "", ErrInvalid
	}
	if trk[0] != trkMagic0 || trk[1] != trkMagic1 {
		return "", nil
	}
	if binary.BigEndian.Uint16(trk[trkNumStart:trkNumEnd]) != trkBanner {
		return "", nil
	}

	packLen := int(binary.BigEndian.Uint16(trk[packStart:packEnd]))
	rleLen := int(binary.BigEndian.Uint16(trk[rleStart:rleEnd]))
	unpLen := int(binary.BigEndian.Uint16(trk[unpStart:unpEnd]))
	if packLen == 0 || packLen > maxBanner || rleLen > maxBanner || unpLen > maxBanner {
		return "", nil
	}

	raw := make([]byte, packLen)
	_, err = io.ReadFull(r, raw)
	if err != nil {
		return "", ErrInvalid
	}

	return decodeBanner(raw, mode(trk[modeIdx]), rleLen, unpLen), nil
}

func decodeBanner(raw []byte, m mode, rleLen, unpLen int) string {
	var stage []byte
	var ok bool
	switch m {
	case modeStore:
		return string(raw)
	case modeRLE:
		stage, ok = unpackRLE(raw, unpLen)
		if !ok {
			return ""
		}
		return string(stage)
	case modeQuick:
		stage, ok = unpackQuick(raw, rleLen)
	case modeMedium:
		stage, ok = unpackMedium(raw, rleLen)
	default:
		return ""
	}
	if !ok {
		return ""
	}
	if rleLen != unpLen {
		stage, ok = unpackRLE(stage, unpLen)
		if !ok {
			return ""
		}
	}
	return string(stage)
}

// unpackRLE decodes DMS mode 1 (SIMPLE) 0x90 run-length encoding.
func unpackRLE(src []byte, hint int) ([]byte, bool) {
	out := make([]byte, 0, min(hint, maxBanner))
	for i := 0; i < len(src); {
		b := src[i]
		i++
		if b != rleEscape {
			out = append(out, b)
			if len(out) > maxBanner {
				return nil, false
			}
			continue
		}
		if i >= len(src) {
			return nil, false
		}
		count := int(src[i])
		i++
		if count == 0 {
			out = append(out, rleEscape)
			continue
		}
		if i >= len(src) {
			return nil, false
		}
		val := src[i]
		i++
		if count == rleLong {
			if i+2 > len(src) {
				return nil, false
			}
			count = int(binary.BigEndian.Uint16(src[i : i+2]))
			i += 2
		}
		if len(out)+count > maxBanner {
			return nil, false
		}
		for range count {
			out = append(out, val)
		}
	}

	return out, true
}
