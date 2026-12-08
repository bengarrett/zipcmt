package dms_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/bengarrett/zipcmt/internal/dms"
)

const (
	hdrLen      = 56
	trkHdrLen   = 20
	trkNumStart = 2
	trkNumEnd   = 4
	trkBanner   = 0xFFFF
	packStart   = 6
	packEnd     = 8
	unpStart    = 10
	unpEnd      = 12
	modeIdx     = 13
	modeStore   = 0
	modeRLE     = 1
	modeQuick   = 2
)

func toUint16(t *testing.T, v int) uint16 {
	t.Helper()
	if v < 0 || v > math.MaxUint16 {
		t.Fatalf("value out of uint16 range: %d", v)
		return 0
	}
	return uint16(v)
}

func buildDMS(t *testing.T, track uint16, mode byte, payload []byte, unpLen int) []byte {
	t.Helper()

	hdr := make([]byte, hdrLen)
	copy(hdr, "DMS!")

	trk := make([]byte, trkHdrLen)
	trk[0] = 'T'
	trk[1] = 'R'
	binary.BigEndian.PutUint16(trk[trkNumStart:trkNumEnd], track)
	binary.BigEndian.PutUint16(trk[packStart:packEnd], toUint16(t, len(payload)))
	binary.BigEndian.PutUint16(trk[unpStart:unpEnd], toUint16(t, unpLen))
	trk[modeIdx] = mode

	out := make([]byte, 0, hdrLen+trkHdrLen+len(payload))
	out = append(out, hdr...)
	out = append(out, trk...)
	out = append(out, payload...)
	return out
}

func TestRead(t *testing.T) {
	t.Parallel()

	// RLE: "A" + 5x'-' (0x90 0x05 '-') + "B"
	rlePayload := []byte{'A', 0x90, 0x05, '-', 'B'}

	tests := []struct {
		name    string
		data    []byte
		want    string
		wantErr error
	}{
		{"stored banner", buildDMS(t, trkBanner, modeStore, []byte("hello dms"), 9), "hello dms", nil},
		{"rle banner", buildDMS(t, trkBanner, modeRLE, rlePayload, 7), "A-----B", nil},
		{"compressed skipped", buildDMS(t, trkBanner, modeQuick, []byte{1, 2, 3}, 10), "", nil},
		{"no banner track", buildDMS(t, 0, modeStore, []byte("track0"), 6), "", nil},
		{"invalid", []byte("not a dms archive"), "", dms.ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := dms.Read(bytes.NewReader(tt.data))
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Read() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Read() = %q, want %q", got, tt.want)
			}
		})
	}
}
