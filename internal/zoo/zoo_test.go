package zoo_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/bengarrett/zipcmt/internal/zoo"
)

const (
	magicTag   = 0xFDC4A7DC
	tagStart   = 20
	tagEnd     = 24
	startOff   = 24
	startEnd   = 28
	minusOff   = 28
	minusEnd   = 32
	baseHdrLen = 34
	extHdrLen  = 42
	cmtPosOff  = 35
	cmtPosEnd  = 39
	cmtLenOff  = 39
	cmtLenEnd  = 41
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

func buildZoo(t *testing.T, hdrLen int, comment string) []byte {
	t.Helper()

	hdr := make([]byte, hdrLen)
	copy(hdr, "ZOO 2.10 Archive.\x1a")
	binary.LittleEndian.PutUint32(hdr[tagStart:tagEnd], magicTag)
	start := toUint32(t, hdrLen)
	binary.LittleEndian.PutUint32(hdr[startOff:startEnd], start)
	binary.LittleEndian.PutUint32(hdr[minusOff:minusEnd], ^start+1)

	if hdrLen >= extHdrLen && comment != "" {
		binary.LittleEndian.PutUint32(hdr[cmtPosOff:cmtPosEnd], start)
		binary.LittleEndian.PutUint16(hdr[cmtLenOff:cmtLenEnd], toUint16(t, len(comment)))
		out := make([]byte, 0, len(hdr)+len(comment))
		out = append(out, hdr...)
		out = append(out, comment...)
		return out
	}

	return hdr
}

func TestRead(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		data    []byte
		want    string
		wantErr error
	}{
		{"v2 comment", buildZoo(t, extHdrLen, "hello zoo"), "hello zoo", nil},
		{"v2 none", buildZoo(t, extHdrLen, ""), "", nil},
		{"v1 no comment", buildZoo(t, baseHdrLen, ""), "", nil},
		{"invalid", []byte("not a zoo archive"), "", zoo.ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := zoo.Read(bytes.NewReader(tt.data))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Read() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}
