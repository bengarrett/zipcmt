// © Ben Garrett https://github.com/bengarrett/zipcmt

package dms

const (
	hNC        = 510   // number of character/length symbols (256 literals + 254 lengths)
	hNPT       = 20    // max position-code symbols
	hNP1       = 14    // HEAVY1 position tree size (8 KiB window)
	hNP2       = 15    // HEAVY2 position tree size (16 KiB window)
	hWinSize   = 16384 // max sliding window size (HEAVY2)
	hCTableBit = 12    // lookup table bits for character Huffman tree
	hPTableBit = 8     // lookup table bits for position Huffman tree
	hMaxLen    = 16    // max Huffman code length in bits
	hMinMatch  = 3     // minimum LZSS match length
	hByteMask  = 0xff
	hWordMask  = 0xffff
	hBits      = 8
	hLitCount  = 256
)

type heavyDecoder struct {
	br       bitReader
	cLen     [hNC]byte
	ptLen    [hNPT]byte
	cTable   [1 << hCTableBit]uint16
	ptTable  [1 << hPTableBit]uint16
	left     [2 * hNC]uint16
	right    [2 * hNC]uint16
	np       int
	winMask  int
	text     [hWinSize]byte
	textLoc  int
	flags    byte
	hasTrees bool
}

func (h *heavyDecoder) getBits(n uint) uint16 {
	var v uint16
	for n > hBits {
		v = (v << hBits) | uint16(h.br.get(hBits))
		n -= hBits
	}
	if n > 0 {
		v = (v << n) | uint16(h.br.get(n))
	}
	return v
}

func (h *heavyDecoder) peekBits(n uint) uint16 {
	h.br.fill(n)
	v := (h.br.buf >> (h.br.cnt - n)) & ((1 << n) - 1)
	return uint16(v & hWordMask)
}

func (h *heavyDecoder) dropBits(n uint) {
	h.br.fill(n)
	h.br.cnt -= n
}

func (h *heavyDecoder) makeTable(nchar int, bitlen []byte, tablebits uint, table []uint16) bool {
	var count [hMaxLen + 1]uint16
	var weight [hMaxLen + 1]uint16
	var start [hMaxLen + 2]uint16

	for i := range nchar {
		l := bitlen[i]
		if l > hMaxLen {
			return false
		}
		count[l]++
	}

	const startShift = 16
	for i := 1; i <= hMaxLen; i++ {
		start[i+1] = start[i] + (count[i] << (startShift - i))
	}
	if start[hMaxLen+1] != 0 {
		return false
	}

	jutbits := startShift - tablebits
	for i := uint(1); i <= tablebits; i++ {
		start[i] >>= jutbits
		weight[i] = 1 << (tablebits - i)
	}
	for i := tablebits + 1; i <= hMaxLen; i++ {
		weight[i] = 1 << (startShift - i)
	}

	i := start[tablebits+1] >> jutbits
	if i != 0 {
		k := uint16(1 << tablebits)
		for i != k {
			table[i] = 0
			i++
		}
	}

	if nchar < 0 || nchar > hNC {
		return false
	}
	avail := uint16(nchar & hWordMask)
	mask := uint16(1 << (startShift - 1 - tablebits))
	for ch := range nchar {
		l := uint(bitlen[ch])
		if l == 0 {
			continue
		}
		nextcode := start[l] + weight[l]
		ok := h.insertTableEntry(uint16(ch), l, tablebits, jutbits, mask, start[l], nextcode, table, &avail)
		if !ok {
			return false
		}
		start[l] = nextcode
	}

	return true
}

func (h *heavyDecoder) insertTableEntry(
	ch uint16, l, tablebits, jutbits uint, mask, startCode, nextCode uint16, table []uint16, avail *uint16,
) bool {
	if l <= tablebits {
		for j := startCode; j < nextCode; j++ {
			if int(j) >= len(table) {
				return false
			}
			table[j] = ch
		}
		return true
	}

	k := startCode
	p := &table[k>>jutbits]
	for j := l - tablebits; j != 0; j-- {
		if *p == 0 {
			if int(*avail) >= len(h.left) {
				return false
			}
			h.right[*avail] = 0
			h.left[*avail] = 0
			*p = *avail
			*avail++
		}
		if k&mask != 0 {
			p = &h.right[*p]
		} else {
			p = &h.left[*p]
		}
		k <<= 1
	}
	*p = ch
	return true
}

func (h *heavyDecoder) readTreeC() bool {
	const numBits = 9
	n := int(h.getBits(numBits))
	if n == 0 {
		c := h.getBits(numBits)
		for i := range h.cLen {
			h.cLen[i] = 0
		}
		for i := range h.cTable {
			h.cTable[i] = c
		}
		return true
	}
	if n > hNC {
		return false
	}

	const lenBits = 5
	i := 0
	for i < n {
		c := int(h.getBits(lenBits))
		if c == 0 {
			const runBits = 5
			c = int(h.getBits(runBits)) + 1
			for range c {
				if i >= hNC {
					return false
				}
				h.cLen[i] = 0
				i++
			}
			continue
		}
		h.cLen[i] = byte(c & hByteMask)
		i++
	}
	for i < hNC {
		h.cLen[i] = 0
		i++
	}
	return h.makeTable(hNC, h.cLen[:], hCTableBit, h.cTable[:])
}

func (h *heavyDecoder) readTreeP() bool {
	const numBits = 5
	n := int(h.getBits(numBits))
	if n == 0 {
		c := h.getBits(numBits)
		for i := range h.ptLen {
			h.ptLen[i] = 0
		}
		for i := range h.ptTable {
			h.ptTable[i] = c
		}
		return true
	}
	if n > h.np {
		return false
	}

	const lenBits = 4
	i := 0
	for i < n {
		c := int(h.getBits(lenBits))
		if c == 0 {
			const runBits = 4
			c = int(h.getBits(runBits)) + 1
			for range c {
				if i >= h.np {
					return false
				}
				h.ptLen[i] = 0
				i++
			}
			continue
		}
		h.ptLen[i] = byte(c & hByteMask)
		i++
	}
	for i < h.np {
		h.ptLen[i] = 0
		i++
	}
	return h.makeTable(h.np, h.ptLen[:], hPTableBit, h.ptTable[:])
}

func (h *heavyDecoder) decodeC() (uint16, bool) {
	j := h.cTable[h.peekBits(hCTableBit)]
	if int(j) >= hNC {
		mask := uint16(1 << (hMaxLen - 1 - hCTableBit))
		peek := h.peekBits(hMaxLen)
		for int(j) >= hNC {
			if int(j) >= len(h.left) {
				return 0, false
			}
			if peek&mask != 0 {
				j = h.right[j]
			} else {
				j = h.left[j]
			}
			mask >>= 1
			if mask == 0 && int(j) >= hNC {
				return 0, false
			}
		}
	}
	h.dropBits(uint(h.cLen[j]))
	return j, true
}

func (h *heavyDecoder) decodeP() (uint16, bool) {
	j := h.ptTable[h.peekBits(hPTableBit)]
	if int(j) >= h.np {
		mask := uint16(1 << (hMaxLen - 1 - hPTableBit))
		peek := h.peekBits(hMaxLen)
		for int(j) >= h.np {
			if int(j) >= len(h.left) {
				return 0, false
			}
			if peek&mask != 0 {
				j = h.right[j]
			} else {
				j = h.left[j]
			}
			mask >>= 1
			if mask == 0 && int(j) >= h.np {
				return 0, false
			}
		}
	}
	h.dropBits(uint(h.ptLen[j]))
	if j == 0 {
		return 0, true
	}
	shift := uint(j - 1)
	return (1 << shift) + h.getBits(shift), true
}

func newHeavyDecoder(src []byte, heavy2 bool, flags byte) heavyDecoder {
	np := hNP1
	winMask := 0x1fff
	if heavy2 {
		np = hNP2
		winMask = 0x3fff
	}
	return heavyDecoder{
		br:       bitReader{src: src, pos: 0, buf: 0, cnt: 0},
		cLen:     [hNC]byte{},
		ptLen:    [hNPT]byte{},
		cTable:   [1 << hCTableBit]uint16{},
		ptTable:  [1 << hPTableBit]uint16{},
		left:     [2 * hNC]uint16{},
		right:    [2 * hNC]uint16{},
		np:       np,
		winMask:  winMask,
		text:     [hWinSize]byte{},
		textLoc:  0,
		flags:    flags,
		hasTrees: false,
	}
}

// unpackHeavy decodes DMS modes 5 (HEAVY1) and 6 (HEAVY2) LZH compression.
func unpackHeavy(src []byte, outLen int, heavy2 bool, flags byte) ([]byte, bool) {
	if outLen <= 0 || outLen > maxBanner {
		return nil, false
	}

	h := newHeavyDecoder(src, heavy2, flags)

	// Bit 1 of track flags (0x02) indicates Huffman trees are present.
	if flags&0x02 != 0 || !h.hasTrees {
		if !h.readTreeC() || !h.readTreeP() {
			return nil, false
		}
		h.hasTrees = true
	}

	out := make([]byte, 0, outLen)
	for len(out) < outLen {
		c, ok := h.decodeC()
		if !ok {
			return nil, false
		}
		if c < hLitCount {
			b := byte(c & hByteMask)
			out = append(out, b)
			h.text[h.textLoc&h.winMask] = b
			h.textLoc++
			continue
		}
		length := int(c) - hLitCount + hMinMatch
		dist, ok := h.decodeP()
		if !ok {
			return nil, false
		}
		pos := h.textLoc - int(dist) - 1
		for range length {
			if len(out) >= outLen {
				break
			}
			b := h.text[pos&h.winMask]
			pos++
			out = append(out, b)
			h.text[h.textLoc&h.winMask] = b
			h.textLoc++
		}
	}

	return out, true
}
