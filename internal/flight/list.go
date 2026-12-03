package flight

import (
	"log/slog"
	"slices"
	"strings"
	"time"
)

// FromEvents returns every flight in events, including ones that have already landed.
//
// All-day events, cancelled events, titles that are not a flight, and events
// whose end is missing or not after the start are ignored. A Gmail title with
// no airport code at the end of its location is not a flight. A delay is taken
// from the description. Two copies of one flight become one row before the sort.
// Order is departure, then flight number, origin, destination, and calendar id.
func FromEvents(events []Event) []Flight {
	flights := make([]Flight, 0, len(events))
	for _, ev := range events {
		item, ok := flightFrom(ev)
		if !ok {
			continue
		}
		flights = append(flights, item)
	}
	flights = mergeDuplicates(flights)
	slices.SortStableFunc(flights, func(a, b Flight) int {
		if c := a.Departure.Compare(b.Departure); c != 0 {
			return c
		}
		if c := strings.Compare(a.Designator, b.Designator); c != 0 {
			return c
		}
		if c := strings.Compare(a.Origin, b.Origin); c != 0 {
			return c
		}
		if c := strings.Compare(a.Destination, b.Destination); c != 0 {
			return c
		}
		return strings.Compare(a.UID, b.UID)
	})
	return flights
}

func flightFrom(ev Event) (Flight, bool) {
	if ev.AllDay || ev.Cancelled {
		return Flight{}, false
	}
	if ev.Start.IsZero() || ev.End.IsZero() || !ev.End.After(ev.Start) {
		return Flight{}, false
	}
	title, ok := ParseTitle(ev.Summary)
	if !ok {
		return Flight{}, false
	}
	origin := title.Origin
	dest := title.Destination
	destCity := City(dest)
	if title.Format == FormatGmail {
		origin = trailingIATA(ev.Location)
		if origin == "" {
			return Flight{}, false
		}
		code, label, unique := cityByName(title.Place)
		if unique {
			dest = code
			destCity = label
		} else {
			dest = ""
			destCity = label
		}
	}
	delay, _ := ParseDelay(ev.Description)
	return Flight{
		Origin:          origin,
		OriginCity:      City(origin),
		Destination:     dest,
		DestinationCity: destCity,
		Designator:      designator(title.Airline, title.Number),
		Airline:         title.Airline,
		Number:          title.Number,
		Departure:       ev.Start,
		Arrival:         ev.End,
		UID:             ev.UID,
		Delay:           delay,
		Format:          title.Format,
		StartKind:       ev.StartKind,
		TZID:            ev.TZID,
		Location:        ev.Location,
	}, true
}

func designator(airline, number string) string {
	if airline == "" {
		return number
	}
	return airline + " " + number
}

// mergeDuplicates keeps one row when the carrier, number, origin, and
// origin-local date match. Jazz counts as Air Canada for that key only.
// A start-time disagreement does not remove the status link.
func mergeDuplicates(flights []Flight) []Flight {
	groups := make(map[string][]Flight)
	order := make([]string, 0, len(flights))
	for _, item := range flights {
		key := duplicateKey(item)
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], item)
	}
	out := make([]Flight, 0, len(order))
	for _, key := range order {
		out = append(out, mergeGroup(groups[key]))
	}
	return out
}

func duplicateKey(f Flight) string {
	date, ok := originLocalDate(f)
	if !ok {
		return "\x00" + f.UID + "\x00" + f.Departure.UTC().Format(time.RFC3339Nano)
	}
	return canonicalCarrier(f.Airline) + "\x00" + canonicalNumber(f.Number) + "\x00" + strings.ToUpper(f.Origin) + "\x00" + date
}

func canonicalCarrier(airline string) string {
	airline = strings.ToUpper(strings.TrimSpace(airline))
	if airline == "QK" {
		return "AC"
	}
	return airline
}

func canonicalNumber(number string) string {
	number = strings.ToUpper(strings.TrimSpace(number))
	i := 0
	for i < len(number) && number[i] == '0' {
		i++
	}
	if i == len(number) {
		return "0"
	}
	return number[i:]
}

func originLocalDate(f Flight) (string, bool) {
	loc, ok := Zone(f.Origin)
	if !ok || f.Departure.IsZero() {
		return "", false
	}
	return f.Departure.In(loc).Format("20060102"), true
}

// prefer reports whether a should be the card instead of b.
// Rank is: start zone equals the origin airport, then any named zone,
// then a manual title, then the earlier calendar id.
func prefer(a, b Flight) bool {
	if a.matchesOriginZone() != b.matchesOriginZone() {
		return a.matchesOriginZone()
	}
	if a.namedZone() != b.namedZone() {
		return a.namedZone()
	}
	if (a.Format == FormatManual) != (b.Format == FormatManual) {
		return a.Format == FormatManual
	}
	return a.UID < b.UID
}

func (f Flight) namedZone() bool {
	return f.StartKind == StartTZID && f.TZID != ""
}

func (f Flight) matchesOriginZone() bool {
	if !f.namedZone() {
		return false
	}
	loc, ok := Zone(f.Origin)
	return ok && loc.String() == f.TZID
}

func mergeGroup(group []Flight) Flight {
	best := 0
	for i := 1; i < len(group); i++ {
		if prefer(group[i], group[best]) {
			best = i
		}
	}
	winner := group[best]
	for i, other := range group {
		if i == best {
			continue
		}
		winner = fillMissing(winner, other)
	}
	warnIfSpread(group)
	return winner
}

func fillMissing(dst, src Flight) Flight {
	if dst.Destination == "" && src.Destination != "" {
		dst.Destination = src.Destination
	}
	if dst.DestinationCity == "" && src.DestinationCity != "" {
		dst.DestinationCity = src.DestinationCity
	}
	if dst.Location == "" && src.Location != "" {
		dst.Location = src.Location
	}
	if dst.Airline == "" && src.Airline != "" {
		dst.Airline = src.Airline
		dst.Designator = designator(dst.Airline, dst.Number)
	}
	return dst
}

func warnIfSpread(group []Flight) {
	if len(group) < 2 {
		return
	}
	early, late := group[0], group[0]
	for _, item := range group[1:] {
		if item.Departure.Before(early.Departure) {
			early = item
		}
		if item.Departure.After(late.Departure) {
			late = item
		}
	}
	if late.Departure.Sub(early.Departure) <= 60*time.Second {
		return
	}
	slog.Warn("merged flight start times differ",
		"uid", early.UID,
		"start", early.Departure.Format(time.RFC3339),
		"other_uid", late.UID,
		"other_start", late.Departure.Format(time.RFC3339),
	)
}
