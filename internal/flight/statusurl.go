package flight

import (
	"net/url"
	"strconv"
	"strings"
)

// statusLinks is the carrier extension point. Jazz (QK) uses the Air Canada page
// until the calendar's name for those flights is settled. The card still shows QK.
var statusLinks = map[string]func(Flight, string) (string, string){
	"AC": acStatusURL,
	"QK": acStatusURL,
}

// ACStatusURL builds an Air Canada flight-status URL, or a reason to show instead.
// A carrier with no entry returns an empty URL and an empty reason, and the card shows neither.
// lang is part of the carrier-map signature. v1 links are English.
func ACStatusURL(f Flight, lang string) (string, string) {
	_ = lang
	build, ok := statusLinks[strings.ToUpper(strings.TrimSpace(f.Airline))]
	if !ok {
		return "", ""
	}
	return build(f, "en")
}

func acStatusURL(f Flight, _ string) (string, string) {
	number, reason := flightNumber(f.Number)
	if reason != "" {
		return "", reason
	}
	origin, reason := originCode(f.Origin)
	if reason != "" {
		return "", reason
	}
	if tail := trailingIATA(f.Location); tail != "" && tail != origin {
		return "", "origin mismatch"
	}
	if f.Departure.IsZero() {
		return "", "missing departure"
	}
	loc, _ := Zone(origin)
	// t is the winner's instant on the origin airport's calendar, not the Toronto date.
	date := f.Departure.In(loc).Format("20060102")
	// url.Values.Encode sorts keys. The status page example is f, t, o, c, l, in that order.
	query := "f=" + url.QueryEscape(number) +
		"&t=" + url.QueryEscape(date) +
		"&o=" + url.QueryEscape(origin) +
		"&c=" + url.QueryEscape("AC") +
		"&l=" + url.QueryEscape("en")
	return "https://www.aircanada.com/flifo/flight-details?" + query, ""
}

func flightNumber(number string) (string, string) {
	number = strings.TrimSpace(number)
	if number == "" {
		return "", "missing flight number"
	}
	for _, r := range number {
		if r < '0' || r > '9' {
			return "", "non-numeric flight number"
		}
	}
	n, err := strconv.Atoi(number)
	if err != nil {
		return "", "non-numeric flight number"
	}
	if n > 9999 {
		return "", "invalid flight number"
	}
	return strconv.Itoa(n), ""
}

func originCode(code string) (string, string) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if code == "" {
		return "", "missing origin"
	}
	if len(code) != 3 || !letters(code) {
		return "", "invalid origin"
	}
	if _, ok := Zone(code); !ok {
		return "", "unknown origin"
	}
	return code, ""
}

func letters(s string) bool {
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
