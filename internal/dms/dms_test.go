package dms_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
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
	rleStart    = 8
	rleEnd      = 10
	unpStart    = 10
	unpEnd      = 12
	flagsIdx    = 12
	modeIdx     = 13
	modeStore   = 0
	modeRLE     = 1
	modeQuick   = 2
	modeMedium  = 3
	modeHeavy1  = 5
	modeHeavy2  = 6
	modeUnknown = 7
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
	binary.BigEndian.PutUint16(trk[rleStart:rleEnd], toUint16(t, unpLen))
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
		{"rle escape literal", buildDMS(t, trkBanner, modeRLE, []byte{'X', 0x90, 0x00, 'Y'}, 3), "X\x90Y", nil},
		{"rle long run", buildDMS(t, trkBanner, modeRLE, []byte{0x90, 0xFF, 'Z', 0x00, 0x04}, 4), "ZZZZ", nil},
		{"unsupported mode skipped", buildDMS(t, trkBanner, modeUnknown, []byte{1, 2, 3}, 10), "", nil},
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

func appendTrack(t *testing.T, dst []byte, track uint16, mode byte, payload []byte, unpLen int) []byte {
	t.Helper()

	trk := make([]byte, trkHdrLen)
	trk[0] = 'T'
	trk[1] = 'R'
	binary.BigEndian.PutUint16(trk[trkNumStart:trkNumEnd], track)
	binary.BigEndian.PutUint16(trk[packStart:packEnd], toUint16(t, len(payload)))
	binary.BigEndian.PutUint16(trk[rleStart:rleEnd], toUint16(t, unpLen))
	binary.BigEndian.PutUint16(trk[unpStart:unpEnd], toUint16(t, unpLen))
	trk[modeIdx] = mode

	dst = append(dst, trk...)
	return append(dst, payload...)
}

func TestReadAllMultipleBanners(t *testing.T) {
	t.Parallel()

	data := buildDMS(t, trkBanner, modeStore, []byte("first"), 5)
	data = appendTrack(t, data, 0, modeStore, []byte("disk-track-data"), 15)
	data = appendTrack(t, data, trkBanner, modeStore, []byte("second"), 6)

	got, err := dms.ReadAll(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if len(got) != 2 || got[0] != "first" || got[1] != "second" {
		t.Fatalf("ReadAll() = %#v, want [\"first\" \"second\"]", got)
	}

	joined, err := dms.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if joined != "first\n\nsecond" {
		t.Errorf("Read() = %q, want %q", joined, "first\n\nsecond")
	}
}

type nonSeeker struct {
	r io.Reader
}

func (n nonSeeker) Read(p []byte) (int, error) {
	return n.r.Read(p) //nolint:wrapcheck
}

type bitWriter struct {
	buf []byte
	cur byte
	cnt uint
}

func (w *bitWriter) writeBits(v uint32, n uint) {
	for i := int(n) - 1; i >= 0; i-- {
		w.cur = (w.cur << 1) | byte((v>>uint(i))&1)
		w.cnt++
		if w.cnt == 8 {
			w.buf = append(w.buf, w.cur)
			w.cur = 0
			w.cnt = 0
		}
	}
}

func (w *bitWriter) bytes() []byte {
	if w.cnt > 0 {
		w.buf = append(w.buf, w.cur<<(8-w.cnt))
		w.cur = 0
		w.cnt = 0
	}
	return w.buf
}

func TestReadCompressedModes(t *testing.T) {
	t.Parallel()

	t.Run("quick and medium literals", func(t *testing.T) {
		t.Parallel()

		var bw bitWriter
		for _, b := range []byte("HI") {
			bw.writeBits(1, 1)
			bw.writeBits(uint32(b), 8)
		}
		payload := bw.bytes()

		for _, m := range []byte{modeQuick, modeMedium} {
			data := buildDMS(t, trkBanner, m, payload, 2)
			got, err := dms.Read(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("mode %d Read() error = %v", m, err)
			}
			if got != "HI" {
				t.Errorf("mode %d Read() = %q, want %q", m, got, "HI")
			}
		}
	})

	t.Run("heavy single-symbol tree", func(t *testing.T) {
		t.Parallel()

		var bw bitWriter
		bw.writeBits(0, 9)   // c_tree n=0 (single symbol)
		bw.writeBits('A', 9) // literal 'A'
		bw.writeBits(0, 5)   // pt_tree n=0 (single symbol)
		bw.writeBits(0, 5)   // position 0
		payload := bw.bytes()

		for _, m := range []byte{modeHeavy1, modeHeavy2} {
			data := buildDMS(t, trkBanner, m, payload, 3)
			data[hdrLen+flagsIdx] = 0x02
			got, err := dms.Read(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("mode %d Read() error = %v", m, err)
			}
			if got != "AAA" {
				t.Errorf("mode %d Read() = %q, want %q", m, got, "AAA")
			}
		}
	})

	t.Run("skipBytes non-seeker fallback", func(t *testing.T) {
		t.Parallel()

		data := buildDMS(t, 0, modeStore, []byte("disk-track-data"), 15)
		data = appendTrack(t, data, trkBanner, modeStore, []byte("after"), 5)

		got, err := dms.Read(nonSeeker{r: bytes.NewReader(data)})
		if err != nil {
			t.Fatalf("Read() error = %v", err)
		}
		if got != "after" {
			t.Errorf("Read() = %q, want %q", got, "after")
		}
	})
}
