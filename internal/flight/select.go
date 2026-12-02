package flight

import "time"

// Select returns at most two flights that have not landed yet.
//
// A flight that has already departed and has not arrived stays on the board.
// Cards are ordered by departure, so that in-air flight is first. Two flights
// that leave at the same instant are ordered by designator, then origin,
// destination, and calendar UID. All-day entries, cancelled entries, and
// titles that are not a flight are ignored. An arrival exactly equal to now
// has landed and is not shown. A delay parsed from the description is kept.
func Select(now time.Time, events []Event) []Flight {
	all := FromEvents(events)
	flights := make([]Flight, 0, 2)
	for _, item := range all {
		if !item.Arrival.After(now) {
			continue
		}
		item.InAir = !item.Departure.After(now)
		flights = append(flights, item)
		if len(flights) == 2 {
			break
		}
	}
	return flights
}
