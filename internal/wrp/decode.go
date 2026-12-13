// © Ben Garrett https://github.com/bengarrett/zipcmt

package wrp

import "math"

const (
	byteBits   = 8
	byteShift  = 3
	byteMask   = 7
	capScale   = 2
	rleEscape  = 0x90
	lzwMaxBits = 12
	lzwMinBits = 9
	lzwClear   = 256
	lzwFirst   = 257
	lzwTable   = 1 << lzwMaxBits
	hufEOF     = 256
	hufMaxVals = 257
	hufBits16  = 16
)

// rleWriter decodes ARC/Warp run-length encoding into a bounded byte slice.
type rleWriter struct {
	out  []byte
	last byte
	rle  bool
}

func (w *rleWriter) put(b byte) bool {
	if w.rle {
		w.rle = false
		if b == 0 {
			if len(w.out) >= maxBanner {
				return false
			}
			w.out = append(w.out, rleEscape)
			w.last = rleEscape
			return true
		}
		count := int(b) - 1
		if len(w.out)+count > maxBanner {
			return false
		}
		for range count {
			w.out = append(w.out, w.last)
		}
		return true
	}
	if b == rleEscape {
		w.rle = true
		return true
	}
	if len(w.out) >= maxBanner {
		return false
	}
	w.out = append(w.out, b)
	w.last = b
	return true
}

func unpackRLE(src []byte) ([]byte, bool) {
	w := rleWriter{out: make([]byte, 0, len(src)), last: 0, rle: false}
	for _, b := range src {
		if !w.put(b) {
			return nil, false
		}
	}
	return w.out, true
}

// lzwReader reads variable-width codes from a Unix compress bitstream,
// starting at 9 bits per code and growing up to 12 bits as the dictionary fills.
type lzwReader struct {
	src     []byte
	pos     int
	buf     [lzwMaxBits]byte
	offset  int
	bsize   int
	nBits   int
	maxCode int
	freeEnt int
	clear   bool
}

func (r *lzwReader) refill() bool {
	if r.freeEnt > r.maxCode {
		r.nBits++
		r.maxCode = (1 << r.nBits) - 1
		if r.nBits == lzwMaxBits {
			r.maxCode = lzwTable
		}
	}
	if r.clear {
		r.nBits = lzwMinBits
		r.maxCode = (1 << r.nBits) - 1
		r.clear = false
	}
	n := copy(r.buf[:r.nBits], r.src[r.pos:])
	r.pos += n
	if n == 0 {
		return false
	}
	r.offset = 0
	r.bsize = (n * byteBits) - (r.nBits - 1)
	return true
}

func (r *lzwReader) nextCode() int {
	if (r.clear || r.offset >= r.bsize || r.freeEnt > r.maxCode) && !r.refill() {
		return -1
	}

	rOff := r.offset
	bits := r.nBits
	bi := rOff >> byteShift
	rOff &= byteMask

	code := int(r.buf[bi]) >> rOff
	bi++
	bits -= byteBits - rOff
	rOff = byteBits - rOff
	if bits >= byteBits {
		code |= int(r.buf[bi]) << rOff
		bi++
		rOff += byteBits
		bits -= byteBits
	}
	if bits > 0 {
		code |= (int(r.buf[bi]) & ((1 << bits) - 1)) << rOff
	}
	r.offset += r.nBits
	return code
}

type lzwDecoder struct {
	lr      lzwReader
	w       rleWriter
	prefix  [lzwTable]uint16
	suffix  [lzwTable]byte
	stack   [lzwTable]byte
	oldCode int
	finChar byte
}

func (d *lzwDecoder) emitString(code int) bool {
	sp := 0
	if code >= d.lr.freeEnt {
		if code > d.lr.freeEnt {
			return false
		}
		d.stack[sp] = d.finChar
		sp++
		code = d.oldCode
	}
	for code >= lzwClear {
		if sp >= len(d.stack) || code >= lzwTable {
			return false
		}
		d.stack[sp] = d.suffix[code]
		sp++
		code = int(d.prefix[code])
	}
	if sp >= len(d.stack) || code < 0 || code > math.MaxUint8 {
		return false
	}
	d.finChar = d.suffix[code]
	d.stack[sp] = d.finChar
	sp++
	for sp > 0 {
		sp--
		if !d.w.put(d.stack[sp]) {
			return false
		}
	}
	return true
}

func (d *lzwDecoder) addEntry() bool {
	if d.lr.freeEnt >= lzwTable {
		return true
	}
	if d.oldCode < 0 || d.oldCode > math.MaxUint16 {
		return false
	}
	d.prefix[d.lr.freeEnt] = uint16(d.oldCode)
	d.suffix[d.lr.freeEnt] = d.finChar
	d.lr.freeEnt++
	return true
}

// unpackLZW decodes Warp algorithm 1: a leading max-bits byte followed by
// 12-bit block-mode LZW output piped through run-length decoding.
func unpackLZW(src []byte) ([]byte, bool) {
	if len(src) < 2 || src[0] != lzwMaxBits {
		return nil, false
	}

	d := lzwDecoder{
		lr: lzwReader{
			src:     src[1:],
			pos:     0,
			buf:     [lzwMaxBits]byte{},
			offset:  0,
			bsize:   0,
			nBits:   lzwMinBits,
			maxCode: (1 << lzwMinBits) - 1,
			freeEnt: lzwFirst,
			clear:   false,
		},
		w:       rleWriter{out: make([]byte, 0, len(src)*capScale), last: 0, rle: false},
		prefix:  [lzwTable]uint16{},
		suffix:  [lzwTable]byte{},
		stack:   [lzwTable]byte{},
		oldCode: 0,
		finChar: 0,
	}
	for i := range 256 {
		d.suffix[i] = byte(i)
	}

	d.oldCode = d.lr.nextCode()
	if d.oldCode < 0 || d.oldCode > math.MaxUint8 {
		return nil, false
	}
	d.finChar = byte(d.oldCode)
	if !d.w.put(d.finChar) {
		return nil, false
	}

	for {
		code := d.lr.nextCode()
		if code < 0 {
			break
		}
		if code == lzwClear {
			clear(d.prefix[:256])
			d.lr.clear = true
			d.lr.freeEnt = lzwFirst - 1
			code = d.lr.nextCode()
			if code < 0 {
				break
			}
		}
		if !d.emitString(code) || !d.addEntry() {
			return nil, false
		}
		d.oldCode = code
	}

	return d.w.out, true
}

// lsbReader reads bits least significant bit first for Huffman decoding.
type lsbReader struct {
	src []byte
	pos int
	buf uint32
	cnt uint
	err bool
}

func (r *lsbReader) get(bits uint) uint16 {
	for r.cnt < bits {
		if r.pos >= len(r.src) {
			r.err = true
			return 0
		}
		r.buf |= uint32(r.src[r.pos]) << r.cnt
		r.pos++
		r.cnt += byteBits
	}
	v := r.buf & ((1 << bits) - 1)
	r.buf >>= bits
	r.cnt -= bits
	if v > math.MaxUint16 {
		r.err = true
		return 0
	}
	return uint16(v)
}

// unpackHuffman decodes Warp algorithm 2: an ARC-style Huffman tree and
// bitstream piped through run-length decoding.
func unpackHuffman(src []byte) ([]byte, bool) {
	const (
		leafBit  = 0x8000
		leafMask = 0xFFFF
		eofNode  = leafMask - hufEOF
	)

	br := lsbReader{src: src, pos: 0, buf: 0, cnt: 0, err: false}
	numNodes := int(br.get(hufBits16))
	if br.err || numNodes >= hufMaxVals {
		return nil, false
	}

	var nodes [2 * hufMaxVals]uint16
	nodes[0] = eofNode
	nodes[1] = eofNode
	for i := range numNodes {
		nodes[2*i] = br.get(hufBits16)
		nodes[2*i+1] = br.get(hufBits16)
		if br.err {
			return nil, false
		}
	}

	w := rleWriter{out: make([]byte, 0, len(src)*capScale), last: 0, rle: false}
	for {
		node := uint16(0)
		for node&leafBit == 0 {
			idx := int(node)
			if idx >= hufMaxVals {
				return nil, false
			}
			bit := int(br.get(1))
			if br.err {
				return nil, false
			}
			node = nodes[2*idx+bit]
		}
		val := leafMask - int(node)
		if val == hufEOF {
			return w.out, true
		}
		if val < 0 || val > 0xFF {
			return nil, false
		}
		if !w.put(byte(val)) {
			return nil, false
		}
	}
}
