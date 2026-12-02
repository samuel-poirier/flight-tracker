package flight

import (
	"slices"
	"strings"
)

// FromEvents returns every flight in events, including ones that have already landed.
//
// All-day events, cancelled events, titles that are not a flight, and events
// whose end is missing or not after the start are ignored. A delay is taken
// from the description. Order is departure, then flight number, origin,
// destination, and calendar id.
func FromEvents(events []Event) []Flight {
	flights := make([]Flight, 0, len(events))
	for _, ev := range events {
		if ev.AllDay || ev.Cancelled {
			continue
		}
		if ev.Start.IsZero() || ev.End.IsZero() || !ev.End.After(ev.Start) {
			continue
		}
		title, ok := ParseTitle(ev.Summary)
		if !ok {
			continue
		}
		delay, _ := ParseDelay(ev.Description)
		flights = append(flights, Flight{
			Origin:          title.Origin,
			OriginCity:      City(title.Origin),
			Destination:     title.Destination,
			DestinationCity: City(title.Destination),
			Designator:      title.Designator(),
			Departure:       ev.Start,
			Arrival:         ev.End,
			UID:             ev.UID,
			Delay:           delay,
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
	return flights
}
