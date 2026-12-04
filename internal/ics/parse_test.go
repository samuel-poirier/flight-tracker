package ics_test

import (
	"strings"
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

func TestParseCalendar(t *testing.T) {
	summerNY := time.Date(2026, time.July, 15, 15, 0, 0, 0, time.UTC)
	winterUTC := time.Date(2026, time.January, 15, 15, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		in      string
		wantErr string
		check   func(t *testing.T, events []ics.Event)
	}{
		{
			name: "utc and toronto and floating and all day",
			in: join(
				"BEGIN:VCALENDAR",
				"VERSION:2.0",
				"BEGIN:VTIMEZONE",
				"TZID:America/Toronto",
				"BEGIN:STANDARD",
				"DTSTART:19701101T020000",
				"TZOFFSETTO:-0500",
				"END:STANDARD",
				"END:VTIMEZONE",
				"BEGIN:VEVENT",
				"UID:utc@example.com",
				"DTSTART:20260115T150000Z",
				"DTEND:20260115T190000Z",
				"SUMMARY:YUL-MIA 100",
				"END:VEVENT",
				"BEGIN:VEVENT",
				"UID:toronto@example.com",
				"DTSTART;TZID=America/Toronto:20260115T100000",
				"DTEND;TZID=America/Toronto:20260115T140000",
				"SUMMARY:yul-cun 1884",
				"END:VEVENT",
				"BEGIN:VEVENT",
				"UID:quoted@example.com",
				"DTSTART;TZID=\"America/New_York\":20260715T110000",
				"DTEND;TZID=\"America/New_York\":20260715T150000",
				"SUMMARY:YUL-CUN 1886",
				"END:VEVENT",
				"BEGIN:VEVENT",
				"UID:float@example.com",
				"DTSTART:20260115T100000",
				"DTEND:20260115T120000",
				"SUMMARY:YUL-CUN 1887",
				"END:VEVENT",
				"BEGIN:VEVENT",
				"UID:allday@example.com",
				"DTSTART;VALUE=DATE:20260615",
				"DTEND;VALUE=DATE:20260616",
				"SUMMARY:Layover Cancún",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 5 {
					t.Fatalf("len=%d, want 5", len(events))
				}
				if !events[0].Start.Equal(winterUTC) || !events[0].End.Equal(winterUTC.Add(4*time.Hour)) {
					t.Fatalf("utc event times %s %s", events[0].Start, events[0].End)
				}
				if !events[1].Start.Equal(winterUTC) {
					t.Fatalf("toronto wall 10:00 in January was %s, want %s", events[1].Start, winterUTC)
				}
				if !events[2].Start.Equal(summerNY) {
					t.Fatalf("new york summer 11:00 was %s, want %s", events[2].Start, summerNY)
				}
				if !events[3].Start.Equal(winterUTC) {
					t.Fatalf("floating time was %s, want Toronto %s", events[3].Start, winterUTC)
				}
				if !events[4].AllDay || events[4].Summary != "Layover Cancún" {
					t.Fatalf("all-day event=%+v", events[4])
				}
			},
		},
		{
			name: "folded line crlf escape and cancelled",
			in: strings.Join([]string{
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"UID:fold@example.com",
				"DTSTART:20260615T140000Z",
				"DTEND:20260615T180000Z",
				"SUMMARY:YUL-CUN",
				"  1884\\, extra",
				"STATUS:CANCELLED",
				"END:VEVENT",
				"END:VCALENDAR",
			}, "\r\n"),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 1 {
					t.Fatalf("len=%d", len(events))
				}
				if events[0].Summary != "YUL-CUN 1884, extra" {
					t.Fatalf("summary=%q", events[0].Summary)
				}
				if !events[0].Cancelled {
					t.Fatal("expected cancelled")
				}
			},
		},
		{
			name: "duration instead of dtend",
			in: join(
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"UID:dur@example.com",
				"DTSTART:20260615T140000Z",
				"DURATION:PT4H30M",
				"SUMMARY:YUL-CUN 1884",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				wantEnd := time.Date(2026, time.June, 15, 18, 30, 0, 0, time.UTC)
				if len(events) != 1 || !events[0].End.Equal(wantEnd) {
					t.Fatalf("end=%v len=%d", events, len(events))
				}
			},
		},
		{
			name: "bad timezone skips that event only",
			in: join(
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"UID:bad@example.com",
				"SUMMARY:YUL-CUN 1",
				"DTSTART;TZID=Not/AZone:20260615T100000",
				"DTEND;TZID=Not/AZone:20260615T120000",
				"END:VEVENT",
				"BEGIN:VEVENT",
				"UID:good@example.com",
				"SUMMARY:YUL-CUN 2",
				"DTSTART:20260615T140000Z",
				"DTEND:20260615T180000Z",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 1 || events[0].Summary != "YUL-CUN 2" {
					t.Fatalf("events=%+v", events)
				}
			},
		},
		{
			name: "alarm description does not replace the summary",
			in: join(
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"UID:alarm@example.com",
				"SUMMARY:YUL-CUN 1884",
				"DTSTART:20260615T140000Z",
				"DTEND:20260615T180000Z",
				"BEGIN:VALARM",
				"ACTION:DISPLAY",
				"DESCRIPTION:Dentist",
				"TRIGGER:-PT30M",
				"END:VALARM",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 1 || events[0].Summary != "YUL-CUN 1884" {
					t.Fatalf("events=%+v", events)
				}
				if events[0].Description != "" {
					t.Fatalf("alarm description leaked: %q", events[0].Description)
				}
			},
		},
		{
			name: "description keeps a delay note",
			in: join(
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"UID:delay@example.com",
				"SUMMARY:LAX-YUL 780",
				"DESCRIPTION:Delayed 45m",
				"DTSTART:20261212T214000Z",
				"DTEND:20261213T055500Z",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 1 || events[0].Description != "Delayed 45m" {
					t.Fatalf("events=%+v", events)
				}
			},
		},
		{
			name: "lowercase property names and tentative status",
			in: join(
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"uid:lower@example.com",
				"summary:YUL-CUN 1884",
				"dtstart:20260615T140000Z",
				"dtend:20260615T180000Z",
				"status:TENTATIVE",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 1 || events[0].Cancelled || events[0].UID != "lower@example.com" {
					t.Fatalf("events=%+v", events)
				}
			},
		},
		{
			name: "date only without value param is all day",
			in: join(
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"UID:date@example.com",
				"DTSTART:20260615",
				"SUMMARY:Layover Cancún",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 1 || !events[0].AllDay {
					t.Fatalf("events=%+v", events)
				}
			},
		},
		{
			name: "empty calendar",
			in: join(
				"BEGIN:VCALENDAR",
				"VERSION:2.0",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 0 {
					t.Fatalf("len=%d", len(events))
				}
			},
		},
		{
			name:    "not a calendar",
			in:      "hello",
			wantErr: "calendar",
		},
		{
			name: "bom is ignored",
			in: "\uFEFF" + join(
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"UID:bom@example.com",
				"SUMMARY:YUL-CUN 1884",
				"DTSTART:20260615T140000Z",
				"DTEND:20260615T180000Z",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				if len(events) != 1 {
					t.Fatalf("len=%d", len(events))
				}
			},
		},
		{
			name: "day and hour duration",
			in: join(
				"BEGIN:VCALENDAR",
				"BEGIN:VEVENT",
				"UID:week@example.com",
				"DTSTART:20260615T140000Z",
				"DURATION:P1DT2H",
				"SUMMARY:YUL-CUN 1884",
				"END:VEVENT",
				"END:VCALENDAR",
			),
			check: func(t *testing.T, events []ics.Event) {
				want := time.Date(2026, time.June, 16, 16, 0, 0, 0, time.UTC)
				if len(events) != 1 || !events[0].End.Equal(want) {
					t.Fatalf("end=%v", events)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			events, err := ics.Parse(strings.NewReader(tt.in))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err=%v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			tt.check(t, events)
		})
	}
}

func TestLocationAndStartKind(t *testing.T) {
	events, err := ics.Parse(strings.NewReader(join(
		"BEGIN:VCALENDAR",
		"BEGIN:VEVENT",
		"UID:costa@example.com",
		"SUMMARY:Flight AC 1862 from LIR to YUL",
		"LOCATION:Daniel Oduber Quiros International Airport\\nCosta Rica",
		"DTSTART;TZID=America/Costa_Rica:20261103T162000",
		"DTEND;TZID=America/Costa_Rica:20261103T212000",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:utc@example.com",
		"SUMMARY:Flight AC 1005 from FLL to YUL",
		"LOCATION:Fort Lauderdale FLL",
		"DTSTART:20261104T023000Z",
		"DTEND:20261104T063000Z",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:float@example.com",
		"SUMMARY:YUL-CUN 1884",
		"DTSTART:20260115T100000",
		"DTEND:20260115T140000",
		"END:VEVENT",
		"END:VCALENDAR",
	)))
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 3 {
		t.Fatalf("len=%d", len(events))
	}
	costa := events[0]
	want := time.Date(2026, 11, 3, 22, 20, 0, 0, time.UTC)
	if !costa.Start.Equal(want) || costa.StartKind != "tzid" || costa.TZID != "America/Costa_Rica" {
		t.Fatalf("costa=%+v", costa)
	}
	if costa.Location != "Daniel Oduber Quiros International Airport\nCosta Rica" {
		t.Fatalf("location=%q", costa.Location)
	}
	utc := events[1]
	if utc.StartKind != "utc" || utc.TZID != "" || !utc.Start.Equal(time.Date(2026, 11, 4, 2, 30, 0, 0, time.UTC)) {
		t.Fatalf("utc=%+v", utc)
	}
	if utc.Location != "Fort Lauderdale FLL" {
		t.Fatalf("utc location=%q", utc.Location)
	}
	if events[2].StartKind != "floating" || events[2].TZID != "" {
		t.Fatalf("floating=%+v", events[2])
	}
}

func join(lines ...string) string {
	return strings.Join(lines, "\n")
}
