package rar_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/bengarrett/zipcmt/internal/rar"
)

const (
	r14HdrBase   = 7
	r14FlagCmt   = 0x02
	r14SizeLen   = 2
	r4BaseLen    = 7
	r4TypeOff    = 2
	r4FlagsOff   = 3
	r4SizeOff    = 5
	r4PackEnd    = 4
	r4SubMin     = 25
	r4SubMethod  = 18
	r4SubNameLen = 19
	r4SubNameEnd = 21
	r4SubNameOff = 25
	r4TypeSub    = 0x7A
	r4FlagData   = 0x8000
	r4MethodStor = 0x30
	r4MethodComp = 0x33
	r5CRCLen     = 4
	r5TypeServ   = 3
	r5FlagData   = 0x02
	r5NameLen    = 3
)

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

func buildRAR14(t *testing.T, comment string) []byte {
	t.Helper()

	hdrSize := r14HdrBase + len(comment)
	out := make([]byte, 0, hdrSize)
	out = append(out, 0x52, 0x45, 0x7E, 0x5E)
	var sizeBuf [r14SizeLen]byte
	binary.LittleEndian.PutUint16(sizeBuf[:], toUint16(t, hdrSize))
	out = append(out, sizeBuf[:]...)
	if comment != "" {
		out = append(out, r14FlagCmt)
		out = append(out, comment...)
	} else {
		out = append(out, 0x00)
	}
	return out
}

func buildRAR4Sub(t *testing.T, comment string, method byte) []byte {
	t.Helper()

	name := "CMT"
	extra := make([]byte, r4SubMin+len(name))
	binary.LittleEndian.PutUint32(extra[0:r4PackEnd], toUint32(t, len(comment)))
	extra[r4SubMethod] = method
	binary.LittleEndian.PutUint16(extra[r4SubNameLen:r4SubNameEnd], toUint16(t, len(name)))
	copy(extra[r4SubNameOff:], name)

	var base [r4BaseLen]byte
	base[r4TypeOff] = r4TypeSub
	binary.LittleEndian.PutUint16(base[r4FlagsOff:r4SizeOff], r4FlagData)
	binary.LittleEndian.PutUint16(base[r4SizeOff:r4BaseLen], toUint16(t, r4BaseLen+len(extra)))

	sig := []byte{0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x00}
	out := make([]byte, 0, len(sig)+len(base)+len(extra)+len(comment))
	out = append(out, sig...)
	out = append(out, base[:]...)
	out = append(out, extra...)
	out = append(out, comment...)
	return out
}

func buildRAR5(t *testing.T, comment string) []byte {
	t.Helper()

	cmtByte := toByte(t, len(comment))
	body := []byte{
		r5TypeServ, r5FlagData, cmtByte,
		0, cmtByte, 0, 0, 0, r5NameLen,
		'C', 'M', 'T',
	}

	sig := []byte{0x52, 0x61, 0x72, 0x21, 0x1A, 0x07, 0x01, 0x00}
	out := make([]byte, 0, len(sig)+r5CRCLen+1+len(body)+len(comment))
	out = append(out, sig...)
	out = append(out, 0, 0, 0, 0)
	out = append(out, toByte(t, len(body)))
	out = append(out, body...)
	out = append(out, comment...)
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
		{"rar14 comment", buildRAR14(t, "hello rar14"), "hello rar14", nil},
		{"rar14 none", buildRAR14(t, ""), "", nil},
		{"rar4 stored", buildRAR4Sub(t, "hello rar4", r4MethodStor), "hello rar4", nil},
		{"rar4 compressed skipped", buildRAR4Sub(t, "compressed", r4MethodComp), "", nil},
		{"rar5 comment", buildRAR5(t, "hello rar5"), "hello rar5", nil},
		{"rar5 none", buildRAR5(t, ""), "", nil},
		{"invalid", []byte("not a rar archive"), "", rar.ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := rar.Read(bytes.NewReader(tt.data))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Read() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}
