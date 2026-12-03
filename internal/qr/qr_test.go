package qr_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samuel-poirier/flight-tracker/internal/qr"
)

func TestGoldenMatrices(t *testing.T) {
	// The matrices were written by segno 1.6.6, byte mode, error correction M.
	// The Go encoder has to reproduce them, not the other way around.
	matches, err := filepath.Glob("testdata/*.txt")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) < 2 {
		t.Fatal("expected golden matrices for the example URL and a second URL")
	}
	sawExample := false
	for _, path := range matches {
		body, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		line, rest, ok := strings.Cut(text, "\n")
		if !ok {
			t.Fatalf("%s: missing matrix", path)
		}
		wantRows := strings.Split(strings.TrimRight(rest, "\n"), "\n")
		got, err := qr.Encode(line)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		if got.Size != len(wantRows) {
			t.Fatalf("%s: size %d, want %d", path, got.Size, len(wantRows))
		}
		for y, row := range wantRows {
			if len(row) != got.Size {
				t.Fatalf("%s: row %d length %d", path, y, len(row))
			}
			for x := 0; x < got.Size; x++ {
				dark := row[x] == '1'
				if got.Module(x, y) != dark {
					t.Fatalf("%s: module %d,%d got %v", path, x, y, got.Module(x, y))
				}
			}
		}
		if strings.Contains(line, "f=1885") {
			sawExample = true
			if got.Size != 37 {
				t.Fatalf("example size %d, want 37 (version 5)", got.Size)
			}
			checkFinders(t, got)
		}
		svg := qr.SVG(got)
		if strings.Contains(svg, "<script") || strings.Contains(svg, "style=") {
			t.Fatalf("%s: svg has a script or a style attribute", path)
		}
		if !strings.Contains(svg, `<svg class="qr"`) || !strings.Contains(svg, `fill="#ffffff"`) {
			t.Fatalf("%s: svg=%s", path, svg[:80])
		}
	}
	if !sawExample {
		t.Fatal("golden set has no example URL")
	}
}

func TestTooLong(t *testing.T) {
	if _, err := qr.Encode(strings.Repeat("x", 107)); err == nil {
		t.Fatal("107 bytes fit, want an error past 106")
	}
	if _, err := qr.Encode(strings.Repeat("x", 106)); err != nil {
		t.Fatal(err)
	}
}

func checkFinders(t *testing.T, m qr.Matrix) {
	t.Helper()
	finder := []string{
		"1111111",
		"1000001",
		"1011101",
		"1011101",
		"1011101",
		"1000001",
		"1111111",
	}
	corners := [][2]int{{0, 0}, {m.Size - 7, 0}, {0, m.Size - 7}}
	for _, c := range corners {
		for dy, row := range finder {
			for dx := 0; dx < 7; dx++ {
				want := row[dx] == '1'
				if m.Module(c[0]+dx, c[1]+dy) != want {
					t.Fatalf("finder at %d,%d module %d,%d", c[0], c[1], dx, dy)
				}
			}
		}
	}
}
