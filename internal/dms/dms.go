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
	"strings"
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
	flagsIdx    = 12        // byte offset of track flags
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
	modeDeep               // DEEP: adaptive Huffman + 16 KiB window LZSS (+ optional RLE)
	modeHeavy1             // HEAVY1: LZH with 8 KiB window (+ optional RLE)
	modeHeavy2             // HEAVY2: LZH with 16 KiB window (+ optional RLE)
)

var ErrInvalid = errors.New("dms: invalid archive")

var sigDMS = []byte("DMS!")

// ReadFile opens the named DMS file and returns its embedded banner(s).
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open dms: %w", err)
	}
	defer f.Close()

	return Read(f)
}

// ReadAllFile opens the named DMS file and returns all embedded banners.
func ReadAllFile(name string) ([]string, error) {
	f, err := os.Open(name)
	if err != nil {
		return nil, fmt.Errorf("open dms: %w", err)
	}
	defer f.Close()

	return ReadAll(f)
}

// Read extracts the embedded banner(s) from track 0xFFFF blocks of a DMS stream.
// Multiple banners are joined with a blank line.
//
// Supports NOCOMP (0), SIMPLE (1), QUICK (2), MEDIUM (3), DEEP (4),
// HEAVY1 (5), and HEAVY2 (6) banners.
func Read(r io.Reader) (string, error) {
	banners, err := ReadAll(r)
	if err != nil {
		return "", err
	}
	return strings.Join(banners, "\n\n"), nil
}

// ReadAll extracts each embedded banner from track 0xFFFF blocks of a DMS stream.
//
// Supports NOCOMP (0), SIMPLE (1), QUICK (2), MEDIUM (3), DEEP (4),
// HEAVY1 (5), and HEAVY2 (6) banners.
func ReadAll(r io.Reader) ([]string, error) {
	var hdr [header]byte
	_, err := io.ReadFull(r, hdr[:])
	if err != nil {
		return nil, ErrInvalid
	}
	if !bytes.Equal(hdr[:signature], sigDMS) {
		return nil, ErrInvalid
	}

	return readBannerTracks(r)
}

func readBannerTracks(r io.Reader) ([]string, error) {
	var banners []string
	var trk [trkHdrLen]byte

	for {
		_, err := io.ReadFull(r, trk[:])
		if err != nil {
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				break
			}
			return nil, ErrInvalid
		}
		if trk[0] != trkMagic0 || trk[1] != trkMagic1 {
			break
		}

		trkNum := binary.BigEndian.Uint16(trk[trkNumStart:trkNumEnd])
		packLen := int(binary.BigEndian.Uint16(trk[packStart:packEnd]))
		rleLen := int(binary.BigEndian.Uint16(trk[rleStart:rleEnd]))
		unpLen := int(binary.BigEndian.Uint16(trk[unpStart:unpEnd]))

		if trkNum != trkBanner || packLen == 0 || packLen > maxBanner || rleLen > maxBanner || unpLen > maxBanner {
			skipErr := skipBytes(r, int64(packLen))
			if skipErr != nil {
				break
			}
			continue
		}

		raw := make([]byte, packLen)
		_, err = io.ReadFull(r, raw)
		if err != nil {
			break
		}

		if banner := decodeBanner(raw, mode(trk[modeIdx]), trk[flagsIdx], rleLen, unpLen); banner != "" {
			banners = append(banners, banner)
		}
	}

	return banners, nil //nolint:nilerr
}

func skipBytes(r io.Reader, n int64) error {
	if n <= 0 {
		return nil
	}
	if s, ok := r.(io.Seeker); ok {
		_, err := s.Seek(n, io.SeekCurrent)
		if err != nil {
			return fmt.Errorf("seek dms track: %w", err)
		}
		return nil
	}
	_, err := io.CopyN(io.Discard, r, n)
	if err != nil {
		return fmt.Errorf("skip dms track: %w", err)
	}
	return nil
}

func decodeBanner(raw []byte, m mode, flags byte, rleLen, unpLen int) string {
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
	case modeDeep:
		stage, ok = unpackDeep(raw, rleLen)
	case modeHeavy1:
		stage, ok = unpackHeavy(raw, rleLen, false, flags)
	case modeHeavy2:
		stage, ok = unpackHeavy(raw, rleLen, true, flags)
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
