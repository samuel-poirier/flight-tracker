package flight_test

import (
	"testing"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

func TestParseTitle(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		ok      bool
		origin  string
		dest    string
		airline string
		number  string
	}{
		{name: "basic", in: "YUL-CUN 1884", ok: true, origin: "YUL", dest: "CUN", number: "1884"},
		{name: "lowercase", in: "yul-cun 1884", ok: true, origin: "YUL", dest: "CUN", number: "1884"},
		{name: "extra whitespace", in: "  YUL  -  CUN   1884  ", ok: true, origin: "YUL", dest: "CUN", number: "1884"},
		{name: "en dash", in: "YUL–CUN 1884", ok: true, origin: "YUL", dest: "CUN", number: "1884"},
		{name: "em dash", in: "YUL—CUN 1884", ok: true, origin: "YUL", dest: "CUN", number: "1884"},
		{name: "slash", in: "YUL/CUN 1884", ok: true, origin: "YUL", dest: "CUN", number: "1884"},
		{name: "airline glued", in: "CUN-YUL TS1885", ok: true, origin: "CUN", dest: "YUL", airline: "TS", number: "1885"},
		{name: "airline spaced", in: "cun-yul ts 1885", ok: true, origin: "CUN", dest: "YUL", airline: "TS", number: "1885"},
		{name: "icao prefix", in: "YUL-CUN TSC 1884", ok: true, origin: "YUL", dest: "CUN", airline: "TSC", number: "1884"},
		{name: "airline and suffix", in: "YUL-YYZ AC123A", ok: true, origin: "YUL", dest: "YYZ", airline: "AC", number: "123A"},
		{name: "suffix letter", in: "YUL-FLL 1884A", ok: true, origin: "YUL", dest: "FLL", number: "1884A"},
		{name: "layover", in: "Layover Cancún", ok: false},
		{name: "no number", in: "YUL-CUN", ok: false},
		{name: "prose around the route", in: "Flight YUL-CUN 1884", ok: false},
		{name: "empty", in: "", ok: false},
		{name: "only number", in: "1884", ok: false},
		{name: "short airport", in: "YU-CUN 1884", ok: false},
		{name: "digit in airport", in: "YU1-CUN 1884", ok: false},
		{name: "single letter prefix", in: "YUL-CUN T1884", ok: false},
		{name: "trailing note", in: "YUL-CUN 1884 delayed", ok: false},
		{name: "manual", in: "Flight AC 1862 from LIR to YUL", ok: true, origin: "LIR", dest: "YUL", airline: "AC", number: "1862"},
		{name: "manual no carrier", in: "Flight 1885 from LIR to YUL", ok: true, origin: "LIR", dest: "YUL", number: "1885"},
		{name: "manual lowercase", in: "  flight qk 1863 from yul to lir  ", ok: true, origin: "YUL", dest: "LIR", airline: "QK", number: "1863"},
		{name: "prose is not manual", in: "Flight YUL-CUN 1884", ok: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := flight.ParseTitle(tt.in)
			if ok != tt.ok {
				t.Fatalf("ParseTitle(%q) ok=%v, want %v", tt.in, ok, tt.ok)
			}
			if !tt.ok {
				return
			}
			if got.Origin != tt.origin || got.Destination != tt.dest || got.Airline != tt.airline || got.Number != tt.number {
				t.Fatalf("ParseTitle(%q)=%+v, want origin %s dest %s airline %q number %s", tt.in, got, tt.origin, tt.dest, tt.airline, tt.number)
			}
			wantDesignator := tt.number
			if tt.airline != "" {
				wantDesignator = tt.airline + " " + tt.number
			}
			if got.Designator() != wantDesignator {
				t.Fatalf("Designator()=%q, want %q", got.Designator(), wantDesignator)
			}
		})
	}
}

func TestParseGmailTitle(t *testing.T) {
	got, ok := flight.ParseTitle("Flight to Montréal (AC 1862)")
	if !ok {
		t.Fatal("accented Gmail title did not parse")
	}
	if got.Format != flight.FormatGmail || got.Origin != "" || got.Place != "Montréal" || got.Airline != "AC" || got.Number != "1862" {
		t.Fatalf("title=%+v", got)
	}
	plain, ok := flight.ParseTitle("Flight to Liberia (AC 1863)")
	if !ok || plain.Place != "Liberia" || plain.Airline != "AC" || plain.Number != "1863" {
		t.Fatalf("plain=%+v ok=%v", plain, ok)
	}
}
