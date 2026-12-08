// © Ben Garrett https://github.com/bengarrett/zipcmt

package dms

import "math"

const (
	qWinSize = 256
	qBitMask = qWinSize - 1
	qInitLoc = 251

	mWinSize = 16384
	mBitMask = mWinSize - 1
	mInitLoc = 16318
)

// bitReader reads MSB-first bits from a byte slice.
type bitReader struct {
	src []byte
	pos int
	buf uint32
	cnt uint
}

func (b *bitReader) fill(n uint) {
	const bits = 8
	for b.cnt < n {
		var next byte
		if b.pos < len(b.src) {
			next = b.src[b.pos]
			b.pos++
		}
		b.buf = (b.buf << bits) | uint32(next)
		b.cnt += 8
	}
}

func (b *bitReader) get(n uint) byte {
	if n == 0 || n > 8 {
		return 0
	}
	b.fill(n)
	b.cnt -= n
	v := (b.buf >> b.cnt) & ((1 << n) - 1)
	if v > math.MaxUint8 {
		return 0
	}
	return byte(v)
}

// unpackQuick decodes DMS mode 2 (QUICK) LZSS compression.
func unpackQuick(src []byte, outLen int) ([]byte, bool) {
	if outLen <= 0 || outLen > maxBanner {
		return nil, false
	}
	var text [qWinSize]byte
	loc := qInitLoc
	br := bitReader{src: src, pos: 0, buf: 0, cnt: 0}
	out := make([]byte, 0, outLen)

	const bits, lBits = 8, 2
	for len(out) < outLen {
		if br.get(1) != 0 {
			c := br.get(bits)
			out = append(out, c)
			text[loc&qBitMask] = c
			loc++
			continue
		}
		length := int(br.get(lBits)) + lBits
		pos := loc - int(br.get(bits)) - 1
		for range length {
			if len(out) >= outLen {
				break
			}
			c := text[pos&qBitMask]
			pos++
			out = append(out, c)
			text[loc&qBitMask] = c
			loc++
		}
	}

	return out, true
}

// unpackMedium decodes DMS mode 3 (MEDIUM) LZSS compression.
func unpackMedium(src []byte, outLen int) ([]byte, bool) {
	if outLen <= 0 || outLen > maxBanner {
		return nil, false
	}
	dCode, dLen := mediumTables()
	var text [mWinSize]byte
	loc := mInitLoc
	br := bitReader{src: src, pos: 0, buf: 0, cnt: 0}
	out := make([]byte, 0, outLen)

	const bits, minMatch = 8, 3
	for len(out) < outLen {
		if br.get(1) != 0 {
			c := br.get(bits)
			out = append(out, c)
			text[loc&mBitMask] = c
			loc++
			continue
		}
		c := br.get(bits)
		length := int(dCode[c]) + minMatch
		u := uint(dLen[c])
		c = (c << u) | br.get(u)
		u = uint(dLen[c])
		dist := (int(dCode[c]) << bits) | int((c<<u)|br.get(u))
		pos := loc - dist - 1
		for range length {
			if len(out) >= outLen {
				break
			}
			ch := text[pos&mBitMask]
			pos++
			out = append(out, ch)
			text[loc&mBitMask] = ch
			loc++
		}
	}

	return out, true
}

// mediumTables builds the 256-entry DMS MEDIUM prefix code and length tables.
//
//nolint:mnd
func mediumTables() ([256]byte, [256]byte) {
	var code, length [256]byte
	type band struct {
		count int
		rep   int
		bits  byte
	}
	bands := [...]band{
		{count: 1, rep: 32, bits: 3},
		{count: 3, rep: 16, bits: 4},
		{count: 8, rep: 8, bits: 5},
		{count: 12, rep: 4, bits: 6},
		{count: 24, rep: 2, bits: 7},
		{count: 16, rep: 1, bits: 8},
	}
	idx := 0
	var val byte
	for _, b := range bands {
		for range b.count {
			for range b.rep {
				code[idx] = val
				length[idx] = b.bits
				idx++
			}
			val++
		}
	}
	return code, length
}
