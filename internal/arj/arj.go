// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package arj reads embedded archive comments from ARJ archives
// without decompressing file payloads.
package arj

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"os"
)

const (
	// ARJ main header prefix (4 bytes).
	prefixLen   = 4    // 2-byte magic ID + 2-byte basic header size
	magicByte0  = 0x60 // first ARJ header magic byte
	magicByte1  = 0xEA // second ARJ header magic byte
	sizeStart   = 2    // start offset of uint16 LE basic header size
	sizeEnd     = 4    // end offset of basic header size
	maxBasicLen = 2600 // maximum valid ARJ basic header size per spec

	// ARJ basic header fields and trailing CRC.
	minFirstHdr = 30 // minimum fixed header size before filename/comment
	crcLen      = 4  // 32-bit IEEE CRC immediately following the basic header
)

var ErrInvalid = errors.New("invalid arj archive")

// ReadFile opens the named ARJ file and returns its embedded archive comment.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open arj: %w", err)
	}
	defer f.Close()

	return Read(f)
}

// Read extracts the embedded archive comment from an ARJ stream.
func Read(r io.Reader) (string, error) {
	var prefix [prefixLen]byte
	_, err := io.ReadFull(r, prefix[:])
	if err != nil {
		return "", ErrInvalid
	}

	if prefix[0] != magicByte0 || prefix[1] != magicByte1 {
		return "", ErrInvalid
	}

	basicSize := binary.LittleEndian.Uint16(prefix[sizeStart:sizeEnd])
	if basicSize == 0 || basicSize > maxBasicLen {
		return "", ErrInvalid
	}

	basic := make([]byte, basicSize)
	_, err = io.ReadFull(r, basic)
	if err != nil {
		return "", ErrInvalid
	}

	var crcBuf [crcLen]byte
	_, err = io.ReadFull(r, crcBuf[:])
	if err != nil {
		return "", ErrInvalid
	}

	if crc32.ChecksumIEEE(basic) != binary.LittleEndian.Uint32(crcBuf[:]) {
		return "", ErrInvalid
	}

	firstHdrSize := int(basic[0])
	if firstHdrSize < minFirstHdr || firstHdrSize > len(basic) {
		return "", ErrInvalid
	}

	// After firstHdrSize: NUL-terminated archive filename, then NUL-terminated comment.
	tail := basic[firstHdrSize:]
	_, afterName, ok := bytes.Cut(tail, []byte{0})
	if !ok {
		return "", nil
	}
	comment, _, _ := bytes.Cut(afterName, []byte{0})

	return string(comment), nil
}
