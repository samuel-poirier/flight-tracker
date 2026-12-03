package flight_test

import (
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

func TestSelectNextTwo(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC) // noon in Toronto

	at := func(hours, mins int) time.Time {
		return time.Date(2026, time.June, 15, hours, mins, 0, 0, flight.Toronto())
	}

	tests := []struct {
		name   string
		events []flight.Event
		want   []string // designators, in order
		inAir  []bool
		cities []string // origin city of each kept flight
	}{
		{
			name: "in-air flight is first because it already departed",
			events: []flight.Event{
				{Summary: "YUL-FLL 200", Start: at(18, 0).Add(72 * time.Hour), End: at(22, 0).Add(72 * time.Hour), UID: "later"},
				{Summary: "Dentist", Start: at(18, 0), End: at(19, 0), UID: "dentist"},
				{Summary: "YUL-CUN 1884", Start: at(10, 0), End: at(15, 0), UID: "air"},
				{Summary: "CUN-YUL TS1885", Start: at(9, 30).Add(24 * time.Hour), End: at(14, 0).Add(24 * time.Hour), UID: "next"},
				{Summary: "YUL-MIA 100", Start: at(8, 0).Add(-48 * time.Hour), End: at(12, 0).Add(-48 * time.Hour), UID: "past"},
				{Summary: "YUL-CUN 1884", Start: at(0, 0), End: at(0, 0).Add(24 * time.Hour), AllDay: true, UID: "allday"},
				{Summary: "YUL-CUN 9999", Start: at(18, 0), End: at(22, 0), Cancelled: true, UID: "cancelled"},
			},
			want:   []string{"1884", "TS 1885"},
			inAir:  []bool{true, false},
			cities: []string{"Montreal", "Cancún"},
		},
		{
			name: "fewer than two",
			events: []flight.Event{
				{Summary: "YUL-CUN 1884", Start: at(18, 0), End: at(22, 0), UID: "only"},
			},
			want:   []string{"1884"},
			inAir:  []bool{false},
			cities: []string{"Montreal"},
		},
		{
			name:   "none upcoming",
			events: nil,
			want:   nil,
		},
		{
			name: "past and landed flights drop off",
			events: []flight.Event{
				{Summary: "YUL-CUN 1884", Start: at(6, 0), End: at(10, 0), UID: "landed"},
				{Summary: "YUL-CUN 1885", Start: at(8, 0), End: at(12, 0), UID: "ends now"},
			},
			want: nil,
		},
		{
			name: "departure at now counts as in the air",
			events: []flight.Event{
				{Summary: "YUL-CUN 1884", Start: at(12, 0), End: at(16, 0), UID: "now"},
			},
			want:   []string{"1884"},
			inAir:  []bool{true},
			cities: []string{"Montreal"},
		},
		{
			name: "tie on departure breaks by designator",
			events: []flight.Event{
				{Summary: "YUL-CUN 200", Start: at(18, 0), End: at(22, 0), UID: "b"},
				{Summary: "YUL-FLL 100", Start: at(18, 0), End: at(21, 0), UID: "a"},
			},
			want:   []string{"100", "200"},
			inAir:  []bool{false, false},
			cities: []string{"Montreal", "Montreal"},
		},
		{
			name: "same designator breaks by origin then uid",
			events: []flight.Event{
				{Summary: "YYZ-CUN 1884", Start: at(18, 0), End: at(22, 0), UID: "b"},
				{Summary: "YUL-CUN 1884", Start: at(18, 0), End: at(22, 0), UID: "c"},
				{Summary: "YUL-CUN 1884", Start: at(18, 0), End: at(22, 30), UID: "a"},
			},
			want:  []string{"1884", "1884"},
			inAir: []bool{false, false},
			// The two YUL rows are one flight, so the second card is YYZ.
			cities: []string{"Montreal", "Toronto"},
		},
		{
			name: "unknown airport keeps a blank city",
			events: []flight.Event{
				{Summary: "XYZ-QQQ 42", Start: at(18, 0), End: at(20, 0), UID: "unknown"},
			},
			want:   []string{"42"},
			inAir:  []bool{false},
			cities: []string{""},
		},
		{
			name: "overlapping airborne flights keep the one that departed first",
			events: []flight.Event{
				{Summary: "CUN-YUL 1885", Start: at(11, 0), End: at(16, 0), UID: "second"},
				{Summary: "YUL-CUN 1884", Start: at(9, 0), End: at(14, 0), UID: "first"},
			},
			want:   []string{"1884", "1885"},
			inAir:  []bool{true, true},
			cities: []string{"Montreal", "Cancún"},
		},
		{
			name: "zero length and reversed times are ignored",
			events: []flight.Event{
				{Summary: "YUL-CUN 1", Start: at(18, 0), End: at(18, 0), UID: "zero"},
				{Summary: "YUL-CUN 2", Start: at(20, 0), End: at(18, 0), UID: "backwards"},
				{Summary: "YUL-CUN 3", Start: at(18, 0), End: at(21, 0), UID: "ok"},
			},
			want:   []string{"3"},
			inAir:  []bool{false},
			cities: []string{"Montreal"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flight.Select(now, tt.events)
			if len(got) != len(tt.want) {
				t.Fatalf("len=%d, want %d (%v)", len(got), len(tt.want), designators(got))
			}
			for i := range tt.want {
				if got[i].Designator != tt.want[i] {
					t.Fatalf("flight %d designator=%q, want %q", i, got[i].Designator, tt.want[i])
				}
				if got[i].InAir != tt.inAir[i] {
					t.Fatalf("flight %d inAir=%v, want %v", i, got[i].InAir, tt.inAir[i])
				}
				if got[i].OriginCity != tt.cities[i] {
					t.Fatalf("flight %d city=%q, want %q", i, got[i].OriginCity, tt.cities[i])
				}
			}
			if tt.name == "same designator breaks by origin then uid" {
				if got[0].Origin != "YUL" || got[0].UID != "a" || got[1].Origin != "YYZ" || got[1].UID != "b" {
					t.Fatalf("tie break=%s/%s then %s/%s, want YUL/a then YYZ/b", got[0].Origin, got[0].UID, got[1].Origin, got[1].UID)
				}
			}
		})
	}
}

func TestSelectUsesArrivalNotDepartureToKeepAnAirborneFlight(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	events := []flight.Event{
		{
			Summary: "YUL-CUN 1884",
			Start:   now.Add(-2 * time.Hour),
			End:     now.Add(time.Hour),
			UID:     "air",
		},
	}
	got := flight.Select(now, events)
	if len(got) != 1 || !got[0].InAir {
		t.Fatalf("got %#v, want the airborne flight", got)
	}
	if !got[0].Departure.Equal(events[0].Start) || !got[0].Arrival.Equal(events[0].End) {
		t.Fatalf("times were rewritten: depart %s arrive %s", got[0].Departure, got[0].Arrival)
	}
	if got[0].DestinationCity != "Cancún" {
		t.Fatalf("destination city=%q, want Cancún", got[0].DestinationCity)
	}
}

func designators(flights []flight.Flight) []string {
	out := make([]string, len(flights))
	for i, f := range flights {
		out[i] = f.Designator
	}
	return out
}
