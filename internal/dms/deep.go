// © Ben Garrett https://github.com/bengarrett/zipcmt

package dms

const (
	dWinSize = 16384
	dBitMask = dWinSize - 1
	dInitLoc = dWinSize - 60 // 16324 (0x3fc4): DBUFSIZ - F

	dMaxMatch = 60
	dMinMatch = 3
	dByteSize = 256
	dPairStep = 2
	dNChar    = dByteSize - dMinMatch + dMaxMatch + 1 // 314
	dTSize    = dNChar*2 - 1                          // 627
	dRNode    = dTSize - 1                            // 626
	dMaxFreq  = 0x8000
)

type deepDecoder struct {
	br   bitReader
	freq [dTSize + 1]int
	prnt [dTSize + dNChar]int
	son  [dTSize]int
}

func newDeepDecoder(src []byte) *deepDecoder {
	d := &deepDecoder{
		br:   bitReader{src: src, pos: 0, buf: 0, cnt: 0},
		freq: [dTSize + 1]int{},
		prnt: [dTSize + dNChar]int{},
		son:  [dTSize]int{},
	}
	d.startHuff()
	return d
}

func (d *deepDecoder) startHuff() {
	for i := range dNChar {
		d.freq[i] = 1
		d.son[i] = i + dTSize
		d.prnt[i+dTSize] = i
	}
	i, j := 0, dNChar
	for j <= dRNode {
		d.freq[j] = d.freq[i] + d.freq[i+1]
		d.son[j] = i
		d.prnt[i] = j
		d.prnt[i+1] = j
		i += 2
		j++
	}
	d.freq[dTSize] = 0xffff
	d.prnt[dRNode] = 0
}

func (d *deepDecoder) reconst() {
	// Collect leaf nodes in the first half of the table and halve their frequencies.
	j := 0
	for i := range dTSize {
		if d.son[i] >= dTSize {
			d.freq[j] = (d.freq[i] + 1) / dPairStep
			d.son[j] = d.son[i]
			j++
		}
	}
	// Connect sons to make parents.
	for i, j := 0, dNChar; j < dTSize; i, j = i+dPairStep, j+1 {
		k := i + 1
		f := d.freq[i] + d.freq[k]
		d.freq[j] = f
		k = j - 1
		for f < d.freq[k] {
			k--
		}
		k++
		l := j - k
		copy(d.freq[k+1:k+1+l], d.freq[k:k+l])
		d.freq[k] = f
		copy(d.son[k+1:k+1+l], d.son[k:k+l])
		d.son[k] = i
	}
	// Connect parents.
	for i := range dTSize {
		k := d.son[i]
		if k >= dTSize {
			d.prnt[k] = i
		} else {
			d.prnt[k] = i
			d.prnt[k+1] = i
		}
	}
}

func (d *deepDecoder) update(c int) {
	if d.freq[dRNode] == dMaxFreq {
		d.reconst()
	}
	c = d.prnt[c+dTSize]
	for c != 0 {
		d.freq[c]++
		k := d.freq[c]
		// Swap nodes if ordering is violated.
		l := c + 1
		if k > d.freq[l] {
			for k > d.freq[l+1] {
				l++
			}
			d.freq[c] = d.freq[l]
			d.freq[l] = k

			i := d.son[c]
			d.prnt[i] = l
			if i < dTSize {
				d.prnt[i+1] = l
			}

			j := d.son[l]
			d.son[l] = i

			d.prnt[j] = c
			if j < dTSize {
				d.prnt[j+1] = c
			}
			d.son[c] = j

			c = l
		}
		c = d.prnt[c]
	}
}

func (d *deepDecoder) decodeChar() int {
	c := d.son[dRNode]
	for c < dTSize {
		c += int(d.br.get(1))
		c = d.son[c]
	}
	c -= dTSize
	d.update(c)
	return c
}

func (d *deepDecoder) decodePosition(dCode, dLen *[256]byte) int {
	const bits, byteMask = 8, 0xff
	i := int(d.br.get(bits))
	u := uint(dLen[i])
	return (int(dCode[i]) << bits) | (((i << u) | int(d.br.get(u))) & byteMask)
}

// unpackDeep decodes DMS mode 4 (DEEP) adaptive Huffman + LZSS compression.
func unpackDeep(src []byte, outLen int) ([]byte, bool) {
	if outLen <= 0 || outLen > maxBanner {
		return nil, false
	}
	dCode, dLen := mediumTables()
	var text [dWinSize]byte
	loc := dInitLoc
	d := newDeepDecoder(src)
	out := make([]byte, 0, outLen)

	for len(out) < outLen {
		c := d.decodeChar()
		if c >= 0 && c < dByteSize {
			b := byte(c)
			out = append(out, b)
			text[loc&dBitMask] = b
			loc++
			continue
		}
		length := c - dByteSize + dMinMatch
		dist := d.decodePosition(&dCode, &dLen)
		pos := loc - dist - 1
		for range length {
			if len(out) >= outLen {
				break
			}
			ch := text[pos&dBitMask]
			pos++
			out = append(out, ch)
			text[loc&dBitMask] = ch
			loc++
		}
	}

	return out, true
}
