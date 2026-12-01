package flight

import (
	"regexp"
	"strings"
)

// Title is a flight parsed from a calendar event summary.
type Title struct {
	Origin      string
	Destination string
	Airline     string
	Number      string
}

// Designator is the flight number as shown on a card, with the airline when one was present.
func (t Title) Designator() string {
	if t.Airline == "" {
		return t.Number
	}
	return t.Airline + " " + t.Number
}

// The whole summary has to be the route. A layover named "Layover Cancún" must not match,
// and neither does a sentence that merely mentions a route.
var titleRE = regexp.MustCompile(`(?i)^\s*([A-Z]{3})\s*[-–—/]\s*([A-Z]{3})\s+([A-Z]{2,3})?\s*(\d{1,4}[A-Z]?)\s*$`)

// ParseTitle reads a summary such as "YUL-CUN 1884" or "CUN-YUL TS1885".
// Matching is case-insensitive and allows extra whitespace, a dash or slash,
// and an optional 2 or 3 letter airline prefix.
func ParseTitle(summary string) (Title, bool) {
	match := titleRE.FindStringSubmatch(summary)
	if match == nil {
		return Title{}, false
	}
	return Title{
		Origin:      strings.ToUpper(match[1]),
		Destination: strings.ToUpper(match[2]),
		Airline:     strings.ToUpper(match[3]),
		Number:      strings.ToUpper(match[4]),
	}, true
}
