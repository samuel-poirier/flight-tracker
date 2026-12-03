// Package qr draws a QR symbol as modules and as an SVG path.
// The encoder is byte mode, error correction M, versions 1 to 6.
// It stays inside the standard library so the board gains no module requirement.
package qr

import (
	"bytes"
	"errors"
)

// ErrTooLong is returned when text does not fit in version 6 at level M.
var ErrTooLong = errors.New("qr: more than 106 bytes")

// Matrix is a square of modules, top-left first, without a quiet zone.
type Matrix struct {
	Size int
	Dark []bool
}

// Module reports whether the module at column x, row y is dark.
func (m Matrix) Module(x, y int) bool {
	if x < 0 || y < 0 || x >= m.Size || y >= m.Size {
		return false
	}
	return m.Dark[y*m.Size+x]
}

// Encode builds a symbol for text.
// Versions above 6 are out of scope; the status URL fits in version 5.
func Encode(text string) (Matrix, error) {
	raw := []byte(text)
	version, ok := pickVersion(len(raw))
	if !ok {
		return Matrix{}, ErrTooLong
	}
	data := dataCodewords(raw, version)
	codewords := interleave(data, version)
	g := buildGrid(version, codewords)
	return g.matrix(), nil
}

// Level M data codewords for versions 1 to 6.
var dataCW = [...]int{0, 16, 28, 44, 64, 86, 108}

type blockSpec struct {
	blocks  int
	dataPer int
	eccPer  int
}

// Level M block layout. Every block in a version has the same length.
var eccSpec = [...]blockSpec{
	{},
	{blocks: 1, dataPer: 16, eccPer: 10},
	{blocks: 1, dataPer: 28, eccPer: 16},
	{blocks: 1, dataPer: 44, eccPer: 26},
	{blocks: 2, dataPer: 32, eccPer: 18},
	{blocks: 2, dataPer: 43, eccPer: 24},
	{blocks: 4, dataPer: 27, eccPer: 16},
}

// Level M format words, masks 0 to 7. ISO/IEC 18004 Table C.1.
var formatM = [...]int{0x5412, 0x5125, 0x5e7c, 0x5b4b, 0x45f9, 0x40ce, 0x4f97, 0x4aa0}

func pickVersion(n int) (int, bool) {
	need := 4 + 8 + 8*n
	for v := 1; v <= 6; v++ {
		if need <= dataCW[v]*8 {
			return v, true
		}
	}
	return 0, false
}

// dataCodewords packs byte mode, then the terminator and pad bytes.
// A stream that is already on a byte boundary gets one 0x00 before the
// 0xEC/0x11 pads. That is what the reference encoder (segno) writes, and
// the golden matrices were produced by it. A decoder stops at the terminator,
// so the URL is unchanged.
func dataCodewords(raw []byte, version int) []byte {
	capBits := dataCW[version] * 8
	bits := make([]byte, 0, capBits+8)
	appendBits := func(val, n int) {
		for i := n - 1; i >= 0; i-- {
			bits = append(bits, byte((val>>uint(i))&1))
		}
	}
	appendBits(0x4, 4)
	appendBits(len(raw), 8)
	for _, b := range raw {
		appendBits(int(b), 8)
	}
	term := capBits - len(bits)
	if term > 4 {
		term = 4
	}
	if term > 0 {
		appendBits(0, term)
	}
	if rem := len(bits) % 8; capBits > len(bits) || rem != 0 {
		appendBits(0, 8-rem)
	}
	pad := 0
	for len(bits)+8 <= capBits {
		if pad%2 == 0 {
			appendBits(0xEC, 8)
		} else {
			appendBits(0x11, 8)
		}
		pad++
	}
	if len(bits) > capBits {
		bits = bits[:capBits]
	}
	out := make([]byte, capBits/8)
	for i, bit := range bits {
		if bit == 1 {
			out[i/8] |= 1 << uint(7-i%8)
		}
	}
	return out
}

func interleave(data []byte, version int) []byte {
	spec := eccSpec[version]
	div := rsDivisor(spec.eccPer)
	blocks := make([][]byte, spec.blocks)
	eccs := make([][]byte, spec.blocks)
	off := 0
	for i := 0; i < spec.blocks; i++ {
		blocks[i] = data[off : off+spec.dataPer]
		off += spec.dataPer
		eccs[i] = rsRemainder(blocks[i], div)
	}
	out := make([]byte, 0, len(data)+spec.blocks*spec.eccPer)
	for i := 0; i < spec.dataPer; i++ {
		for b := 0; b < spec.blocks; b++ {
			out = append(out, blocks[b][i])
		}
	}
	for i := 0; i < spec.eccPer; i++ {
		for b := 0; b < spec.blocks; b++ {
			out = append(out, eccs[b][i])
		}
	}
	return out
}

func rsDivisor(degree int) []byte {
	result := make([]byte, degree)
	result[degree-1] = 1
	root := byte(1)
	for i := 0; i < degree; i++ {
		for j := 0; j < degree; j++ {
			result[j] = gfMul(result[j], root)
			if j+1 < degree {
				result[j] ^= result[j+1]
			}
		}
		root = gfMul(root, 0x02)
	}
	return result
}

func rsRemainder(data, divisor []byte) []byte {
	res := make([]byte, len(divisor))
	for _, b := range data {
		factor := b ^ res[0]
		copy(res, res[1:])
		res[len(res)-1] = 0
		if factor == 0 {
			continue
		}
		for i, coef := range divisor {
			res[i] ^= gfMul(coef, factor)
		}
	}
	return res
}

func gfMul(x, y byte) byte {
	if x == 0 || y == 0 {
		return 0
	}
	z := 0
	for i := 7; i >= 0; i-- {
		z <<= 1
		if z&0x100 != 0 {
			z ^= 0x11d
		}
		if (int(y)>>uint(i))&1 == 1 {
			z ^= int(x)
		}
	}
	return byte(z)
}

type grid struct {
	size int
	mod  [][]byte
	fn   [][]bool
}

func buildGrid(version int, codewords []byte) *grid {
	size := 17 + 4*version
	g := newGrid(size)
	g.reserveFormat()
	g.timing()
	g.finder(3, 3)
	g.finder(size-4, 3)
	g.finder(3, size-4)
	g.alignment(version)
	g.place(codewords)
	best, bestScore := 0, int(^uint(0)>>1)
	var chosen [][]byte
	for mask := 0; mask < 8; mask++ {
		mod := applyMask(g, mask)
		score := penalty(mod)
		// The lowest mask index wins a tie, same as the reference encoder.
		if score < bestScore {
			bestScore = score
			best = mask
			chosen = mod
		}
	}
	g.mod = chosen
	g.drawFormat(best)
	return g
}

func newGrid(size int) *grid {
	g := &grid{
		size: size,
		mod:  make([][]byte, size),
		fn:   make([][]bool, size),
	}
	for y := 0; y < size; y++ {
		g.mod[y] = make([]byte, size)
		g.fn[y] = make([]bool, size)
		for x := 0; x < size; x++ {
			g.mod[y][x] = 2
		}
	}
	return g
}

func (g *grid) set(x, y int, dark bool) {
	if dark {
		g.mod[y][x] = 1
	} else {
		g.mod[y][x] = 0
	}
	g.fn[y][x] = true
}

func (g *grid) reserveFormat() {
	n := g.size
	for i := 0; i < 9; i++ {
		if i == 6 {
			continue
		}
		// Column 8 and row 8 beside the top-left finder. Timing keeps row 6 and column 6.
		g.set(8, i, false)
		g.set(i, 8, false)
	}
	for i := 0; i < 8; i++ {
		// The second copy: eight modules up column 8 from the bottom, and eight along row 8 from the right.
		g.set(8, n-1-i, false)
		g.set(n-1-i, 8, false)
	}
}

func (g *grid) timing() {
	for i := 8; i < g.size-8; i++ {
		dark := i%2 == 0
		g.set(i, 6, dark)
		g.set(6, i, dark)
	}
}

func (g *grid) finder(cx, cy int) {
	for dy := -4; dy <= 4; dy++ {
		for dx := -4; dx <= 4; dx++ {
			x, y := cx+dx, cy+dy
			if x < 0 || y < 0 || x >= g.size || y >= g.size {
				continue
			}
			dist := abs(dx)
			if abs(dy) > dist {
				dist = abs(dy)
			}
			g.set(x, y, dist != 2 && dist != 4)
		}
	}
}

func (g *grid) alignment(version int) {
	pos := alignmentCenters(version, g.size)
	for _, y := range pos {
		for _, x := range pos {
			if g.fn[y][x] {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					dist := abs(dx)
					if abs(dy) > dist {
						dist = abs(dy)
					}
					g.set(x+dx, y+dy, dist != 1)
				}
			}
		}
	}
}

func alignmentCenters(version, size int) []int {
	if version < 2 {
		return nil
	}
	num := version/7 + 2
	step := (version*8 + num*3 + 5) / (num*4 - 4) * 2
	pos := make([]int, 0, num)
	for i := 0; i < num-1; i++ {
		pos = append(pos, size-7-i*step)
	}
	pos = append(pos, 6)
	for i, j := 0, len(pos)-1; i < j; i, j = i+1, j-1 {
		pos[i], pos[j] = pos[j], pos[i]
	}
	return pos
}

func (g *grid) place(codewords []byte) {
	bits := make([]byte, len(codewords)*8)
	for i, b := range codewords {
		for bit := 0; bit < 8; bit++ {
			if b&(1<<uint(7-bit)) != 0 {
				bits[i*8+bit] = 1
			}
		}
	}
	idx := 0
	for right := g.size - 1; right > 0; right -= 2 {
		use := right
		if use <= 6 {
			use--
		}
		for vert := 0; vert < g.size; vert++ {
			for z := 0; z < 2; z++ {
				x := use - z
				up := use&2 == 0
				if x < 6 {
					up = !up
				}
				y := vert
				if up {
					y = g.size - 1 - vert
				}
				if g.mod[y][x] == 2 && idx < len(bits) {
					g.mod[y][x] = bits[idx]
					idx++
				}
			}
		}
	}
}

func applyMask(g *grid, mask int) [][]byte {
	mod := make([][]byte, g.size)
	for y := 0; y < g.size; y++ {
		mod[y] = append([]byte(nil), g.mod[y]...)
		for x := 0; x < g.size; x++ {
			if g.fn[y][x] {
				continue
			}
			if maskOn(mask, y, x) {
				if mod[y][x] == 1 {
					mod[y][x] = 0
				} else {
					mod[y][x] = 1
				}
			} else if mod[y][x] == 2 {
				mod[y][x] = 0
			}
		}
	}
	return mod
}

func maskOn(mask, row, col int) bool {
	switch mask {
	case 0:
		return (row+col)%2 == 0
	case 1:
		return row%2 == 0
	case 2:
		return col%3 == 0
	case 3:
		return (row+col)%3 == 0
	case 4:
		return (row/2+col/3)%2 == 0
	case 5:
		tmp := row * col
		return tmp%2+tmp%3 == 0
	case 6:
		tmp := row * col
		return (tmp%2+tmp%3)%2 == 0
	default:
		return ((row+col)%2+(row*col)%3)%2 == 0
	}
}

// penalty is the ISO score used to choose a mask.
// Format bits are still blank here. The reference encoder scores the symbol
// before it writes them, and including them picks a different mask.
func penalty(mod [][]byte) int {
	n := len(mod)
	n1, n2, n3 := 0, 0, 0
	dark := 0
	var last []byte
	pat := []byte{1, 0, 1, 1, 1, 0, 1}
	colBuf := make([]byte, n)
	for i := 0; i < n; i++ {
		rowPrev, colPrev := -1, -1
		rowRun, colRun := 0, 0
		for j := 0; j < n; j++ {
			rowBit := int(mod[i][j])
			colBit := int(mod[j][i])
			colBuf[j] = mod[j][i]
			dark += rowBit
			if rowBit == rowPrev {
				rowRun++
			} else {
				if rowRun >= 5 {
					n1 += rowRun - 2
				}
				rowRun = 1
			}
			if colBit == colPrev {
				colRun++
			} else {
				if colRun >= 5 {
					n1 += colRun - 2
				}
				colRun = 1
			}
			if last != nil && j > 0 && rowBit == rowPrev && rowBit == int(last[j]) && rowBit == int(last[j-1]) {
				n2 += 3
			}
			rowPrev = rowBit
			colPrev = colBit
		}
		if rowRun >= 5 {
			n1 += rowRun - 2
		}
		if colRun >= 5 {
			n1 += colRun - 2
		}
		n3 += patternScore(mod[i], pat)
		n3 += patternScore(colBuf, pat)
		last = mod[i]
	}
	percent := float64(dark) / float64(n*n)
	n4 := 10 * int(absFloat(percent*100-50)/5)
	return n1 + n2 + n3 + n4
}

func patternScore(seq, pat []byte) int {
	count := 0
	start := 0
	for start <= len(seq)-len(pat) {
		rel := bytes.Index(seq[start:], pat)
		if rel < 0 {
			break
		}
		idx := start + rel
		offset := idx + len(pat)
		if idx == 0 || idx == len(seq)-len(pat) || allLight(seq, idx-4, idx) || allLight(seq, offset, offset+4) {
			count += 40
		} else {
			offset = idx + 4
		}
		start = offset
	}
	return count
}

func allLight(seq []byte, a, b int) bool {
	if a < 0 {
		a = 0
	}
	if b > len(seq) {
		b = len(seq)
	}
	if a >= b {
		return true
	}
	for _, v := range seq[a:b] {
		if v != 0 {
			return false
		}
	}
	return true
}

func (g *grid) drawFormat(mask int) {
	bits := formatM[mask]
	voff, hoff := 0, 0
	for i := 0; i < 8; i++ {
		vbit := byte((bits >> uint(i)) & 1)
		hbit := byte((bits >> uint(14-i)) & 1)
		if i == 6 {
			voff = 1
			hoff = 1
		}
		g.mod[i+voff][8] = vbit
		g.mod[8][i+hoff] = hbit
		g.mod[g.size-1-i][8] = hbit
		g.mod[8][g.size-1-i] = vbit
	}
	g.mod[g.size-8][8] = 1
}

func (g *grid) matrix() Matrix {
	m := Matrix{Size: g.size, Dark: make([]bool, g.size*g.size)}
	for y := 0; y < g.size; y++ {
		for x := 0; x < g.size; x++ {
			m.Dark[y*g.size+x] = g.mod[y][x] == 1
		}
	}
	return m
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
