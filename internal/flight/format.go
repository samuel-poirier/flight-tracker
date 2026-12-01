package flight

import (
	"fmt"
	"strings"
	"time"
)

// Clock is the Toronto time of day, "15:04".
func Clock(t time.Time) string {
	return t.In(Toronto()).Format("15:04")
}

// DateLabel is the Toronto calendar date. The year is included when it is not now's year.
func DateLabel(now, t time.Time) string {
	local := t.In(Toronto())
	if local.Year() != now.In(Toronto()).Year() {
		return local.Format("Mon 2 Jan 2006")
	}
	return local.Format("Mon 2 Jan")
}

// DurationLabel formats a flight length, such as "4h 30m".
func DurationLabel(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	d = d.Truncate(time.Minute)
	hours := d / time.Hour
	mins := (d % time.Hour) / time.Minute
	switch {
	case hours == 0:
		return fmt.Sprintf("%dm", mins)
	case mins == 0:
		return fmt.Sprintf("%dh", hours)
	default:
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
}

// Countdown is the phrase under a card. Before departure it counts down to
// pushback. Once the flight has left, and until it lands, it counts down to arrival.
// The live page adds seconds in the browser; this phrase is whole minutes.
func Countdown(now, depart, arrive time.Time) string {
	switch {
	case now.Before(depart):
		return "Departs in " + remain(depart.Sub(now))
	case now.Before(arrive):
		return "Lands in " + remain(arrive.Sub(now))
	default:
		return "Landed"
	}
}

func remain(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	d = d.Truncate(time.Minute)
	days := d / (24 * time.Hour)
	d -= days * 24 * time.Hour
	hours := d / time.Hour
	d -= hours * time.Hour
	mins := d / time.Minute

	var parts []string
	if days > 0 {
		parts = append(parts, fmt.Sprintf("%dd", days))
	}
	if hours > 0 || (days > 0 && mins > 0) {
		parts = append(parts, fmt.Sprintf("%dh", hours))
	}
	if mins > 0 || len(parts) == 0 {
		parts = append(parts, fmt.Sprintf("%dm", mins))
	}
	return strings.Join(parts, " ")
}
