package flight_test

import (
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

func TestFromEventsKeepsLandedFlightsAndDelays(t *testing.T) {
	now := time.Date(2026, time.December, 2, 15, 0, 0, 0, flight.Toronto())
	events := []flight.Event{
		{Summary: "Layover Cancún", Start: now, End: now.Add(24 * time.Hour), AllDay: true, UID: "layover"},
		{Summary: "Dentist", Start: now, End: now.Add(time.Hour), UID: "other"},
		{Summary: "YUL-CUN 9", Start: now, End: now.Add(time.Hour), Cancelled: true, UID: "cancelled"},
		{Summary: "YUL-MIA 100", Start: now.Add(-30 * time.Hour), End: now.Add(-26 * time.Hour), UID: "landed"},
		{Summary: "MIA-YUL 101", Start: now.Add(-20 * time.Hour), End: now.Add(-16 * time.Hour), UID: "landed-back"},
		{
			Summary:     "LAX-YUL 780",
			Description: "Delayed 45m",
			Start:       now.Add(48 * time.Hour),
			End:         now.Add(54 * time.Hour),
			UID:         "delayed",
		},
		{Summary: "YUL-FLL 200", Start: now.Add(10 * time.Hour), End: now.Add(14 * time.Hour), UID: "soon"},
	}
	got := flight.FromEvents(events)
	if len(got) != 4 {
		t.Fatalf("len=%d, want 4 (all-day, cancelled, and non-flights dropped)", len(got))
	}
	if got[0].Designator != "100" || got[1].Designator != "101" {
		t.Fatalf("order=%s %s", got[0].Designator, got[1].Designator)
	}
	if got[2].Designator != "200" || got[2].Delay != 0 {
		t.Fatalf("soon=%+v", got[2])
	}
	if got[3].Designator != "780" || got[3].Delay != 45*time.Minute || got[3].Origin != "LAX" {
		t.Fatalf("delayed=%+v", got[3])
	}

	// The next-two board still drops flights that have landed, and it keeps the delay.
	next := flight.Select(now, events)
	if len(next) != 2 || next[0].Designator != "200" || next[1].Designator != "780" || next[1].Delay != 45*time.Minute {
		t.Fatalf("select=%+v", next)
	}
}
