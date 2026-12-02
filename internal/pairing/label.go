package pairing

import (
	"strings"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

// RouteDash joins the airports with an en dash: YUL–MIA–YUL.
func RouteDash(p Pairing) string {
	return joinAirports(p, "–")
}

// RouteArrow joins the airports with an arrow: YUL → MIA → YUL.
func RouteArrow(p Pairing) string {
	return joinAirports(p, " → ")
}

func joinAirports(p Pairing, sep string) string {
	if len(p.Legs) == 0 {
		return ""
	}
	parts := make([]string, 0, len(p.Legs)+1)
	parts = append(parts, p.Legs[0].Origin)
	for _, leg := range p.Legs {
		parts = append(parts, leg.Destination)
	}
	return strings.Join(parts, sep)
}

// When is the line under a pairing title, without the city-by-city gap phrase.
func When(p Pairing) string {
	return when(p, false)
}

// Detail is When plus the layovers and nights, for a selected pairing.
func Detail(p Pairing) string {
	return when(p, true)
}

func when(p Pairing, withGaps bool) string {
	if len(p.Legs) == 0 {
		return ""
	}
	start, end := span(p)
	var b strings.Builder
	b.WriteString(start.Format("Mon 2 Jan"))
	if !sameDay(start, end) {
		b.WriteString(" – ")
		b.WriteString(end.Format("Mon 2 Jan"))
	}
	b.WriteString(" · ")
	switch {
	case p.Open:
		b.WriteString("open")
	case sameDay(start, end) && p.ReturnedHome:
		b.WriteString("1-day turn")
	case p.ReturnedHome && nightsOnly(p):
		b.WriteString("overnight layover")
	}
	if b.Len() > 0 && !strings.HasSuffix(b.String(), " · ") {
		b.WriteString(" · ")
	}
	n := len(p.Legs)
	if n == 1 {
		b.WriteString("1 leg")
	} else {
		b.WriteString(itoa(n))
		b.WriteString(" legs")
	}
	if withGaps {
		if phrase := gapPhrase(p); phrase != "" {
			b.WriteString(" · ")
			b.WriteString(phrase)
		}
	}
	return b.String()
}

func nightsOnly(p Pairing) bool {
	if len(p.Gaps) == 0 {
		return false
	}
	for _, g := range p.Gaps {
		if g.Kind != GapNight {
			return false
		}
	}
	return true
}

func gapPhrase(p Pairing) string {
	parts := make([]string, 0, len(p.Gaps))
	for _, g := range p.Gaps {
		if g.Kind == GapNight {
			word := "nights"
			if g.Nights == 1 {
				word = "night"
			}
			parts = append(parts, itoa(g.Nights)+" "+word+" in "+g.City)
			continue
		}
		parts = append(parts, "layover in "+g.City)
	}
	return strings.Join(parts, ", ")
}

// SheetCaption is the small label between leg cards. SheetValue is the bold line under it.
func (g Gap) SheetCaption() string {
	if g.Kind == GapNight {
		if g.Nights == 1 {
			return "1 night"
		}
		return itoa(g.Nights) + " nights"
	}
	return "Layover"
}

// SheetValue is the airport for a night and the duration for a layover.
func (g Gap) SheetValue() string {
	if g.Kind == GapNight {
		return g.Airport
	}
	return flight.DurationLabel(g.Duration)
}

func span(p Pairing) (time.Time, time.Time) {
	start := civil(p.Legs[0].Departure)
	last := p.Legs[len(p.Legs)-1]
	endAt := last.Arrival
	if endAt.IsZero() {
		endAt = last.Departure
	}
	return start, civil(endAt)
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
