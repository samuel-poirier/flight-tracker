package qr

import (
	"fmt"
	"strings"
)

// SVG draws m as one inline SVG.
// The tile is white, with a four-module quiet zone, and the dark modules are
// a single path. Presentation attributes only: the page CSP has no img-src,
// and a style attribute would fail the same check.
func SVG(m Matrix) string {
	quiet := 4
	n := m.Size + quiet*2
	var b strings.Builder
	// No xmlns: an inline SVG does not need it, and the http namespace would be a URL outside the status link.
	fmt.Fprintf(&b, `<svg class="qr" viewBox="0 0 %d %d" width="180" height="180" role="img" aria-label="Flight status QR code">`, n, n)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#ffffff"/>`, n, n)
	b.WriteString(`<path fill="#000000" d="`)
	for y := 0; y < m.Size; y++ {
		x := 0
		for x < m.Size {
			if !m.Module(x, y) {
				x++
				continue
			}
			x0 := x
			for x < m.Size && m.Module(x, y) {
				x++
			}
			fmt.Fprintf(&b, "M%d %dh%dv1h-%dz", x0+quiet, y+quiet, x-x0, x-x0)
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String()
}
