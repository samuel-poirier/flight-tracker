package calendar

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

// Demo events sit on fixed days of the current Toronto month so the month and
// timeline views have something to draw whenever the process starts.
// Nothing in the fixture is a real roster.
//
// Clocks below are America/Toronto, the same clock the board renders.
// The Los Angeles legs therefore show Toronto times: the outbound arrives at
// 17:15 (14:15 in Los Angeles) and the delayed return leaves at 19:40
// (16:40 in Los Angeles).

var demoZone = sync.OnceValue(func() *time.Location {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		panic("America/Toronto: " + err.Error())
	}
	return loc
})

// DemoICS builds a fixture calendar around now.
// The month holds a landed turn, a same-day turn, a three-leg trip with a
// delayed return, an overnight, and an open pairing that has not come home.
// An all-day layover and a non-flight sit in the file so the board can ignore them.
func DemoICS(now time.Time) string {
	local := now.In(demoZone())
	y, m, _ := local.Date()
	at := func(day, hour, min int) time.Time {
		return time.Date(y, m, day, hour, min, 0, 0, demoZone())
	}
	// Day 10 of the next month sits past the trailing days of this month's grid.
	nextMonth := time.Date(y, m, 1, 0, 0, 0, 0, demoZone()).AddDate(0, 1, 0)
	laterOut := time.Date(nextMonth.Year(), nextMonth.Month(), 10, 8, 0, 0, 0, demoZone())
	laterBack := time.Date(nextMonth.Year(), nextMonth.Month(), 10, 18, 0, 0, 0, demoZone())

	events := []string{
		vevent("demo-mia-out@example.com", "YUL-MIA 100", "", at(1, 7, 15), at(1, 11, 5)),
		vevent("demo-mia-back@example.com", "MIA-YUL 101", "", at(1, 16, 40), at(1, 20, 25)),
		vevent("demo-cun-out@example.com", "YUL-CUN 1884", "", at(5, 7, 15), at(5, 11, 30)),
		vevent("demo-cun-back@example.com", "CUN-YUL TS1885", "", at(5, 14, 20), at(5, 18, 55)),
		vevent("demo-yyz@example.com", "YUL-YYZ 412", "", at(10, 8, 10), at(10, 9, 25)),
		vevent("demo-lax@example.com", "YYZ-LAX 791", "", at(10, 11, 50), at(10, 17, 15)),
		vevent("demo-lax-back@example.com", "LAX-YUL 780", "Delayed 45m", at(12, 19, 40), at(13, 0, 55)),
		vevent("demo-fll-out@example.com", "YUL-FLL 200", "", at(16, 9, 40), at(16, 13, 15)),
		vevent("demo-fll-back@example.com", "FLL-YUL 201", "", at(17, 10, 5), at(17, 13, 40)),
		vevent("demo-open@example.com", "YUL-MCO 330", "", at(28, 9, 10), at(28, 12, 40)),
		vevent("demo-later-out@example.com", "YUL-YOW 440", "", laterOut, laterOut.Add(70*time.Minute)),
		vevent("demo-later-back@example.com", "YOW-YUL 441", "", laterBack, laterBack.Add(70*time.Minute)),
		allDay("demo-layover@example.com", "Layover Los Angeles", at(10, 0, 0), at(13, 0, 0)),
		vevent("demo-other@example.com", "Dentist", "", at(2, 15, 0), at(2, 16, 0)),
		cancelled("demo-cancelled@example.com", "YUL-BOS 999", at(8, 9, 0), at(8, 11, 0)),
	}
	parts := make([]string, 0, len(events)+4)
	parts = append(parts, "BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//flight-tracker//demo//EN")
	parts = append(parts, events...)
	parts = append(parts, "END:VCALENDAR", "")
	return strings.Join(parts, "\r\n")
}

func vevent(uid, summary, description string, start, end time.Time) string {
	lines := []string{
		"BEGIN:VEVENT",
		"UID:" + uid,
		"DTSTART:" + utcStamp(start),
		"DTEND:" + utcStamp(end),
		"SUMMARY:" + summary,
	}
	if description != "" {
		lines = append(lines, "DESCRIPTION:"+description)
	}
	lines = append(lines, "END:VEVENT")
	return strings.Join(lines, "\r\n")
}

func allDay(uid, summary string, start, end time.Time) string {
	// DTEND for a DATE value is exclusive.
	return strings.Join([]string{
		"BEGIN:VEVENT",
		"UID:" + uid,
		"DTSTART;VALUE=DATE:" + start.In(demoZone()).Format("20060102"),
		"DTEND;VALUE=DATE:" + end.In(demoZone()).Format("20060102"),
		"SUMMARY:" + summary,
		"END:VEVENT",
	}, "\r\n")
}

func cancelled(uid, summary string, start, end time.Time) string {
	return strings.Join([]string{
		"BEGIN:VEVENT",
		"UID:" + uid,
		"DTSTART:" + utcStamp(start),
		"DTEND:" + utcStamp(end),
		"SUMMARY:" + summary,
		"STATUS:CANCELLED",
		"END:VEVENT",
	}, "\r\n")
}

func utcStamp(t time.Time) string {
	return t.UTC().Format("20060102T150405Z")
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
