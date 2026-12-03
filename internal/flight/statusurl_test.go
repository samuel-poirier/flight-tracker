package flight_test

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

func TestACStatusURL(t *testing.T) {
	cun := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	example := flight.Flight{Airline: "AC", Number: "1885", Origin: "CUN", Departure: cun}
	const want = "https://www.aircanada.com/flifo/flight-details?f=1885&t=20261203&o=CUN&c=AC&l=en"
	if got, reason := flight.ACStatusURL(example, "en"); got != want || reason != "" {
		t.Fatalf("example=%q reason=%q", got, reason)
	}
	padded := example
	padded.Number = "0885"
	got, _ := flight.ACStatusURL(padded, "en")
	if !strings.Contains(got, "f=885&t=") || strings.Contains(got, "f=0885") {
		t.Fatalf("padded=%s", got)
	}
	lower := example
	lower.Origin = "cun"
	got, _ = flight.ACStatusURL(lower, "en")
	if !strings.Contains(got, "o=CUN&c=AC&l=en") {
		t.Fatalf("lower=%s", got)
	}
	if !strings.Contains(got, "?f=") || strings.Index(got, "&t=") < strings.Index(got, "?f=") {
		t.Fatal(got)
	}
	order := []string{"f=", "t=", "o=", "c=", "l="}
	pos := -1
	for _, key := range order {
		next := strings.Index(got, key)
		if next <= pos {
			t.Fatalf("order %s in %s", key, got)
		}
		pos = next
	}
}

func TestOriginDate(t *testing.T) {
	cancun := time.Date(2026, 7, 10, 23, 30, 0, 0, fixed(t, -5))
	got, reason := flight.ACStatusURL(flight.Flight{Airline: "AC", Number: "1885", Origin: "CUN", Departure: cancun}, "en")
	if reason != "" || !strings.Contains(got, "t=20260710") || strings.Contains(got, "t=20260711") {
		t.Fatalf("cancun=%s reason=%s", got, reason)
	}
	lax := time.Date(2026, 12, 12, 21, 40, 0, 0, fixed(t, -8))
	got, reason = flight.ACStatusURL(flight.Flight{Airline: "AC", Number: "100", Origin: "LAX", Departure: lax}, "en")
	if reason != "" || !strings.Contains(got, "t=20261212") || strings.Contains(got, "t=20261213") {
		t.Fatalf("lax=%s reason=%s", got, reason)
	}
	instant := time.Date(2026, 12, 13, 5, 40, 0, 0, time.UTC)
	west, _ := flight.ACStatusURL(flight.Flight{Airline: "AC", Number: "100", Origin: "LAX", Departure: instant}, "en")
	east, _ := flight.ACStatusURL(flight.Flight{Airline: "AC", Number: "100", Origin: "CUN", Departure: instant}, "en")
	if !strings.Contains(west, "t=20261212") || !strings.Contains(east, "t=20261213") {
		t.Fatalf("same instant west=%s east=%s", west, east)
	}
}

func TestMissingStatusURL(t *testing.T) {
	base := flight.Flight{Airline: "AC", Number: "1885", Origin: "CUN", Departure: time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)}
	cases := []flight.Flight{
		{Airline: "AC", Number: "1885", Origin: "CUN"},
		{Airline: "AC", Number: "1885", Departure: base.Departure},
		{Airline: "AC", Number: "1885", Origin: "CU", Departure: base.Departure},
		{Airline: "AC", Number: "1885", Origin: "ZZZ", Departure: base.Departure},
		{Airline: "AC", Origin: "CUN", Departure: base.Departure},
		{Airline: "AC", Number: "1884A", Origin: "CUN", Departure: base.Departure},
		{Airline: "AC", Number: "12345", Origin: "CUN", Departure: base.Departure},
	}
	for _, item := range cases {
		got, reason := flight.ACStatusURL(item, "en")
		if got != "" || reason == "" {
			t.Errorf("%+v url=%q reason=%q", item, got, reason)
		}
	}
	mismatch := base
	mismatch.Location = "Montreal YUL"
	got, reason := flight.ACStatusURL(mismatch, "en")
	if got != "" || reason != "origin mismatch" {
		t.Fatalf("mismatch url=%q reason=%q", got, reason)
	}
	street := base
	street.Origin = "LIR"
	street.Location = "Daniel Oduber Quiros International Airport\nBlvd. Aeropuerto s/n\nLiberia\nCosta Rica"
	got, reason = flight.ACStatusURL(street, "en")
	if reason != "" || !strings.Contains(got, "o=LIR") {
		t.Fatalf("street url=%q reason=%q", got, reason)
	}
}

func TestEveryFlightUsesAirCanada(t *testing.T) {
	when := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	for _, item := range []flight.Flight{
		{Airline: "TS", Number: "1885", Origin: "CUN", Departure: when},
		{Number: "1884", Origin: "YUL", Departure: when},
		{Airline: "QK", Number: "1863", Origin: "YUL", Departure: when},
		{Number: "0885", Origin: "LIR", Departure: when},
	} {
		got, reason := flight.ACStatusURL(item, "en")
		if reason != "" || !strings.Contains(got, "c=AC&l=en") {
			t.Fatalf("%+v url=%q reason=%q", item, got, reason)
		}
	}
	padded, reason := flight.ACStatusURL(flight.Flight{Number: "0885", Origin: "LIR", Departure: when}, "en")
	if reason != "" || !strings.Contains(padded, "f=885&") || strings.Contains(padded, "f=0885") {
		t.Fatalf("padded=%s reason=%s", padded, reason)
	}
	transat, reason := flight.ACStatusURL(flight.Flight{Airline: "TS", Number: "1885", Origin: "CUN", Departure: when}, "en")
	if reason != "" || !strings.Contains(transat, "f=1885") || !strings.Contains(transat, "c=AC") || strings.Contains(transat, "c=TS") {
		t.Fatalf("ts=%s reason=%s", transat, reason)
	}
}

func TestCarrierlessTitleBuildsAnAirCanadaURL(t *testing.T) {
	start := time.Date(2026, 11, 3, 17, 20, 0, 0, flight.Toronto())
	got, ok := oneFlight(t, flight.Event{
		Summary:   "Flight 1885 from LIR to YUL",
		Start:     start,
		End:       start.Add(4 * time.Hour),
		UID:       "plain-1885",
		StartKind: flight.StartTZID,
		TZID:      "America/Costa_Rica",
	})
	if !ok || got.Airline != "" || got.Designator != "1885" || got.Origin != "LIR" {
		t.Fatalf("flight=%+v ok=%v", got, ok)
	}
	link, reason := flight.ACStatusURL(got, "en")
	const want = "https://www.aircanada.com/flifo/flight-details?f=1885&t=20261103&o=LIR&c=AC&l=en"
	if link != want || reason != "" {
		t.Fatalf("link=%s reason=%s", link, reason)
	}

	gmail, ok := flight.ParseTitle("Flight to Montréal (1885)")
	if !ok || gmail.Airline != "" || gmail.Number != "1885" || gmail.Place != "Montréal" || gmail.Format != flight.FormatGmail {
		t.Fatalf("gmail=%+v ok=%v", gmail, ok)
	}
	zero, ok := oneFlight(t, flight.Event{
		Summary: "Flight 0885 from LIR to YUL",
		Start:   start,
		End:     start.Add(4 * time.Hour),
		UID:     "plain-0885",
	})
	if !ok || zero.Number != "0885" || zero.Designator != "0885" {
		t.Fatalf("zero=%+v ok=%v", zero, ok)
	}
	link, reason = flight.ACStatusURL(zero, "en")
	if reason != "" || !strings.Contains(link, "f=885&t=20261103&o=LIR&c=AC&l=en") {
		t.Fatalf("zero link=%s reason=%s", link, reason)
	}
}

func TestCarrierlessMergesWithAC(t *testing.T) {
	start := time.Date(2026, 12, 3, 16, 0, 0, 0, time.UTC)
	end := start.Add(4 * time.Hour)
	got := flight.FromEvents([]flight.Event{
		{Summary: "Flight 1885 from LIR to YUL", Start: start, End: end, UID: "plain"},
		{Summary: "Flight AC 1885 from LIR to YUL", Start: start, End: end, UID: "ac"},
		{Summary: "Flight TS 1885 from LIR to YUL", Start: start, End: end, UID: "ts"},
	})
	if len(got) != 1 {
		t.Fatalf("len=%d %+v", len(got), got)
	}
	link, reason := flight.ACStatusURL(got[0], "en")
	if reason != "" || !strings.Contains(link, "f=1885") || !strings.Contains(link, "o=LIR") || !strings.Contains(link, "c=AC&l=en") {
		t.Fatalf("link=%s reason=%s card=%+v", link, reason, got[0])
	}
}

func TestSamuelTitlesAndRealPair(t *testing.T) {
	toronto := flight.Toronto()
	yulStart := time.Date(2026, 12, 3, 9, 0, 0, 0, toronto)
	gmail, ok := oneFlight(t, flight.Event{
		Summary:  "Flight to Liberia (AC 1863)",
		Location: "Montreal YUL",
		Start:    yulStart,
		End:      yulStart.Add(4 * time.Hour),
		UID:      "gmail-1863",
	})
	if !ok {
		t.Fatal("gmail flight dropped")
	}
	link, reason := flight.ACStatusURL(gmail, "en")
	if link != "https://www.aircanada.com/flifo/flight-details?f=1863&t=20261203&o=YUL&c=AC&l=en" || reason != "" {
		t.Fatalf("gmail link=%s reason=%s flight=%+v", link, reason, gmail)
	}

	lir, err := time.LoadLocation("America/Costa_Rica")
	if err != nil {
		t.Fatal(err)
	}
	manualStart := time.Date(2026, 12, 3, 11, 0, 0, 0, lir)
	manual, ok := oneFlight(t, flight.Event{
		Summary:   "Flight AC 1862 from LIR to YUL",
		Start:     manualStart,
		End:       manualStart.Add(5 * time.Hour),
		UID:       "manual-1862",
		StartKind: flight.StartTZID,
		TZID:      "America/Costa_Rica",
	})
	if !ok {
		t.Fatal("manual flight dropped")
	}
	link, reason = flight.ACStatusURL(manual, "en")
	if link != "https://www.aircanada.com/flifo/flight-details?f=1862&t=20261203&o=LIR&c=AC&l=en" || reason != "" {
		t.Fatalf("manual link=%s reason=%s", link, reason)
	}

	// A Toronto-labeled start near midnight still uses the Liberia date.
	late := time.Date(2026, 11, 4, 0, 30, 0, 0, toronto)
	zoned, ok := oneFlight(t, flight.Event{
		Summary:   "Flight AC 1862 from LIR to YUL",
		Start:     late,
		End:       late.Add(4 * time.Hour),
		UID:       "late",
		StartKind: flight.StartTZID,
		TZID:      "America/Toronto",
	})
	if !ok {
		t.Fatal("late flight dropped")
	}
	link, _ = flight.ACStatusURL(zoned, "en")
	if !strings.Contains(link, "t=20261103") {
		t.Fatalf("toronto label on a Liberia origin gave %s", link)
	}

	utcStart := time.Date(2026, 11, 4, 2, 30, 0, 0, time.UTC)
	utcFlight, ok := oneFlight(t, flight.Event{
		Summary:   "Flight AC 1862 from LIR to YUL",
		Start:     utcStart,
		End:       utcStart.Add(4 * time.Hour),
		UID:       "utc",
		StartKind: flight.StartUTC,
	})
	if !ok {
		t.Fatal("utc flight dropped")
	}
	link, _ = flight.ACStatusURL(utcFlight, "en")
	if !strings.Contains(link, "t=20261103") || strings.Contains(link, "t=20261104") {
		t.Fatalf("utc start gave %s", link)
	}
}

func TestRealPairKeepsTheOriginZoneTimeAndTheQR(t *testing.T) {
	log := captureLog(t)
	toronto := flight.Toronto()
	aStart := time.Date(2026, 11, 3, 16, 20, 0, 0, toronto)
	bStart := time.Date(2026, 11, 3, 17, 20, 0, 0, toronto)
	end := time.Date(2026, 11, 3, 21, 55, 0, 0, toronto)
	got := flight.FromEvents([]flight.Event{
		{
			Summary:   "Flight to Montréal (AC 1862)",
			Location:  "Liberia LIR",
			Start:     aStart,
			End:       end,
			UID:       "gmail-1862",
			StartKind: flight.StartTZID,
			TZID:      "America/Toronto",
		},
		{
			Summary:   "Flight AC 1862 from LIR to YUL",
			Location:  "Daniel Oduber Quiros International Airport\nBlvd. Aeropuerto s/n\nLiberia\nCosta Rica",
			Start:     bStart,
			End:       end,
			UID:       "manual-1862",
			StartKind: flight.StartTZID,
			TZID:      "America/Costa_Rica",
		},
	})
	if len(got) != 1 {
		t.Fatalf("len=%d", len(got))
	}
	card := got[0]
	if !card.Departure.Equal(bStart) || card.Origin != "LIR" || card.Destination != "YUL" || card.Designator != "AC 1862" {
		t.Fatalf("card=%+v", card)
	}
	link, reason := flight.ACStatusURL(card, "en")
	const want = "https://www.aircanada.com/flifo/flight-details?f=1862&t=20261103&o=LIR&c=AC&l=en"
	if link != want || reason != "" {
		t.Fatalf("link=%s reason=%s", link, reason)
	}
	if strings.Count(log.String(), "merged flight start times differ") != 1 {
		t.Fatalf("log=%s", log.String())
	}
	if !strings.Contains(log.String(), "gmail-1862") || !strings.Contains(log.String(), "manual-1862") {
		t.Fatalf("log=%s", log.String())
	}
	if !strings.Contains(log.String(), "16:20:00") || !strings.Contains(log.String(), "17:20:00") {
		t.Fatalf("log=%s", log.String())
	}
}

func TestDuplicateRules(t *testing.T) {
	toronto := flight.Toronto()
	start := time.Date(2026, 12, 3, 9, 0, 0, 0, toronto)
	end := start.Add(5 * time.Hour)
	gmail := flight.Event{
		Summary: "Flight to Liberia (AC 1863)", Location: "Montreal YUL",
		Start: start, End: end, UID: "g",
	}
	manual := flight.Event{
		Summary: "Flight AC 1863 from YUL to LIR",
		Start:   start, End: end, UID: "m",
		StartKind: flight.StartTZID, TZID: "America/Toronto",
	}
	log := captureLog(t)
	got := flight.FromEvents([]flight.Event{gmail, manual})
	if len(got) != 1 || got[0].UID != "m" || got[0].Destination != "LIR" {
		t.Fatalf("agree=%+v", got)
	}
	if strings.Contains(log.String(), "merged flight") {
		t.Fatalf("agreeing times logged %s", log.String())
	}
	link, reason := flight.ACStatusURL(got[0], "en")
	if reason != "" || !strings.Contains(link, "f=1863&t=20261203&o=YUL&c=AC") {
		t.Fatalf("link=%s reason=%s", link, reason)
	}

	// A minute apart is still one card, with a warning, and the link stays.
	warn := captureLog(t)
	manual.Start = start.Add(61 * time.Second)
	manual.End = end
	split := flight.FromEvents([]flight.Event{gmail, manual})
	if len(split) != 1 {
		t.Fatalf("len=%d", len(split))
	}
	if _, splitReason := flight.ACStatusURL(split[0], "en"); splitReason != "" {
		t.Fatalf("reason=%s", splitReason)
	}
	if strings.Count(warn.String(), "merged flight start times differ") != 1 {
		t.Fatalf("log=%s", warn.String())
	}

	quiet := captureLog(t)
	manual.Start = start.Add(60 * time.Second)
	_ = flight.FromEvents([]flight.Event{gmail, manual})
	if strings.Contains(quiet.String(), "merged flight") {
		t.Fatalf("60s logged %s", quiet.String())
	}

	// Different origin-local dates do not merge.
	day := time.Date(2026, 11, 3, 22, 0, 0, 0, fixed(t, -6))
	next := time.Date(2026, 11, 4, 1, 0, 0, 0, fixed(t, -6))
	two := flight.FromEvents([]flight.Event{
		{Summary: "Flight AC 1862 from LIR to YUL", Start: day, End: day.Add(time.Hour), UID: "d1"},
		{Summary: "Flight AC 1862 from LIR to YUL", Start: next, End: next.Add(time.Hour), UID: "d2"},
	})
	if len(two) != 2 {
		t.Fatalf("dates merged: %+v", two)
	}

	// Jazz shares a key with AC and the link uses c=AC. The card keeps the winner's code.
	jazz := flight.FromEvents([]flight.Event{
		{Summary: "Flight QK 1863 from YUL to LIR", Start: start, End: end, UID: "b-jazz"},
		{Summary: "Flight AC 1863 from YUL to LIR", Start: start, End: end, UID: "a-ac"},
	})
	if len(jazz) != 1 || jazz[0].UID != "a-ac" {
		t.Fatalf("jazz=%+v", jazz)
	}
	link, reason = flight.ACStatusURL(jazz[0], "en")
	if reason != "" || !strings.Contains(link, "c=AC") || !strings.Contains(link, "f=1863") {
		t.Fatalf("jazz link=%s reason=%s", link, reason)
	}
	qk := flight.FromEvents([]flight.Event{
		{Summary: "Flight to Liberia (QK 1863)", Location: "Montreal YUL", Start: start, End: end, UID: "g-jazz"},
	})
	if len(qk) != 1 || qk[0].Designator != "QK 1863" {
		t.Fatalf("qk card=%+v", qk)
	}
	link, _ = flight.ACStatusURL(qk[0], "en")
	if !strings.Contains(link, "c=AC") {
		t.Fatalf("qk link=%s", link)
	}

	// Leading zeros are the same flight.
	zeros := flight.FromEvents([]flight.Event{
		{Summary: "YUL-LIR AC 0863", Start: start, End: end, UID: "z1"},
		{Summary: "YUL-LIR AC 863", Start: start, End: end, UID: "z2"},
	})
	if len(zeros) != 1 {
		t.Fatalf("zeros=%d", len(zeros))
	}
}

func TestMalformedLocation(t *testing.T) {
	start := time.Date(2026, 12, 3, 9, 0, 0, 0, flight.Toronto())
	end := start.Add(4 * time.Hour)
	dropped := flight.FromEvents([]flight.Event{
		{Summary: "Flight to Liberia (AC 1863)", Location: "Montreal", Start: start, End: end, UID: "city"},
		{Summary: "Flight to Liberia (AC 1863)", Start: start, End: end, UID: "empty"},
	})
	if len(dropped) != 0 {
		t.Fatalf("kept %+v", dropped)
	}
	got := flight.FromEvents([]flight.Event{{
		Summary:  "Flight AC 1862 from LIR to YUL",
		Location: "Montreal YUL",
		Start:    start,
		End:      end,
		UID:      "mismatch",
	}})
	if len(got) != 1 || got[0].Origin != "LIR" {
		t.Fatalf("card=%+v", got)
	}
	link, reason := flight.ACStatusURL(got[0], "en")
	if link != "" || reason != "origin mismatch" {
		t.Fatalf("link=%q reason=%q", link, reason)
	}
}

func TestEveryCityHasAZone(t *testing.T) {
	// The map is exercised through Zone. A missing name fails ACStatusURL for that origin.
	sample := []string{"YUL", "LIR", "CUN", "LAX", "FLL", "NRT", "YYT"}
	for _, code := range sample {
		if _, ok := flight.Zone(code); !ok {
			t.Errorf("%s did not load", code)
		}
	}
}

func oneFlight(t *testing.T, ev flight.Event) (flight.Flight, bool) {
	t.Helper()
	got := flight.FromEvents([]flight.Event{ev})
	if len(got) != 1 {
		return flight.Flight{}, false
	}
	return got[0], true
}

func fixed(t *testing.T, hours int) *time.Location {
	t.Helper()
	return time.FixedZone("fixed", hours*3600)
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}
