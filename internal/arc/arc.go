// © Ben Garrett https://github.com/bengarrett/zipcmt

// Package arc reads embedded archive comments from SEA ARC 6.0+ and PAK
// archives without decompressing file payloads.
package arc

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
	// ARC record header constants.
	headerMark  = 0x1A // leading marker byte on every ARC record
	methodEOF   = 0    // end-of-archive marker
	methodOld   = 1    // ARC 1.0 unpacked entry (25-byte header, no separate origSize)
	methodMax   = 19   // highest standard file compression method ID
	methodInfo  = 20   // ARC 6.0+ / PAK informational record (0x14)
	prefixLen   = 2    // 1-byte headerMark + 1-byte method
	oldHdrLen   = 23   // bytes after prefix for method 1: name(13)+size(4)+date(2)+time(2)+crc(2)
	stdHdrLen   = 27   // bytes after prefix for methods 2..19: oldHdrLen + origSize(4)
	sizeStart   = 13   // offset of uint32 LE compressed size within file header
	sizeEnd     = 17   // end offset of compressed size within file header
	infoLenSize = 2    // uint16 LE length field on informational records
	subtypeCmt  = 0    // informational record subtype 0: archive comment
	maxInfoLen  = 64 * 1024
)

var ErrInvalid = errors.New("arc: invalid archive")

// ReadFile opens the named ARC file and returns any embedded archive comments.
func ReadFile(name string) (string, error) {
	f, err := os.Open(name)
	if err != nil {
		return "", fmt.Errorf("open arc: %w", err)
	}
	defer f.Close()

	return Read(f)
}

// Read scans an ARC stream for ARC 6+ and PAK archive comments.
// These use method "20" and subtype "0".
// The earlier methods do not support comments.
func Read(r io.ReadSeeker) (string, error) {
	var comments []string
	foundRecord := false

	for {
		var prefix [prefixLen]byte
		_, err := io.ReadFull(r, prefix[:])
		if err != nil {
			if !foundRecord {
				return "", ErrInvalid
			}
			break
		}
		if prefix[0] != headerMark {
			if !foundRecord {
				return "", ErrInvalid
			}
			break
		}
		foundRecord = true

		method := prefix[1]
		if method == methodEOF {
			break
		}

		if method == methodInfo {
			cmmt, err := readInfoRecord(r)
			if err != nil {
				return "", err
			}
			if cmmt != "" {
				comments = append(comments, cmmt)
			}
			continue
		}

		if method > methodMax {
			return "", ErrInvalid
		}

		err = skipFileEntry(r, method)
		if err != nil {
			return "", err
		}
	}

	return strings.Join(comments, "\n"), nil
}

func readInfoRecord(r io.Reader) (string, error) {
	var lenBuf [infoLenSize]byte
	_, err := io.ReadFull(r, lenBuf[:])
	if err != nil {
		return "", ErrInvalid
	}
	recLen := int(binary.LittleEndian.Uint16(lenBuf[:]))
	if recLen == 0 || recLen > maxInfoLen {
		return "", ErrInvalid
	}

	buf := make([]byte, recLen)
	_, err = io.ReadFull(r, buf)
	if err != nil {
		return "", ErrInvalid
	}
	if buf[0] != subtypeCmt {
		return "", nil
	}

	return string(bytes.TrimRight(buf[1:], "\x00")), nil
}

func skipFileEntry(r io.ReadSeeker, method byte) error {
	hdrLen := stdHdrLen
	if method == methodOld {
		hdrLen = oldHdrLen
	}

	hdr := make([]byte, hdrLen)
	_, err := io.ReadFull(r, hdr)
	if err != nil {
		return ErrInvalid
	}

	compSize := int64(binary.LittleEndian.Uint32(hdr[sizeStart:sizeEnd]))
	if compSize > 0 {
		_, err = r.Seek(compSize, io.SeekCurrent)
		if err != nil {
			return fmt.Errorf("seek arc entry: %w", err)
		}
	}

	return nil
}
