// Package pairing groups flights into trips that leave a home airport and return to it.
//
// A pairing starts with a flight that departs home and ends with the flight that
// arrives home. It may contain any number of legs. All-day events, cancelled
// events, and titles that are not flights are the caller's to drop before Group;
// an all-day "Layover …" event never reaches this package.
//
// Flights are ordered by departure, then flight number, origin, destination, and
// calendar id. Legs stay in the same pairing only while each flight departs from
// the airport where the previous one arrived. Arriving home closes the pairing,
// so two trips back to back are separate even when the next one leaves later the
// same day.
//
// A same-day gap is a layover: the time from arrival to the next departure.
// A gap that reaches a later Toronto calendar date is an overnight. The night
// count is the number of civil dates between those instants, not a 24 hour
// threshold, so a 23:50 arrival and a 00:20 departure the next date is one night.
// Dates use America/Toronto, including across daylight-saving changes.
//
// A pairing that has not arrived home is open. A flight that does not depart home,
// and does not continue the pairing already open, starts its own pairing. That
// covers a leading leg before the first departure from home, and a leg that skips
// to another airport. If a later connecting leg of that stray pairing arrives
// home, the stray pairing closes. Group does not fill in a default home; an empty
// home matches no airport.
package pairing

import (
	"strings"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

// GapKind is the wait between two legs.
type GapKind int

const (
	// GapLayover is a connection on the same Toronto date.
	GapLayover GapKind = iota
	// GapNight is a connection that reaches a later Toronto date.
	GapNight
)

// Gap is the wait between two connecting legs.
type Gap struct {
	Kind     GapKind
	Duration time.Duration
	Nights   int
	Airport  string
	City     string
}

// Track is the short label on a timeline, such as "Layover 2h 25m" or "2 nights".
func (g Gap) Track() string {
	if g.Kind == GapNight {
		if g.Nights == 1 {
			return "1 night"
		}
		return itoa(g.Nights) + " nights"
	}
	return "Layover " + flight.DurationLabel(g.Duration)
}

// Pairing is one trip. Open is true when no leg has arrived home.
type Pairing struct {
	Legs          []flight.Flight
	Gaps          []Gap
	StartedAtHome bool
	ReturnedHome  bool
	Open          bool
}

// ID is stable for a link. It is the first leg's calendar id when that leg has one.
func (p Pairing) ID() string {
	if len(p.Legs) == 0 {
		return ""
	}
	if id := p.Legs[0].UID; id != "" {
		return id
	}
	leg := p.Legs[0]
	return leg.Origin + "-" + leg.Destination + "-" + leg.Designator + "-" + leg.Departure.UTC().Format(time.RFC3339)
}

// State is the badge for a pairing at now.
type State string

const (
	StateLanded  State = "Landed"
	StateOnTime  State = "On time"
	StateDelayed State = "Delayed"
	StateOpen    State = "Open"
)

// State reports Landed once a returned pairing's last flight has arrived,
// including a trip that had been delayed. Open wins over a delay: the missing
// return is the fact the badge names, and the delayed leg still carries its own
// delay. Delayed wins over On time while any leg is still in the future.
func (p Pairing) State(now time.Time) State {
	if !p.ReturnedHome || len(p.Legs) == 0 {
		return StateOpen
	}
	last := p.Legs[len(p.Legs)-1]
	if !last.Arrival.After(now) {
		return StateLanded
	}
	for _, leg := range p.Legs {
		if leg.Delay > 0 {
			return StateDelayed
		}
	}
	return StateOnTime
}

// Group builds pairings for home. home is compared case-insensitively.
// The input order does not matter.
func Group(home string, in []flight.Flight) []Pairing {
	home = strings.ToUpper(strings.TrimSpace(home))
	flights := append([]flight.Flight(nil), in...)
	sortFlights(flights)

	var out []Pairing
	var cur *Pairing
	closeCur := func() {
		if cur == nil {
			return
		}
		cur.Open = !cur.ReturnedHome
		out = append(out, *cur)
		cur = nil
	}
	for _, item := range flights {
		if cur != nil && !strings.EqualFold(item.Origin, cur.Legs[len(cur.Legs)-1].Destination) {
			closeCur()
		}
		if cur == nil {
			cur = &Pairing{
				Legs:          []flight.Flight{item},
				StartedAtHome: strings.EqualFold(item.Origin, home),
			}
		} else {
			prev := cur.Legs[len(cur.Legs)-1]
			cur.Gaps = append(cur.Gaps, gapBetween(prev, item))
			cur.Legs = append(cur.Legs, item)
		}
		if strings.EqualFold(item.Destination, home) {
			cur.ReturnedHome = true
			closeCur()
		}
	}
	closeCur()
	return out
}

func gapBetween(prev, next flight.Flight) Gap {
	arr := prev.Arrival
	dep := next.Departure
	nights := civilDays(arr, dep)
	if nights > 0 {
		return Gap{
			Kind:    GapNight,
			Nights:  nights,
			Airport: prev.Destination,
			City:    place(prev.DestinationCity, prev.Destination),
		}
	}
	d := dep.Sub(arr)
	if d < 0 {
		d = 0
	}
	return Gap{
		Kind:     GapLayover,
		Duration: d,
		Airport:  prev.Destination,
		City:     place(prev.DestinationCity, prev.Destination),
	}
}

func place(city, code string) string {
	if city != "" {
		return city
	}
	return code
}

func sortFlights(flights []flight.Flight) {
	for i := 1; i < len(flights); i++ {
		item := flights[i]
		j := i
		for j > 0 && lessFlight(item, flights[j-1]) {
			flights[j] = flights[j-1]
			j--
		}
		flights[j] = item
	}
}

func lessFlight(a, b flight.Flight) bool {
	if c := a.Departure.Compare(b.Departure); c != 0 {
		return c < 0
	}
	if c := strings.Compare(a.Designator, b.Designator); c != 0 {
		return c < 0
	}
	if c := strings.Compare(a.Origin, b.Origin); c != 0 {
		return c < 0
	}
	if c := strings.Compare(a.Destination, b.Destination); c != 0 {
		return c < 0
	}
	return a.UID < b.UID
}
