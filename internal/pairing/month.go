package pairing

import (
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

// Weeks is the Monday-first grid for a month, including the leading and trailing
// dates from the neighbouring months. Each date is midnight in America/Toronto.
func Weeks(year int, month time.Month) [][7]time.Time {
	first := time.Date(year, month, 1, 0, 0, 0, 0, flight.Toronto())
	// Monday is 0. Go's Sunday is 0, so shift it to 6.
	offset := (int(first.Weekday()) + 6) % 7
	day := first.AddDate(0, 0, -offset)
	last := first.AddDate(0, 1, -1)
	var weeks [][7]time.Time
	for !day.After(last) {
		var week [7]time.Time
		for i := 0; i < 7; i++ {
			week[i] = day
			day = day.AddDate(0, 0, 1)
		}
		weeks = append(weeks, week)
	}
	return weeks
}

// Segment is one piece of a pairing bar on a single week row.
// Col is the Monday-based column, 1 through 7. End is exclusive, so a bar that
// covers only Tuesday is Col 2, End 3. First is false when the bar continues
// from the previous week.
type Segment struct {
	Pairing int
	Week    int
	Col     int
	End     int
	First   bool
}

// Key is a stable test form, "week:col-end".
func (s Segment) Key() string {
	return itoa(s.Week) + ":" + itoa(s.Col) + "-" + itoa(s.End)
}

// Segments places each pairing on the weeks it overlaps. A pairing that crosses
// a Sunday continues on the next row. Pairings that miss this grid are omitted.
func Segments(year int, month time.Month, pairings []Pairing) []Segment {
	weeks := Weeks(year, month)
	var out []Segment
	for pi, p := range pairings {
		if len(p.Legs) == 0 {
			continue
		}
		start, end := span(p)
		first := true
		for wi, week := range weeks {
			ws, we := week[0], week[6]
			if end.Before(ws) || start.After(we) {
				continue
			}
			from := start
			if from.Before(ws) {
				from = ws
			}
			to := end
			if to.After(we) {
				to = we
			}
			col := civilDays(ws, from) + 1
			endCol := civilDays(ws, to) + 2
			out = append(out, Segment{
				Pairing: pi,
				Week:    wi,
				Col:     col,
				End:     endCol,
				First:   first,
			})
			first = false
		}
	}
	return out
}

// AccentCount is how many pairing colours the board cycles through.
const AccentCount = 5

// Accent is the colour index for a pairing, stable for a chronological list.
func Accent(index int) int {
	if index < 0 {
		return 0
	}
	return index % AccentCount
}

func civil(t time.Time) time.Time {
	t = t.In(flight.Toronto())
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, flight.Toronto())
}

// DaysBetween is the number of Toronto civil dates from a to b.
// Daylight-saving transitions do not change the count, because it walks dates.
func DaysBetween(a, b time.Time) int {
	return civilDays(a, b)
}

// civilDays is the number of Toronto midnights from a to b.
func civilDays(a, b time.Time) int {
	a = civil(a)
	b = civil(b)
	if a.Equal(b) {
		return 0
	}
	sign := 1
	if b.Before(a) {
		a, b = b, a
		sign = -1
	}
	n := 0
	for a.Before(b) {
		a = a.AddDate(0, 0, 1)
		n++
	}
	return sign * n
}
