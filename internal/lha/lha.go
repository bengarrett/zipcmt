// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package lha reads embedded archive comments from LHA/LZH archives
// without decompressing file payloads.
package lha

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

var ErrInvalid = errors.New("lha: invalid archive")

const (
	// Common header prefix layout (levels 0-3).
	minHdrLen   = 21 // common header prefix length through the level byte
	methodStart = 2  // start offset of 5-byte compression method ID (e.g. -lh5-)
	methodEnd   = 7  // end offset of compression method ID
	methodLen   = 5  // length of compression method ID
	compStart   = 7  // start offset of 32-bit compressed file size
	compEnd     = 11 // end offset of compressed file size
	levelIdx    = 20 // byte offset of header level (0, 1, 2, or 3)
	basePad     = 2  // size of leading header-size and checksum bytes in levels 0/1

	// Level 2 tail layout (after common prefix).
	lvl2TailLen = 5 // CRC16 (2) + OS ID (1) + first ext size (2)
	lvl2ExtOff  = 3 // offset of first ext header size within level 2 tail

	// Level 3 tail layout (after common prefix).
	lvl3TailLen  = 11 // CRC16 (2) + OS ID (1) + hdr size (4) + ext size (4)
	lvl3HdrStart = 3  // start offset of total header size within level 3 tail
	lvl3HdrEnd   = 7  // end offset of total header size within level 3 tail
	lvl3ExtStart = 7  // start offset of first ext header size within level 3 tail
	lvl3ExtEnd   = 11 // end offset of first ext header size within level 3 tail

	// Extended header layout (levels 1-3).
	extComment = 0x3F      // '?' extended header type for comments
	ext16Min   = 3         // minimum size of a 16-bit extended header (1-byte type + 2-byte next size)
	ext16Tail  = 2         // trailing 16-bit next-header size field in levels 1/2
	ext32Min   = 5         // minimum size of a 32-bit extended header (1-byte type + 4-byte next size)
	ext32Tail  = 4         // trailing 32-bit next-header size field in level 3
	maxExtSize = 64 * 1024 // safety cap on a single extended header size (64 KiB)
)

// ReadFile opens the named LHA/LZH file and returns any embedded comments.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open lha: %w", err)
	}
	defer f.Close()

	return Read(f)
}

// Read scans an LHA/LZH stream for embedded comments across all entries.
func Read(r io.ReadSeeker) (string, error) {
	var comments []string
	foundHeader := false

	for {
		cmmt, nextPos, done, err := readEntry(r, foundHeader)
		if err != nil {
			return "", err
		}
		if done {
			break
		}
		foundHeader = true
		if cmmt != "" {
			comments = append(comments, cmmt)
		}
		_, err = r.Seek(nextPos, io.SeekStart)
		if err != nil {
			return "", fmt.Errorf("seek next lha entry: %w", err)
		}
	}

	return strings.Join(comments, "\n"), nil
}

func readEntry(r io.ReadSeeker, foundHeader bool) (string, int64, bool, error) {
	pos, err := r.Seek(0, io.SeekCurrent)
	if err != nil {
		return "", 0, false, fmt.Errorf("seek lha: %w", err)
	}

	var prefix [minHdrLen]byte
	n, err := io.ReadFull(r, prefix[:])
	if err != nil {
		if errors.Is(err, io.EOF) || (errors.Is(err, io.ErrUnexpectedEOF) && n > 0 && prefix[0] == 0) {
			return "", 0, true, nil
		}
		if !foundHeader {
			return "", 0, false, ErrInvalid
		}
		return "", 0, true, nil
	}
	if prefix[0] == 0 && prefix[1] == 0 {
		return "", 0, true, nil
	}
	if !validMethod(prefix[methodStart:methodEnd]) {
		if !foundHeader {
			return "", 0, false, ErrInvalid
		}
		return "", 0, true, nil
	}

	compSize := int64(binary.LittleEndian.Uint32(prefix[compStart:compEnd]))
	cmmt, nextPos, err := parseLevel(r, pos, prefix, compSize)
	return cmmt, nextPos, false, err
}

func parseLevel(r io.ReadSeeker, pos int64, prefix [minHdrLen]byte, compSize int64) (string, int64, error) {
	const lvl0, lvl1, lvl2, lvl3 = 0, 1, 2, 3
	switch prefix[levelIdx] {
	case lvl0:
		return parseLevel0(r, pos, int64(prefix[0]), compSize)
	case lvl1:
		return parseLevel1(r, pos, int64(prefix[0]), compSize)
	case lvl2:
		totalHdr := int64(binary.LittleEndian.Uint16(prefix[0:basePad]))
		return parseLevel2(r, pos, totalHdr, compSize)
	case lvl3:
		return parseLevel3(r, pos, compSize)
	default:
		return "", 0, ErrInvalid
	}
}

func validMethod(m []byte) bool {
	return len(m) == methodLen && m[0] == '-' && m[methodLen-1] == '-'
}

func parseLevel0(r io.ReadSeeker, pos, hdrSize, compSize int64) (string, int64, error) {
	var nameLenBuf [1]byte
	_, err := io.ReadFull(r, nameLenBuf[:])
	if err != nil {
		return "", 0, ErrInvalid
	}
	nameBuf := make([]byte, nameLenBuf[0])
	_, err = io.ReadFull(r, nameBuf)
	if err != nil {
		return "", 0, ErrInvalid
	}

	var cmmt string
	if _, after, ok := bytes.Cut(nameBuf, []byte{0}); ok {
		cmmt = string(after)
	}
	return cmmt, pos + hdrSize + basePad + compSize, nil
}

func parseLevel1(r io.ReadSeeker, pos, hdrSize, compSize int64) (string, int64, error) {
	// Skip to the 2-byte next-extended-header size at the end of the base header.
	baseEnd := pos + hdrSize + basePad
	_, err := r.Seek(baseEnd-ext16Tail, io.SeekStart)
	if err != nil {
		return "", 0, ErrInvalid
	}
	var nextBuf [ext16Tail]byte
	_, err = io.ReadFull(r, nextBuf[:])
	if err != nil {
		return "", 0, ErrInvalid
	}

	cmmt, extBytes, err := readExtHeaders16(r, binary.LittleEndian.Uint16(nextBuf[:]))
	if err != nil {
		return "", 0, err
	}
	// In level 1, compSize includes the extended headers.
	dataSkip := max(compSize-extBytes, 0)
	return cmmt, baseEnd + extBytes + dataSkip, nil
}

func parseLevel2(r io.ReadSeeker, pos, totalHdr, compSize int64) (string, int64, error) {
	// Bytes 21..22: CRC16, byte 23: OS ID, bytes 24..25: first ext header size.
	var tail [lvl2TailLen]byte
	_, err := io.ReadFull(r, tail[:])
	if err != nil {
		return "", 0, ErrInvalid
	}

	cmmt, _, err := readExtHeaders16(r, binary.LittleEndian.Uint16(tail[lvl2ExtOff:lvl2TailLen]))
	if err != nil {
		return "", 0, err
	}
	return cmmt, pos + totalHdr + compSize, nil
}

func parseLevel3(r io.ReadSeeker, pos, compSize int64) (string, int64, error) {
	// Bytes 21..22: CRC16, byte 23: OS ID, bytes 24..27: total header size, bytes 28..31: first ext size.
	var tail [lvl3TailLen]byte
	_, err := io.ReadFull(r, tail[:])
	if err != nil {
		return "", 0, ErrInvalid
	}
	totalHdr := int64(binary.LittleEndian.Uint32(tail[lvl3HdrStart:lvl3HdrEnd]))
	firstExt := binary.LittleEndian.Uint32(tail[lvl3ExtStart:lvl3ExtEnd])

	cmmt, err := readExtHeaders32(r, firstExt)
	if err != nil {
		return "", 0, err
	}
	return cmmt, pos + totalHdr + compSize, nil
}

func readExtHeaders16(r io.Reader, extSize uint16) (string, int64, error) {
	var comments []string
	var total int64

	for extSize > 0 {
		if extSize < ext16Min {
			return "", 0, ErrInvalid
		}
		buf := make([]byte, extSize)
		_, err := io.ReadFull(r, buf)
		if err != nil {
			return "", 0, ErrInvalid
		}
		total += int64(extSize)
		if buf[0] == extComment {
			comments = append(comments, string(buf[1:len(buf)-ext16Tail]))
		}
		extSize = binary.LittleEndian.Uint16(buf[len(buf)-ext16Tail:])
	}

	return strings.Join(comments, "\n"), total, nil
}

func readExtHeaders32(r io.Reader, extSize uint32) (string, error) {
	var comments []string

	for extSize > 0 {
		if extSize < ext32Min || extSize > maxExtSize {
			return "", ErrInvalid
		}
		buf := make([]byte, extSize)
		_, err := io.ReadFull(r, buf)
		if err != nil {
			return "", ErrInvalid
		}
		if buf[0] == extComment {
			comments = append(comments, string(buf[1:len(buf)-ext32Tail]))
		}
		extSize = binary.LittleEndian.Uint32(buf[len(buf)-ext32Tail:])
	}

	return strings.Join(comments, "\n"), nil
}
