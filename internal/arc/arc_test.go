package arc_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/bengarrett/zipcmt/internal/arc"
)

const (
	headerMark  = 0x1A
	methodEOF   = 0
	methodStore = 2
	methodInfo  = 20
	subtypeCmt  = 0
	stdHdrLen   = 27
	sizeStart   = 13
	sizeEnd     = 17
	infoLenSize = 2
)

func toUint16(t *testing.T, v int) uint16 {
	t.Helper()
	if v < 0 || v > math.MaxUint16 {
		t.Fatalf("value out of uint16 range: %d", v)
		return 0
	}
	return uint16(v)
}

func toUint32(t *testing.T, v int) uint32 {
	t.Helper()
	if v < 0 || v > math.MaxUint32 {
		t.Fatalf("value out of uint32 range: %d", v)
		return 0
	}
	return uint32(v)
}

func buildARC(t *testing.T, comment string) []byte {
	t.Helper()

	var out []byte
	// Add a small stored file entry first.
	hdr := make([]byte, stdHdrLen)
	copy(hdr, "HELLO.TXT")
	payload := []byte("hello")
	binary.LittleEndian.PutUint32(hdr[sizeStart:sizeEnd], toUint32(t, len(payload)))
	out = append(out, headerMark, methodStore)
	out = append(out, hdr...)
	out = append(out, payload...)

	// Add ARC 6.0+ informational comment record (method 20, subtype 0).
	if comment != "" {
		recLen := 1 + len(comment)
		var lenBuf [infoLenSize]byte
		binary.LittleEndian.PutUint16(lenBuf[:], toUint16(t, recLen))
		out = append(out, headerMark, methodInfo)
		out = append(out, lenBuf[:]...)
		out = append(out, subtypeCmt)
		out = append(out, comment...)
	}

	out = append(out, headerMark, methodEOF)
	return out
}

func TestRead(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		data    []byte
		want    string
		wantErr error
	}{
		{"comment", buildARC(t, "hello arc"), "hello arc", nil},
		{"no comment", buildARC(t, ""), "", nil},
		{"invalid", []byte("not an arc archive"), "", arc.ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := arc.Read(bytes.NewReader(tt.data))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Read() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}
