package arj_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"math"
	"testing"

	"github.com/bengarrett/zipcmt/internal/arj"
)

const (
	magicByte0  = 0x60
	magicByte1  = 0xEA
	minFirstHdr = 30
	prefixLen   = 4
	crcLen      = 4
	extEndLen   = 2
	arjHdrType  = 2 // main header type in byte 10
	hdrTypeIdx  = 10
)

func toUint16(t *testing.T, v int) uint16 {
	t.Helper()
	if v < 0 || v > math.MaxUint16 {
		t.Fatalf("value out of uint16 range: %d", v)
		return 0
	}
	return uint16(v)
}

func buildARJ(t *testing.T, filename, comment string) []byte {
	t.Helper()

	basicLen := minFirstHdr + len(filename) + 1 + len(comment) + 1
	basic := make([]byte, basicLen)
	basic[0] = minFirstHdr
	basic[hdrTypeIdx] = arjHdrType
	copy(basic[minFirstHdr:], filename)
	copy(basic[minFirstHdr+len(filename)+1:], comment)

	var prefix [prefixLen]byte
	prefix[0] = magicByte0
	prefix[1] = magicByte1
	binary.LittleEndian.PutUint16(prefix[2:prefixLen], toUint16(t, len(basic)))

	var crcBuf [crcLen]byte
	binary.LittleEndian.PutUint32(crcBuf[:], crc32.ChecksumIEEE(basic))

	out := make([]byte, 0, prefixLen+len(basic)+crcLen+extEndLen+prefixLen)
	out = append(out, prefix[:]...)
	out = append(out, basic...)
	out = append(out, crcBuf[:]...)
	out = append(out, 0x00, 0x00)                   // no extended headers
	out = append(out, magicByte0, magicByte1, 0, 0) // end of archive
	return out
}

func TestRead(t *testing.T) {
	t.Parallel()

	badCRC := buildARJ(t, "test.arj", "hello arj")
	badCRC[len(badCRC)-7] ^= 0xFF

	tests := []struct {
		name    string
		data    []byte
		want    string
		wantErr error
	}{
		{"comment", buildARJ(t, "test.arj", "hello arj"), "hello arj", nil},
		{"no comment", buildARJ(t, "test.arj", ""), "", nil},
		{"bad crc", badCRC, "", arj.ErrInvalid},
		{"invalid", []byte("not an arj archive"), "", arj.ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := arj.Read(bytes.NewReader(tt.data))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Read() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}
