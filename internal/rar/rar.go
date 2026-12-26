// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package rar reads uncompressed embedded archive comments from RAR 1.4,
// RAR4 (1.5-4.x stored comments), and RAR5 (5.0+) archives without
// decompressing file payloads.
//
//nolint:gochecknoglobals
package rar

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
)

const (
	// Archive signature lengths and maximum comment size.
	sigLen     = 8         // longest RAR signature (RAR5 is 8 bytes)
	sig14Len   = 4         // RAR 1.4 signature length ("RE~^")
	sig4Len    = 7         // RAR4 signature length ("Rar!\x1a\x07\x00")
	maxCmtSize = 64 * 1024 // safety cap on comment payload size (64 KiB)

	// RAR 1.4 main header layout (after 4-byte signature).
	r14HdrLen  = 3    // uint16 LE header size + 1-byte flags
	r14FlagCmt = 0x02 // MHD_COMMENT flag bit

	// RAR4 block header layout.
	r4BaseLen    = 7      // CRC16 (2) + type (1) + flags (2) + size (2)
	r4TypeMain   = 0x73   // MAIN_HEAD
	r4TypeComm   = 0x75   // COMM_HEAD (RAR 1.5-2.x)
	r4TypeSub    = 0x7A   // NEWSUB_HEAD (RAR 2.9-4.x)
	r4TypeEnd    = 0x7B   // ENDARC_HEAD
	r4FlagData   = 0x8000 // ADD_SIZE flag: 4-byte data size follows base header
	r4AddSizeLen = 4      // length of uint32 LE ADD_SIZE field in RAR4 header
	r4MethodStor = 0x30   // '0': stored uncompressed
	r4CommMin    = 6      // COMM_HEAD extra: unpSize (2) + unpVer (1) + method (1) + crc (2)
	r4CommMethod = 3      // offset of method byte in COMM_HEAD extra
	r4SubMin     = 25     // NEWSUB_HEAD minimum extra before filename
	r4SubMethod  = 18     // offset of method byte in NEWSUB_HEAD extra (after 4-byte addSize)
	r4SubNameLen = 19     // offset of uint16 LE name size in NEWSUB_HEAD extra
	r4SubNameOff = 25     // offset of subblock name in NEWSUB_HEAD extra

	// RAR5 header layout.
	r5CRCLen     = 4      // leading IEEE CRC-32 on every RAR5 block
	r5TypeMain   = 1      // Main archive header
	r5TypeFile   = 2      // File header
	r5TypeServ   = 3      // Service header (CMT, QO, RR, etc.)
	r5TypeEnd    = 5      // End of archive header
	r5FlagExtra  = 0x0001 // extra area present
	r5FlagData   = 0x0002 // data area present
	r5MaxVint    = 10     // max bytes in a 64-bit vint
	r5VintMask   = 0x7F   // lower 7 data bits of a vint byte
	r5VintCont   = 0x80   // continuation bit of a vint byte
	r5VintShift  = 7      // bit shift per vint byte
	r5CompMethod = 0x380  // compression method mask in compInfo (bits 7..9)
)

var ErrInvalid = errors.New("rar: invalid archive")

var (
	sig14 = []byte{0x52, 0x45, 0x7E, 0x5E}                         // RE~^
	sig4  = []byte{0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x00}       // Rar!\x1a\x07\x00
	sig5  = []byte{0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x01, 0x00} // Rar!\x1a\x07\x01\x00
)

// ReadFile opens the named RAR file and returns its uncompressed archive comment.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open rar: %w", err)
	}
	defer f.Close()

	return Read(f)
}

// Read extracts an uncompressed archive comment from a RAR 1.4, RAR4, or RAR5 stream.
func Read(r io.ReadSeeker) (string, error) {
	var sig [sigLen]byte
	n, err := io.ReadFull(r, sig[:])
	if err != nil && n < sig14Len {
		return "", ErrInvalid
	}

	switch {
	case n >= sigLen && bytes.Equal(sig[:sigLen], sig5):
		return readRAR5(r), nil
	case n >= sig4Len && bytes.Equal(sig[:sig4Len], sig4):
		_, err = r.Seek(sig4Len, io.SeekStart)
		if err != nil {
			return "", fmt.Errorf("seek rar4: %w", err)
		}
		return readRAR4(r), nil
	case bytes.Equal(sig[:sig14Len], sig14):
		_, err = r.Seek(sig14Len, io.SeekStart)
		if err != nil {
			return "", fmt.Errorf("seek rar14: %w", err)
		}
		return readRAR14(r)
	default:
		return "", ErrInvalid
	}
}

func readRAR14(r io.Reader) (string, error) {
	var hdr [r14HdrLen]byte
	_, err := io.ReadFull(r, hdr[:])
	if err != nil {
		return "", ErrInvalid
	}
	hdrSize := int(binary.LittleEndian.Uint16(hdr[0:2]))
	flags := hdr[2]
	if hdrSize < sig14Len+r14HdrLen {
		return "", ErrInvalid
	}
	if flags&r14FlagCmt == 0 {
		return "", nil
	}

	cmtLen := hdrSize - sig14Len - r14HdrLen
	if cmtLen <= 0 || cmtLen > maxCmtSize {
		return "", nil
	}
	buf := make([]byte, cmtLen)
	_, err = io.ReadFull(r, buf)
	if err != nil {
		return "", ErrInvalid
	}

	return string(buf), nil
}

func readRAR4(r io.ReadSeeker) string {
	for {
		var base [r4BaseLen]byte
		_, err := io.ReadFull(r, base[:])
		if err != nil {
			return ""
		}

		blkType := base[2]
		flags := binary.LittleEndian.Uint16(base[3:5])
		hdrSize := int64(binary.LittleEndian.Uint16(base[5:7]))
		if hdrSize < r4BaseLen || blkType == r4TypeEnd {
			return ""
		}

		extraLen := hdrSize - r4BaseLen
		extra := make([]byte, extraLen)
		_, err = io.ReadFull(r, extra)
		if err != nil {
			return ""
		}

		var dataSize int64
		if flags&r4FlagData != 0 && len(extra) >= r4AddSizeLen {
			dataSize = int64(binary.LittleEndian.Uint32(extra[0:r4AddSizeLen]))
		}

		cmmt, found := parseRAR4Block(r, blkType, extra, dataSize)
		if found {
			return cmmt
		}

		if dataSize > 0 {
			_, err = r.Seek(dataSize, io.SeekCurrent)
			if err != nil {
				return ""
			}
		}
	}
}

func parseRAR4Block(r io.Reader, blkType byte, extra []byte, dataSize int64) (string, bool) {
	switch blkType {
	case r4TypeComm:
		if len(extra) >= r4CommMin && extra[r4CommMethod] == r4MethodStor {
			cmmt := extra[r4CommMin:]
			if len(cmmt) <= maxCmtSize {
				return string(cmmt), true
			}
		}
	case r4TypeSub:
		if len(extra) < r4SubMin {
			return "", false
		}
		nameLen := int(binary.LittleEndian.Uint16(extra[r4SubNameLen : r4SubNameLen+2]))
		if r4SubNameOff+nameLen > len(extra) {
			return "", false
		}
		name := string(extra[r4SubNameOff : r4SubNameOff+nameLen])
		if name != "CMT" || extra[r4SubMethod] != r4MethodStor {
			return "", false
		}
		if dataSize <= 0 || dataSize > maxCmtSize {
			return "", false
		}
		buf := make([]byte, dataSize)
		_, err := io.ReadFull(r, buf)
		if err != nil {
			return "", false
		}
		return string(buf), true
	case r4TypeMain:
		return "", false
	}

	return "", false
}

func readRAR5(r io.ReadSeeker) string {
	for {
		var crcBuf [r5CRCLen]byte
		_, err := io.ReadFull(r, crcBuf[:])
		if err != nil {
			return ""
		}

		hdrSize, err := readVint(r)
		if err != nil || hdrSize == 0 || hdrSize > maxCmtSize {
			return ""
		}

		hdrBuf := make([]byte, hdrSize)
		_, err = io.ReadFull(r, hdrBuf)
		if err != nil {
			return ""
		}

		cmmt, dataSize, done := parseRAR5Header(r, hdrBuf)
		if done {
			return cmmt
		}

		if dataSize > 0 {
			if dataSize > math.MaxInt64 {
				return ""
			}
			_, err = r.Seek(int64(dataSize), io.SeekCurrent)
			if err != nil {
				return ""
			}
		}
	}
}

func parseRAR5Header(r io.Reader, hdrBuf []byte) (string, uint64, bool) {
	hr := bytes.NewReader(hdrBuf)
	hdrType, err := readVint(hr)
	if err != nil {
		return "", 0, true
	}
	if hdrType == r5TypeEnd {
		return "", 0, true
	}

	flags, err := readVint(hr)
	if err != nil {
		return "", 0, true
	}
	if flags&r5FlagExtra != 0 {
		_, err = readVint(hr)
		if err != nil {
			return "", 0, true
		}
	}

	var dataSize uint64
	if flags&r5FlagData != 0 {
		dataSize, err = readVint(hr)
		if err != nil {
			return "", 0, true
		}
	}

	if hdrType != r5TypeServ || dataSize == 0 || dataSize > maxCmtSize {
		return "", dataSize, false
	}

	// Service header fields: fileFlags, unpSize, attrs, compInfo, hostOS, nameLen, name.
	cmmt, ok := readRAR5ServiceCMT(hr, r, dataSize)
	if ok {
		return cmmt, 0, true
	}

	return "", dataSize, false
}

func readRAR5ServiceCMT(hr *bytes.Reader, r io.Reader, dataSize uint64) (string, bool) {
	_, err := readVint(hr) // fileFlags
	if err != nil {
		return "", false
	}
	_, err = readVint(hr) // unpSize
	if err != nil {
		return "", false
	}
	_, err = readVint(hr) // attrs
	if err != nil {
		return "", false
	}
	compInfo, err := readVint(hr)
	if err != nil {
		return "", false
	}
	_, err = readVint(hr) // hostOS
	if err != nil {
		return "", false
	}
	nameLen, err := readVint(hr)
	if err != nil || nameLen == 0 || nameLen > maxCmtSize {
		return "", false
	}

	nameBuf := make([]byte, nameLen)
	_, err = io.ReadFull(hr, nameBuf)
	if err != nil {
		return "", false
	}
	if string(nameBuf) != "CMT" || compInfo&r5CompMethod != 0 {
		return "", false
	}

	buf := make([]byte, dataSize)
	_, err = io.ReadFull(r, buf)
	if err != nil {
		return "", false
	}

	return string(buf), true
}

func readVint(r io.Reader) (uint64, error) {
	var val uint64
	var shift uint
	var b [1]byte

	for range r5MaxVint {
		_, err := io.ReadFull(r, b[:])
		if err != nil {
			return 0, fmt.Errorf("read vint: %w", err)
		}
		val |= uint64(b[0]&r5VintMask) << shift
		if b[0]&r5VintCont == 0 {
			return val, nil
		}
		shift += r5VintShift
	}

	return 0, ErrInvalid
}
