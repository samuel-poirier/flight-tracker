package calendar

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

// Demo offsets are fixed so a screenshot and a test see the same kinds of events:
// one flight already in the air, one later flight, and several entries the board must ignore.
const (
	demoAirborneFor = 90 * time.Minute
	demoLandsIn     = 2 * time.Hour
	demoNextIn      = 26 * time.Hour
	demoNextLength  = 4*time.Hour + 45*time.Minute
)

var demoZone = sync.OnceValue(func() *time.Location {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		panic("America/Toronto: " + err.Error())
	}
	return loc
})

// DemoICS builds a fixture calendar around now. Nothing in it is a real roster.
func DemoICS(now time.Time) string {
	z := func(t time.Time) string {
		return t.UTC().Format("20060102T150405Z")
	}
	day := now.In(demoZone())
	inAirStart := now.Add(-demoAirborneFor)
	inAirEnd := now.Add(demoLandsIn)
	nextStart := now.Add(demoNextIn)
	nextEnd := nextStart.Add(demoNextLength)
	pastStart := now.Add(-30 * time.Hour)
	pastEnd := now.Add(-26 * time.Hour)
	laterStart := now.Add(72 * time.Hour)
	laterEnd := laterStart.Add(4 * time.Hour)
	dentistStart := now.Add(20 * time.Hour)
	dentistEnd := dentistStart.Add(time.Hour)

	return strings.Join([]string{
		"BEGIN:VCALENDAR",
		"VERSION:2.0",
		"PRODID:-//flight-tracker//demo//EN",
		"BEGIN:VEVENT",
		"UID:demo-air@example.com",
		"DTSTART:" + z(inAirStart),
		"DTEND:" + z(inAirEnd),
		"SUMMARY:YUL-CUN 1884",
		"STATUS:CONFIRMED",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:demo-next@example.com",
		"DTSTART:" + z(nextStart),
		"DTEND:" + z(nextEnd),
		"SUMMARY:CUN-YUL TS1885",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:demo-later@example.com",
		"DTSTART:" + z(laterStart),
		"DTEND:" + z(laterEnd),
		"SUMMARY:YUL-FLL 200",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:demo-past@example.com",
		"DTSTART:" + z(pastStart),
		"DTEND:" + z(pastEnd),
		"SUMMARY:YUL-MIA 100",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:demo-layover@example.com",
		"DTSTART;VALUE=DATE:" + day.Format("20060102"),
		"DTEND;VALUE=DATE:" + day.Add(24*time.Hour).Format("20060102"),
		"SUMMARY:Layover Cancún",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:demo-other@example.com",
		"DTSTART:" + z(dentistStart),
		"DTEND:" + z(dentistEnd),
		"SUMMARY:Dentist",
		"END:VEVENT",
		"END:VCALENDAR",
		"",
	}, "\r\n")
}

// ParseDemo parses DemoICS at now.
func ParseDemo(now time.Time) ([]ics.Event, error) {
	return ics.Parse(strings.NewReader(DemoICS(now)))
}

// Demo loads the fixture calendar using now at each refresh.
func Demo(now func() time.Time) Loader {
	return func(context.Context) ([]ics.Event, error) {
		if now == nil {
			now = time.Now
		}
		return ParseDemo(now())
	}
}
