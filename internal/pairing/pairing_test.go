package pairing_test

import (
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
	"github.com/samuel-poirier/flight-tracker/internal/pairing"
)

func TestGroup(t *testing.T) {
	tests := []struct {
		name    string
		home    string
		flights []flight.Flight
		want    []spec
	}{
		{
			name: "single turn",
			home: "YUL",
			flights: []flight.Flight{
				leg("YUL", "MIA", "100", at(12, 1, 7, 15), at(12, 1, 11, 5), ""),
				leg("MIA", "YUL", "101", at(12, 1, 16, 40), at(12, 1, 20, 25), ""),
			},
			want: []spec{{
				route: "YUL-MIA-YUL", started: true, returned: true,
				gaps: []string{"Layover 5h 35m"},
			}},
		},
		{
			name: "multi-leg with a same-day layover and two nights",
			home: "YUL",
			flights: []flight.Flight{
				leg("YUL", "YYZ", "412", at(12, 10, 8, 10), at(12, 10, 9, 25), ""),
				leg("YYZ", "LAX", "791", at(12, 10, 11, 50), at(12, 10, 17, 15), ""),
				leg("LAX", "YUL", "780", at(12, 12, 19, 40), at(12, 13, 0, 55), "45m"),
			},
			want: []spec{{
				route: "YUL-YYZ-LAX-YUL", started: true, returned: true,
				gaps: []string{"Layover 2h 25m", "2 nights"},
			}},
		},
		{
			name: "overnight",
			home: "YUL",
			flights: []flight.Flight{
				leg("YUL", "FLL", "200", at(12, 16, 9, 40), at(12, 16, 13, 15), ""),
				leg("FLL", "YUL", "201", at(12, 17, 10, 5), at(12, 17, 13, 40), ""),
			},
			want: []spec{{
				route: "YUL-FLL-YUL", started: true, returned: true,
				gaps: []string{"1 night"},
			}},
		},
		{
			name: "open pairing",
			home: "YUL",
			flights: []flight.Flight{
				leg("YUL", "MCO", "330", at(12, 28, 9, 10), at(12, 28, 12, 40), ""),
			},
			want: []spec{{
				route: "YUL-MCO", started: true, returned: false,
			}},
		},
		{
			name: "leading leg not from home",
			home: "YUL",
			flights: []flight.Flight{
				leg("MIA", "YUL", "50", at(12, 1, 10, 0), at(12, 1, 14, 0), ""),
				leg("YUL", "CUN", "1884", at(12, 2, 8, 0), at(12, 2, 12, 0), ""),
				leg("CUN", "YUL", "1885", at(12, 2, 18, 0), at(12, 2, 22, 0), ""),
			},
			want: []spec{
				{route: "MIA-YUL", started: false, returned: true},
				{route: "YUL-CUN-YUL", started: true, returned: true, gaps: []string{"Layover 6h"}},
			},
		},
		{
			name: "back-to-back pairings",
			home: "yul",
			flights: []flight.Flight{
				leg("YUL", "MIA", "1", at(12, 3, 6, 0), at(12, 3, 10, 0), ""),
				leg("MIA", "YUL", "2", at(12, 3, 12, 0), at(12, 3, 16, 0), ""),
				leg("YUL", "FLL", "3", at(12, 3, 17, 0), at(12, 3, 21, 0), ""),
				leg("FLL", "YUL", "4", at(12, 3, 22, 0), at(12, 4, 1, 30), ""),
			},
			want: []spec{
				{route: "YUL-MIA-YUL", started: true, returned: true, gaps: []string{"Layover 2h"}},
				{route: "YUL-FLL-YUL", started: true, returned: true, gaps: []string{"Layover 1h"}},
			},
		},
		{
			name: "midnight gap is a night even when it is under an hour",
			home: "YUL",
			flights: []flight.Flight{
				leg("YUL", "YYZ", "10", at(12, 4, 21, 0), at(12, 4, 23, 50), ""),
				leg("YYZ", "YUL", "11", at(12, 5, 0, 20), at(12, 5, 2, 0), ""),
			},
			want: []spec{{
				route: "YUL-YYZ-YUL", started: true, returned: true,
				gaps: []string{"1 night"},
			}},
		},
		{
			name: "a leg that crosses midnight still lays over the same Toronto date",
			home: "YUL",
			flights: []flight.Flight{
				leg("YUL", "YYZ", "12", at(12, 1, 22, 0), at(12, 2, 0, 30), ""),
				leg("YYZ", "YUL", "13", at(12, 2, 2, 0), at(12, 2, 3, 30), ""),
			},
			want: []spec{{
				route: "YUL-YYZ-YUL", started: true, returned: true,
				gaps: []string{"Layover 1h 30m"},
			}},
		},
		{
			name: "toronto date comes from the instant, not the zone it was stored in",
			home: "YUL",
			flights: []flight.Flight{
				// 03:30Z is 22:30 the previous evening in Toronto (EST, UTC-5).
				leg("YUL", "YYZ", "14",
					time.Date(2026, 12, 2, 3, 30, 0, 0, time.UTC),
					time.Date(2026, 12, 2, 4, 40, 0, 0, time.UTC), ""),
				leg("YYZ", "YUL", "15", at(12, 2, 0, 15), at(12, 2, 1, 45), ""),
			},
			want: []spec{{
				route: "YUL-YYZ-YUL", started: true, returned: true,
				gaps: []string{"1 night"},
			}},
		},
		{
			name: "spring-forward night is a civil date, not a 24 hour gap",
			home: "YUL",
			flights: []flight.Flight{
				legAbs("YUL", "YYZ", "16", 2026, time.March, 7, 22, 0, 2026, time.March, 7, 23, 0),
				legAbs("YYZ", "YUL", "17", 2026, time.March, 8, 8, 0, 2026, time.March, 8, 9, 30),
			},
			want: []spec{{
				route: "YUL-YYZ-YUL", started: true, returned: true,
				gaps: []string{"1 night"},
			}},
		},
		{
			name: "a leg that skips airports closes the open pairing",
			home: "YUL",
			flights: []flight.Flight{
				leg("YUL", "MIA", "20", at(12, 6, 8, 0), at(12, 6, 12, 0), ""),
				leg("FLL", "YUL", "21", at(12, 6, 14, 0), at(12, 6, 18, 0), ""),
			},
			want: []spec{
				{route: "YUL-MIA", started: true, returned: false},
				{route: "FLL-YUL", started: false, returned: true},
			},
		},
		{
			name:    "input order does not matter",
			home:    "YUL",
			flights: reverse(singleTurn()),
			want: []spec{{
				route: "YUL-MIA-YUL", started: true, returned: true,
				gaps: []string{"Layover 5h 35m"},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := pairing.Group(tt.home, tt.flights)
			if len(got) != len(tt.want) {
				t.Fatalf("pairings=%d, want %d (%s)", len(got), len(tt.want), routes(got))
			}
			for i, want := range tt.want {
				p := got[i]
				if pairing.RouteDash(p) != dash(want.route) {
					t.Fatalf("route=%s, want %s", pairing.RouteDash(p), dash(want.route))
				}
				if p.StartedAtHome != want.started || p.ReturnedHome != want.returned || p.Open != !want.returned {
					t.Fatalf("flags started=%v returned=%v open=%v, want started=%v returned=%v", p.StartedAtHome, p.ReturnedHome, p.Open, want.started, want.returned)
				}
				if len(p.Gaps) != len(want.gaps) {
					t.Fatalf("gaps=%d, want %d", len(p.Gaps), len(want.gaps))
				}
				for g, label := range want.gaps {
					if p.Gaps[g].Track() != label {
						t.Fatalf("gap %d=%q, want %q", g, p.Gaps[g].Track(), label)
					}
				}
			}
		})
	}
}

func TestGroupEmpty(t *testing.T) {
	if got := pairing.Group("YUL", nil); len(got) != 0 {
		t.Fatalf("got %d pairings", len(got))
	}
}

func TestLabelsMatchTheBoard(t *testing.T) {
	mia := pairing.Group("YUL", singleTurn())[0]
	if got := pairing.When(mia); got != "Tue 1 Dec · 1-day turn · 2 legs" {
		t.Fatalf("when=%s", got)
	}
	lax := pairing.Group("YUL", []flight.Flight{
		leg("YUL", "YYZ", "412", at(12, 10, 8, 10), at(12, 10, 9, 25), ""),
		leg("YYZ", "LAX", "791", at(12, 10, 11, 50), at(12, 10, 17, 15), ""),
		leg("LAX", "YUL", "780", at(12, 12, 19, 40), at(12, 13, 0, 55), "45m"),
	})[0]
	if got := pairing.When(lax); got != "Thu 10 Dec – Sun 13 Dec · 3 legs" {
		t.Fatalf("when=%s", got)
	}
	if got := pairing.Detail(lax); got != "Thu 10 Dec – Sun 13 Dec · 3 legs · layover in Toronto, 2 nights in Los Angeles" {
		t.Fatalf("detail=%s", got)
	}
	if got := pairing.RouteArrow(lax); got != "YUL → YYZ → LAX → YUL" {
		t.Fatalf("arrow=%s", got)
	}
	fll := pairing.Group("YUL", []flight.Flight{
		leg("YUL", "FLL", "200", at(12, 16, 9, 40), at(12, 16, 13, 15), ""),
		leg("FLL", "YUL", "201", at(12, 17, 10, 5), at(12, 17, 13, 40), ""),
	})[0]
	if got := pairing.When(fll); got != "Wed 16 Dec – Thu 17 Dec · overnight layover · 2 legs" {
		t.Fatalf("when=%s", got)
	}
	open := pairing.Group("YUL", []flight.Flight{
		leg("YUL", "MCO", "330", at(12, 28, 9, 10), at(12, 28, 12, 40), ""),
	})[0]
	if got := pairing.When(open); got != "Mon 28 Dec · open · 1 leg" {
		t.Fatalf("when=%s", got)
	}
}

func TestState(t *testing.T) {
	now := at(12, 2, 15, 0)
	groups := pairing.Group("YUL", []flight.Flight{
		leg("YUL", "MIA", "100", at(12, 1, 7, 15), at(12, 1, 11, 5), ""),
		leg("MIA", "YUL", "101", at(12, 1, 16, 40), at(12, 1, 20, 25), ""),
		leg("YUL", "CUN", "1884", at(12, 5, 7, 15), at(12, 5, 11, 30), ""),
		leg("CUN", "YUL", "1885", at(12, 5, 14, 20), at(12, 5, 18, 55), ""),
		leg("YUL", "YYZ", "412", at(12, 10, 8, 10), at(12, 10, 9, 25), ""),
		leg("YYZ", "LAX", "791", at(12, 10, 11, 50), at(12, 10, 17, 15), ""),
		leg("LAX", "YUL", "780", at(12, 12, 19, 40), at(12, 13, 0, 55), "45m"),
		leg("YUL", "MCO", "330", at(12, 28, 9, 10), at(12, 28, 12, 40), ""),
	})
	want := []pairing.State{pairing.StateLanded, pairing.StateOnTime, pairing.StateDelayed, pairing.StateOpen}
	if len(groups) != len(want) {
		t.Fatalf("pairings=%d", len(groups))
	}
	for i, state := range want {
		if got := groups[i].State(now); got != state {
			t.Fatalf("pairing %d state=%s, want %s", i, got, state)
		}
	}
	// A delayed pairing that has already returned shows as landed.
	landed := groups[2]
	if got := landed.State(at(12, 20, 12, 0)); got != pairing.StateLanded {
		t.Fatalf("after return state=%s", got)
	}
}

func TestDecemberBars(t *testing.T) {
	groups := pairing.Group("YUL", []flight.Flight{
		leg("YUL", "MIA", "100", at(12, 1, 7, 15), at(12, 1, 11, 5), ""),
		leg("MIA", "YUL", "101", at(12, 1, 16, 40), at(12, 1, 20, 25), ""),
		leg("YUL", "CUN", "1884", at(12, 5, 7, 15), at(12, 5, 11, 30), ""),
		leg("CUN", "YUL", "1885", at(12, 5, 14, 20), at(12, 5, 18, 55), ""),
		leg("YUL", "YYZ", "412", at(12, 10, 8, 10), at(12, 10, 9, 25), ""),
		leg("YYZ", "LAX", "791", at(12, 10, 11, 50), at(12, 10, 17, 15), ""),
		leg("LAX", "YUL", "780", at(12, 12, 19, 40), at(12, 13, 0, 55), ""),
		leg("YUL", "FLL", "200", at(12, 16, 9, 40), at(12, 16, 13, 15), ""),
		leg("FLL", "YUL", "201", at(12, 17, 10, 5), at(12, 17, 13, 40), ""),
		// Sunday 6 Dec through Monday 7 Dec wraps onto the next week row.
		leg("YUL", "BOS", "8", at(12, 6, 18, 0), at(12, 6, 20, 0), ""),
		leg("BOS", "YUL", "9", at(12, 7, 9, 0), at(12, 7, 11, 0), ""),
	})
	weeks := pairing.Weeks(2026, time.December)
	if len(weeks) != 5 {
		t.Fatalf("weeks=%d", len(weeks))
	}
	if d := weeks[0][0]; d.Day() != 30 || d.Month() != time.November {
		t.Fatalf("grid starts %s", d)
	}
	if weeks[0][1].Day() != 1 || weeks[0][1].Weekday() != time.Tuesday {
		t.Fatalf("dec 1=%s %s", weeks[0][1], weeks[0][1].Weekday())
	}
	segs := pairing.Segments(2026, time.December, groups)
	want := map[string][]string{
		"YUL–MIA–YUL":     {"0:2-3"},
		"YUL–CUN–YUL":     {"0:6-7"},
		"YUL–YYZ–LAX–YUL": {"1:4-8"},
		"YUL–FLL–YUL":     {"2:3-5"},
		"YUL–BOS–YUL":     {"0:7-8", "1:1-2"},
	}
	got := map[string][]string{}
	for _, seg := range segs {
		label := pairing.RouteDash(groups[seg.Pairing])
		got[label] = append(got[label], seg.Key())
	}
	for label, keys := range want {
		have := got[label]
		if len(have) != len(keys) {
			t.Fatalf("%s segs=%v, want %v", label, have, keys)
		}
		for i := range keys {
			if have[i] != keys[i] {
				t.Fatalf("%s seg %d=%s, want %s", label, i, have[i], keys[i])
			}
		}
	}
	if !segs[0].First {
		t.Fatal("first segment flag")
	}
	// The wrapping pairing's second segment is a continuation.
	var cont bool
	for _, seg := range segs {
		if pairing.RouteDash(groups[seg.Pairing]) == "YUL–BOS–YUL" && !seg.First {
			cont = true
		}
	}
	if !cont {
		t.Fatal("expected a continuation segment")
	}
}

type spec struct {
	route    string
	started  bool
	returned bool
	gaps     []string
}

func at(month, day, hour, min int) time.Time {
	return time.Date(2026, time.Month(month), day, hour, min, 0, 0, flight.Toronto())
}

func leg(origin, dest, number string, dep, arr time.Time, delay string) flight.Flight {
	f := flight.Flight{
		Origin:          origin,
		OriginCity:      flight.City(origin),
		Destination:     dest,
		DestinationCity: flight.City(dest),
		Designator:      number,
		Departure:       dep,
		Arrival:         arr,
		UID:             origin + "-" + dest + "-" + number,
	}
	if delay == "45m" {
		f.Delay = 45 * time.Minute
	}
	return f
}

func legAbs(origin, dest, number string, y1 int, m1 time.Month, d1, h1, min1, y2 int, m2 time.Month, d2, h2, min2 int) flight.Flight {
	return leg(origin, dest, number,
		time.Date(y1, m1, d1, h1, min1, 0, 0, flight.Toronto()),
		time.Date(y2, m2, d2, h2, min2, 0, 0, flight.Toronto()), "")
}

func singleTurn() []flight.Flight {
	return []flight.Flight{
		leg("YUL", "MIA", "100", at(12, 1, 7, 15), at(12, 1, 11, 5), ""),
		leg("MIA", "YUL", "101", at(12, 1, 16, 40), at(12, 1, 20, 25), ""),
	}
}

func reverse(in []flight.Flight) []flight.Flight {
	out := append([]flight.Flight(nil), in...)
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

func routes(ps []pairing.Pairing) string {
	s := ""
	for _, p := range ps {
		if s != "" {
			s += ", "
		}
		s += pairing.RouteDash(p)
	}
	return s
}

func dash(route string) string {
	out := ""
	for i := 0; i < len(route); i++ {
		if route[i] == '-' {
			out += "–"
			continue
		}
		out += route[i : i+1]
	}
	return out
}
