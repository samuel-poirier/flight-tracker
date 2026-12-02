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
	return Upcoming(now, FromEvents(events))
}

// Upcoming keeps the first two flights in flights that have not landed by now.
// flights must already be in FromEvents order. InAir is set from now.
func Upcoming(now time.Time, flights []Flight) []Flight {
	out := make([]Flight, 0, 2)
	for _, item := range flights {
		if !item.Arrival.After(now) {
			continue
		}
		item.InAir = !item.Departure.After(now)
		out = append(out, item)
		if len(out) == 2 {
			break
		}
	}
	return out
}
