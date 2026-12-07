package lha_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/bengarrett/zipcmt/internal/lha"
)

const (
	extComment   = 0x3F
	methodStart  = 2
	methodEnd    = 7
	compStart    = 7
	compEnd      = 11
	levelIdx     = 20
	nameLenIdx   = 21
	nameOff      = 22
	basePad      = 2
	lvl1Extra    = 5
	lvl2         = 2
	lvl2BaseLen  = 26
	lvl2ExtOff   = 24
	lvl3         = 3
	lvl3BaseLen  = 32
	lvl3WordSize = 4
	lvl3HdrOff   = 24
	lvl3ExtOff   = 28
	ext16Tail    = 2
	ext32Tail    = 4
	sampleName   = "test.txt"
)

func buildExt16(comment string) []byte {
	if comment == "" {
		return nil
	}
	ext := make([]byte, 1+len(comment)+ext16Tail)
	ext[0] = extComment
	copy(ext[1:], comment)
	binary.LittleEndian.PutUint16(ext[len(ext)-ext16Tail:], 0)
	return ext
}

func buildExt32(comment string) []byte {
	if comment == "" {
		return nil
	}
	ext := make([]byte, 1+len(comment)+ext32Tail)
	ext[0] = extComment
	copy(ext[1:], comment)
	binary.LittleEndian.PutUint32(ext[len(ext)-ext32Tail:], 0)
	return ext
}

func toByte(t *testing.T, v int) byte {
	t.Helper()
	if v < 0 || v > math.MaxUint8 {
		t.Fatalf("value out of byte range: %d", v)
		return 0
	}
	return byte(v)
}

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

func buildLevel0(t *testing.T, comment string) []byte {
	t.Helper()

	fullName := sampleName
	if comment != "" {
		fullName += "\x00" + comment
	}
	hdrLen := nameOff + len(fullName) + basePad

	hdr := make([]byte, hdrLen, hdrLen+1)
	hdr[0] = toByte(t, hdrLen-basePad)
	copy(hdr[methodStart:methodEnd], "-lh0-")
	hdr[levelIdx] = 0
	hdr[nameLenIdx] = toByte(t, len(fullName))
	copy(hdr[nameOff:], fullName)
	hdr = append(hdr, 0x00)
	return hdr
}

func buildLevel1(t *testing.T, comment string) []byte {
	t.Helper()

	ext := buildExt16(comment)
	baseLen := nameOff + len(sampleName) + lvl1Extra

	base := make([]byte, baseLen)
	base[0] = toByte(t, baseLen-basePad)
	copy(base[methodStart:methodEnd], "-lh5-")
	binary.LittleEndian.PutUint32(base[compStart:compEnd], toUint32(t, len(ext)))
	base[levelIdx] = 1
	base[nameLenIdx] = toByte(t, len(sampleName))
	copy(base[nameOff:], sampleName)
	binary.LittleEndian.PutUint16(base[len(base)-ext16Tail:], toUint16(t, len(ext)))

	out := make([]byte, 0, len(base)+len(ext)+1)
	out = append(out, base...)
	out = append(out, ext...)
	out = append(out, 0x00)
	return out
}

func buildLevel2(t *testing.T, comment string) []byte {
	t.Helper()

	ext := buildExt16(comment)
	totalHdr := lvl2BaseLen + len(ext)

	base := make([]byte, lvl2BaseLen)
	binary.LittleEndian.PutUint16(base[0:basePad], toUint16(t, totalHdr))
	copy(base[methodStart:methodEnd], "-lh5-")
	base[levelIdx] = lvl2
	binary.LittleEndian.PutUint16(base[lvl2ExtOff:lvl2BaseLen], toUint16(t, len(ext)))

	out := make([]byte, 0, totalHdr+basePad)
	out = append(out, base...)
	out = append(out, ext...)
	out = append(out, 0x00, 0x00)
	return out
}

func buildLevel3(t *testing.T, comment string) []byte {
	t.Helper()

	ext := buildExt32(comment)
	totalHdr := lvl3BaseLen + len(ext)

	base := make([]byte, lvl3BaseLen)
	binary.LittleEndian.PutUint16(base[0:basePad], lvl3WordSize)
	copy(base[methodStart:methodEnd], "-lh5-")
	base[levelIdx] = lvl3
	binary.LittleEndian.PutUint32(base[lvl3HdrOff:lvl3ExtOff], toUint32(t, totalHdr))
	binary.LittleEndian.PutUint32(base[lvl3ExtOff:lvl3BaseLen], toUint32(t, len(ext)))

	out := make([]byte, 0, totalHdr+basePad)
	out = append(out, base...)
	out = append(out, ext...)
	out = append(out, 0x00, 0x00)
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
		{"level0 comment", buildLevel0(t, "hello lha0"), "hello lha0", nil},
		{"level0 none", buildLevel0(t, ""), "", nil},
		{"level1 comment", buildLevel1(t, "hello lha1"), "hello lha1", nil},
		{"level1 none", buildLevel1(t, ""), "", nil},
		{"level2 comment", buildLevel2(t, "hello lha2"), "hello lha2", nil},
		{"level2 none", buildLevel2(t, ""), "", nil},
		{"level3 comment", buildLevel3(t, "hello lha3"), "hello lha3", nil},
		{"invalid", []byte("not an lha archive at all"), "", lha.ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := lha.Read(bytes.NewReader(tt.data))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Read() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}
