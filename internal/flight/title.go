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
	// Format is FormatRoute, FormatManual, or FormatGmail.
	Format string
	// Place is the destination city words of a Gmail title. The origin is not in that title.
	Place string
}

// Designator is the flight number as shown on a card, with the airline when one was present.
func (t Title) Designator() string {
	if t.Airline == "" {
		return t.Number
	}
	return t.Airline + " " + t.Number
}

// The whole summary has to be one flight. A layover named "Layover Cancún" must not match,
// and neither does a sentence that merely mentions a route.
// The route pattern stays first so the existing summaries keep their origin and destination.
var (
	routeRE  = regexp.MustCompile(`(?i)^\s*([A-Z]{3})\s*[-–—/]\s*([A-Z]{3})\s+([A-Z]{2,3})?\s*(\d{1,4}[A-Z]?)\s*$`)
	manualRE = regexp.MustCompile(`(?i)^\s*Flight\s+(?:([A-Z]{2,3})\s+)?(\d{1,4}[A-Z]?)\s+from\s+([A-Z]{3})\s+to\s+([A-Z]{3})\s*$`)
	gmailRE  = regexp.MustCompile(`(?i)^\s*Flight\s+to\s+(.+?)\s+\((?:([A-Z]{2,3})\s+)?(\d{1,4}[A-Z]?)\)\s*$`)
	iataTail = regexp.MustCompile(`(?i)(?:^|\s)([A-Z]{3})\s*$`)
)

// ParseTitle reads a route ("YUL-CUN 1884", "CUN-YUL TS1885"), a manual title
// ("Flight 1885 from LIR to YUL" or "Flight AC 1862 from LIR to YUL"), or a Gmail
// title ("Flight to Montréal (1885)" or "Flight to Montréal (AC 1862)").
// The carrier is optional. Matching is case-insensitive. A Gmail title has no
// origin; that comes from the location.
func ParseTitle(summary string) (Title, bool) {
	if match := routeRE.FindStringSubmatch(summary); match != nil {
		return Title{
			Origin:      strings.ToUpper(match[1]),
			Destination: strings.ToUpper(match[2]),
			Airline:     strings.ToUpper(match[3]),
			Number:      strings.ToUpper(match[4]),
			Format:      FormatRoute,
		}, true
	}
	if match := manualRE.FindStringSubmatch(summary); match != nil {
		return Title{
			Airline:     strings.ToUpper(match[1]),
			Number:      strings.ToUpper(match[2]),
			Origin:      strings.ToUpper(match[3]),
			Destination: strings.ToUpper(match[4]),
			Format:      FormatManual,
		}, true
	}
	if match := gmailRE.FindStringSubmatch(summary); match != nil {
		return Title{
			Place:   strings.TrimSpace(match[1]),
			Airline: strings.ToUpper(match[2]),
			Number:  strings.ToUpper(match[3]),
			Format:  FormatGmail,
		}, true
	}
	return Title{}, false
}

// trailingIATA is the last token of a location when it is exactly three letters.
// A street address is not scanned for an airport code buried in the middle.
func trailingIATA(location string) string {
	match := iataTail.FindStringSubmatch(strings.TrimSpace(location))
	if match == nil {
		return ""
	}
	return strings.ToUpper(match[1])
}
