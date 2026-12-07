// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package zoo reads embedded archive comments from ZOO archives
// without decompressing file payloads.
package zoo

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

var ErrInvalid = errors.New("zoo: invalid archive")

const (
	// Base ZOO archive header layout (versions 1.x and 2.x).
	baseHdrLen = 34         // minimum archive header length (bytes 0..33)
	magicTag   = 0xFDC4A7DC // ZOO archive magic signature at bytes 20..23
	tagStart   = 20         // start offset of magic tag
	tagEnd     = 24         // end offset of magic tag
	startOff   = 24         // start offset of zoo_start (int32 LE)
	startEnd   = 28         // end offset of zoo_start
	minusOff   = 28         // start offset of zoo_minus (int32 LE, must equal -zoo_start)
	minusEnd   = 32         // end offset of zoo_minus

	// Extended ZOO 2.0+ archive header layout (present when zoo_start >= extHdrLen).
	extHdrLen  = 42 // full ZOO 2.0+ archive header length (bytes 0..41)
	extTailLen = 8  // bytes 34..41: type (1) + cmt_pos (4) + cmt_len (2) + vdata (1)
	cmtPosOff  = 1  // start offset of cmt_pos within ext tail
	cmtPosEnd  = 5  // end offset of cmt_pos within ext tail
	cmtLenOff  = 5  // start offset of cmt_len within ext tail
	cmtLenEnd  = 7  // end offset of cmt_len within ext tail
)

// ReadFile opens the named ZOO file and returns its embedded archive comment.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open zoo: %w", err)
	}
	defer f.Close()

	return Read(f)
}

// Read extracts the embedded archive comment from a ZOO stream.
func Read(r io.ReadSeeker) (string, error) {
	var base [baseHdrLen]byte
	_, err := io.ReadFull(r, base[:])
	if err != nil {
		return "", ErrInvalid
	}

	if binary.LittleEndian.Uint32(base[tagStart:tagEnd]) != magicTag {
		return "", ErrInvalid
	}

	zooStart := binary.LittleEndian.Uint32(base[startOff:startEnd])
	zooMinus := binary.LittleEndian.Uint32(base[minusOff:minusEnd])
	if zooStart < baseHdrLen || zooStart+zooMinus != 0 {
		return "", ErrInvalid
	}

	// ZOO 1.x archives have no archive comment field.
	if zooStart < extHdrLen {
		return "", nil
	}

	var ext [extTailLen]byte
	_, err = io.ReadFull(r, ext[:])
	if err != nil {
		return "", ErrInvalid
	}

	cmtPos := binary.LittleEndian.Uint32(ext[cmtPosOff:cmtPosEnd])
	cmtLen := binary.LittleEndian.Uint16(ext[cmtLenOff:cmtLenEnd])
	if cmtPos == 0 || cmtLen == 0 {
		return "", nil
	}

	_, err = r.Seek(int64(cmtPos), io.SeekStart)
	if err != nil {
		return "", fmt.Errorf("seek zoo comment: %w", err)
	}

	buf := make([]byte, cmtLen)
	_, err = io.ReadFull(r, buf)
	if err != nil {
		return "", ErrInvalid
	}

	return string(buf), nil
}
