package ics

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata" // Floating times and TZID values resolve without a system zoneinfo database.
)

const maxCalendar = 20 << 20

// Event is one VEVENT. Start and End are absolute instants.
// All-day events use DATE values and are flagged so the board can ignore them.
type Event struct {
	Summary     string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
	AllDay      bool
	Cancelled   bool
	UID         string
	// StartKind is "floating", "utc", or "tzid". TZID is the IANA name when StartKind is "tzid".
	// A floating time and TZID=America/Toronto are both Toronto instants, so the kind has to be stored.
	StartKind string
	TZID      string
}

const (
	startFloating = "floating"
	startUTC      = "utc"
	startTZID     = "tzid"
)

// torontoLoc is the zone used when a date-time has neither Z nor TZID.
// Google's secret feed usually sends UTC. A floating time is read as Toronto
// because that is the household clock the board displays.
var torontoLoc = sync.OnceValue(func() *time.Location {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		panic("America/Toronto: " + err.Error())
	}
	return loc
})

// Parse reads an iCalendar document and returns its events in file order.
// A single event with an unreadable timezone is skipped. The rest are kept.
func Parse(r io.Reader) ([]Event, error) {
	body, err := io.ReadAll(io.LimitReader(r, maxCalendar+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxCalendar {
		return nil, errors.New("calendar is too large")
	}
	text := unfold(string(body))
	text = strings.TrimPrefix(text, "\uFEFF")
	if !strings.Contains(strings.ToUpper(text), "BEGIN:VCALENDAR") {
		return nil, errors.New("not a calendar")
	}

	var (
		events  []Event
		inEvent bool
		depth   int
		cur     building
	)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			continue
		}
		name, params, value, ok := splitProp(line)
		if !ok {
			continue
		}
		switch name {
		case "BEGIN":
			if strings.EqualFold(value, "VEVENT") && !inEvent {
				inEvent = true
				depth = 0
				cur = building{}
				continue
			}
			if inEvent {
				depth++
			}
		case "END":
			if strings.EqualFold(value, "VEVENT") && inEvent && depth == 0 {
				if ev, keep := cur.finish(); keep {
					events = append(events, ev)
				}
				inEvent = false
				continue
			}
			if inEvent && depth > 0 {
				depth--
			}
		default:
			if inEvent && depth == 0 {
				cur.apply(name, params, value)
			}
		}
	}
	return events, nil
}

type building struct {
	ev          Event
	hasStart    bool
	hasEnd      bool
	hasDuration bool
	duration    time.Duration
	bad         bool
}

func (b *building) apply(name string, params map[string]string, value string) {
	if b.bad {
		return
	}
	switch name {
	case "SUMMARY":
		b.ev.Summary = unescape(value)
	case "DESCRIPTION":
		b.ev.Description = unescape(value)
	case "UID":
		b.ev.UID = unescape(value)
	case "LOCATION":
		b.ev.Location = unescape(value)
	case "STATUS":
		if strings.EqualFold(strings.TrimSpace(value), "CANCELLED") {
			b.ev.Cancelled = true
		}
	case "DTSTART":
		when, allDay, kind, tzid, err := parseWhen(params, value)
		if err != nil {
			b.bad = true
			return
		}
		b.ev.Start = when
		b.ev.AllDay = allDay
		b.ev.StartKind = kind
		b.ev.TZID = tzid
		b.hasStart = true
	case "DTEND":
		when, allDay, _, _, err := parseWhen(params, value)
		if err != nil {
			b.bad = true
			return
		}
		b.ev.End = when
		if allDay {
			b.ev.AllDay = true
		}
		b.hasEnd = true
	case "DURATION":
		d, err := parseDuration(value)
		if err != nil {
			return
		}
		b.duration = d
		b.hasDuration = true
	}
}

func (b building) finish() (Event, bool) {
	if b.bad || !b.hasStart {
		return Event{}, false
	}
	if !b.hasEnd && b.hasDuration && !b.ev.AllDay {
		b.ev.End = b.ev.Start.Add(b.duration)
		b.hasEnd = true
	}
	if b.ev.AllDay || b.hasEnd {
		return b.ev, true
	}
	return Event{}, false
}

func parseWhen(params map[string]string, value string) (time.Time, bool, string, string, error) {
	value = strings.TrimSpace(value)
	if strings.EqualFold(params["VALUE"], "DATE") || (len(value) == 8 && !strings.Contains(value, "T")) {
		t, err := time.ParseInLocation("20060102", value, torontoLoc())
		if err != nil {
			return time.Time{}, false, "", "", err
		}
		return t, true, startFloating, "", nil
	}
	if strings.HasSuffix(strings.ToUpper(value), "Z") {
		for _, layout := range []string{"20060102T150405Z", "20060102T1504Z"} {
			t, err := time.Parse(layout, strings.ToUpper(value))
			if err == nil {
				return t, false, startUTC, "", nil
			}
		}
		return time.Time{}, false, "", "", errors.New("unreadable date-time")
	}
	loc := torontoLoc()
	kind := startFloating
	tzid := ""
	if name := strings.Trim(params["TZID"], `"`); name != "" {
		loaded, err := time.LoadLocation(name)
		if err != nil {
			return time.Time{}, false, "", "", err
		}
		loc = loaded
		kind = startTZID
		tzid = name
	}
	for _, layout := range []string{"20060102T150405", "20060102T1504"} {
		t, err := time.ParseInLocation(layout, value, loc)
		if err == nil {
			return t, false, kind, tzid, nil
		}
	}
	return time.Time{}, false, "", "", errors.New("unreadable date-time")
}

func parseDuration(raw string) (time.Duration, error) {
	s := strings.TrimSpace(strings.ToUpper(raw))
	if s == "" {
		return 0, errors.New("empty duration")
	}
	sign := 1
	if s[0] == '-' {
		sign = -1
		s = s[1:]
	} else if s[0] == '+' {
		s = s[1:]
	}
	if !strings.HasPrefix(s, "P") {
		return 0, errors.New("invalid duration")
	}
	s = s[1:]
	var days, hours, mins, secs int
	inTime := false
	num := ""
	flush := func(unit byte) error {
		if num == "" {
			return errors.New("invalid duration")
		}
		n, err := strconv.Atoi(num)
		if err != nil {
			return err
		}
		num = ""
		switch unit {
		case 'W':
			if inTime {
				return errors.New("invalid duration")
			}
			days += n * 7
		case 'D':
			if inTime {
				return errors.New("invalid duration")
			}
			days += n
		case 'H':
			if !inTime {
				return errors.New("invalid duration")
			}
			hours = n
		case 'M':
			if !inTime {
				return errors.New("invalid duration")
			}
			mins = n
		case 'S':
			if !inTime {
				return errors.New("invalid duration")
			}
			secs = n
		default:
			return errors.New("invalid duration")
		}
		return nil
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == 'T':
			if inTime || num != "" {
				return 0, errors.New("invalid duration")
			}
			inTime = true
		case c >= '0' && c <= '9':
			num += string(c)
		default:
			if err := flush(c); err != nil {
				return 0, err
			}
		}
	}
	if num != "" {
		return 0, errors.New("invalid duration")
	}
	d := time.Duration(days)*24*time.Hour +
		time.Duration(hours)*time.Hour +
		time.Duration(mins)*time.Minute +
		time.Duration(secs)*time.Second
	return time.Duration(sign) * d, nil
}

func unfold(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	// RFC 5545 inserts a line break and one whitespace character. The whitespace is not part of the value.
	s = strings.ReplaceAll(s, "\n ", "")
	s = strings.ReplaceAll(s, "\n\t", "")
	return s
}

func splitProp(line string) (string, map[string]string, string, bool) {
	colon := strings.IndexByte(line, ':')
	if colon <= 0 {
		return "", nil, "", false
	}
	left, value := line[:colon], line[colon+1:]
	parts := strings.Split(left, ";")
	name := strings.ToUpper(strings.TrimSpace(parts[0]))
	params := make(map[string]string, len(parts)-1)
	for _, part := range parts[1:] {
		key, raw, found := strings.Cut(part, "=")
		if !found {
			continue
		}
		params[strings.ToUpper(strings.TrimSpace(key))] = strings.Trim(strings.TrimSpace(raw), `"`)
	}
	return name, params, value, name != ""
}

func unescape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			switch s[i+1] {
			case 'n', 'N':
				b.WriteByte('\n')
			default:
				b.WriteByte(s[i+1])
			}
			i++
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
