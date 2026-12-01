package flight

import (
	"slices"
	"strings"
	"time"
)

// Select returns at most two flights that have not landed yet.
//
// A flight that has already departed and has not arrived stays on the board.
// Cards are ordered by departure, so that in-air flight is first. Two flights
// that leave at the same instant are ordered by designator, then origin,
// destination, and calendar UID. All-day entries, cancelled entries, and
// titles that are not a flight are ignored. An arrival exactly equal to now
// has landed and is not shown.
func Select(now time.Time, events []Event) []Flight {
	flights := make([]Flight, 0, len(events))
	for _, ev := range events {
		if ev.AllDay || ev.Cancelled {
			continue
		}
		if ev.Start.IsZero() || ev.End.IsZero() || !ev.End.After(ev.Start) || !ev.End.After(now) {
			continue
		}
		title, ok := ParseTitle(ev.Summary)
		if !ok {
			continue
		}
		flights = append(flights, Flight{
			Origin:          title.Origin,
			OriginCity:      City(title.Origin),
			Destination:     title.Destination,
			DestinationCity: City(title.Destination),
			Designator:      title.Designator(),
			Departure:       ev.Start,
			Arrival:         ev.End,
			InAir:           !ev.Start.After(now),
			UID:             ev.UID,
		})
	}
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
	if len(flights) > 2 {
		return flights[:2]
	}
	return flights
}
