// © Ben Garrett https://github.com/bengarrett/zipcmt

package wrp_test

import (
	"bytes"
	"encoding/binary"
	"errors"
	"math"
	"testing"

	"github.com/bengarrett/zipcmt/internal/wrp"
)

func buildWRP(t *testing.T, track uint16, algo byte, payload []byte) []byte {
	t.Helper()

	n := len(payload)
	if n < 0 || n > math.MaxUint32 {
		t.Fatalf("payload too large: %d", n)
		return nil
	}
	var hdr [26]byte
	copy(hdr[:10], "Warp v1.1\x00")
	binary.BigEndian.PutUint16(hdr[10:12], track)
	copy(hdr[12:18], []byte{0xFF, 0xFF, 0xFF, 0xFF, 0xFF, 0xFF})
	hdr[19] = algo
	binary.BigEndian.PutUint32(hdr[22:26], uint32(n))
	return append(hdr[:], payload...)
}

func TestReadStore(t *testing.T) {
	t.Parallel()

	want := "Hello from Warp v1.1!"
	data := buildWRP(t, 0xFFFF, 0, []byte(want))
	got, err := wrp.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got != want {
		t.Errorf("Read() = %q, want %q", got, want)
	}
}

func TestReadRLE(t *testing.T) {
	t.Parallel()

	// 'A' followed by 0x90 0x05 -> 5 'A's; 0x90 0x00 -> literal 0x90.
	payload := []byte{'A', 0x90, 5, 'B', 0x90, 0, 'C'}
	want := "AAAAAB\x90C"
	data := buildWRP(t, 0xFFFF, 3, payload)
	got, err := wrp.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got != want {
		t.Errorf("Read() = %q, want %q", got, want)
	}
}

func TestReadHuffman(t *testing.T) {
	t.Parallel()

	// 1-node tree: bit 0 -> 'X' (-(0x58+1) = -89), bit 1 -> SPEOF (-(256+1) = -257).
	var buf bytes.Buffer
	_ = binary.Write(&buf, binary.LittleEndian, int16(1))
	_ = binary.Write(&buf, binary.LittleEndian, int16(-(int('X') + 1)))
	_ = binary.Write(&buf, binary.LittleEndian, int16(-(256 + 1)))
	// LSB-first bits: 0, 0, 0, 1 -> "XXX" then SPEOF = 0b00001000 = 0x08.
	buf.WriteByte(0x08)

	data := buildWRP(t, 0xFFFF, 2, buf.Bytes())
	got, err := wrp.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got != "XXX" {
		t.Errorf("Read() = %q, want %q", got, "XXX")
	}
}

func TestReadNoBanner(t *testing.T) {
	t.Parallel()

	data := buildWRP(t, 0, 0, []byte("disk track 0"))
	got, err := wrp.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got != "" {
		t.Errorf("Read() = %q, want empty", got)
	}
}

func TestReadInvalid(t *testing.T) {
	t.Parallel()

	_, err := wrp.Read(bytes.NewReader([]byte("not a warp file")))
	if !errors.Is(err, wrp.ErrInvalid) {
		t.Errorf("Read() error = %v, want %v", err, wrp.ErrInvalid)
	}
}

func TestReadMultipleBanners(t *testing.T) {
	t.Parallel()

	first := buildWRP(t, 0xFFFF, 0, []byte("First banner"))
	middle := buildWRP(t, 0, 0, []byte("disk track 0 payload"))
	second := buildWRP(t, 0xFFFF, 0, []byte("Second banner\x00"))
	data := make([]byte, 0, len(first)+len(middle)+len(second))
	data = append(data, first...)
	data = append(data, middle...)
	data = append(data, second...)

	want := "First banner\n\nSecond banner"
	got, err := wrp.Read(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Read() error = %v", err)
	}
	if got != want {
		t.Errorf("Read() = %q, want %q", got, want)
	}
}
