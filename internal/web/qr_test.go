package web_test

import (
	"context"
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/ics"
	"github.com/samuel-poirier/flight-tracker/internal/web"
)

func TestStatusQR(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	at := func(day, hour, min int) time.Time {
		return time.Date(2026, time.June, day, hour, min, 0, 0, time.FixedZone("EDT", -4*3600))
	}
	three := []ics.Event{
		{UID: "a", Summary: "YUL-CUN AC 1885", Start: at(15, 18, 0), End: at(15, 23, 0)},
		{UID: "b", Summary: "CUN-YUL AC 1886", Start: at(16, 10, 0), End: at(16, 15, 0)},
		{UID: "c", Summary: "YUL-FLL AC 1887", Start: at(20, 10, 0), End: at(20, 14, 0)},
	}
	body, payload := board(t, now, three)
	if strings.Count(body, `<svg class="qr"`) != 2 || strings.Contains(body, "1887") {
		t.Fatalf("svg=%d has third=%v", strings.Count(body, `<svg class="qr"`), strings.Contains(body, "1887"))
	}
	if len(payload) != 2 || payload[0].StatusURL == "" || payload[1].StatusURL == "" {
		t.Fatalf("api=%+v", payload)
	}
	if !strings.Contains(payload[0].StatusURL, "f=1885&t=20260615&o=YUL&c=AC&l=en") {
		t.Fatalf("first=%s", payload[0].StatusURL)
	}

	mixedBody, mixed := board(t, now, []ics.Event{
		{UID: "ts", Summary: "CUN-YUL TS 1885", Start: at(15, 18, 0), End: at(15, 23, 0)},
		{UID: "ac", Summary: "YUL-CUN AC 1886", Start: at(16, 10, 0), End: at(16, 15, 0)},
	})
	cards := strings.Split(mixedBody, "<article")
	if len(cards) != 3 {
		t.Fatalf("articles=%d", len(cards)-1)
	}
	if !strings.Contains(cards[1], `<svg class="qr"`) || !strings.Contains(cards[1], "TS 1885") || !strings.Contains(cards[2], `<svg class="qr"`) {
		t.Fatal("a titled carrier lost its text or its QR")
	}
	if len(mixed) != 2 || !strings.Contains(mixed[0].StatusURL, "c=AC") || strings.Contains(mixed[0].StatusURL, "c=TS") || !strings.Contains(mixed[1].StatusURL, "c=AC") {
		t.Fatalf("mixed api=%+v", mixed)
	}

	unknownBody, unknown := board(t, now, []ics.Event{
		{UID: "z", Summary: "ZZZ-YUL AC 1885", Start: at(16, 10, 0), End: at(16, 14, 0)},
	})
	if strings.Contains(unknownBody, `<svg class="qr"`) || !strings.Contains(unknownBody, "Status link unavailable: unknown origin") {
		t.Fatalf("unknown page missing the note")
	}
	if len(unknown) != 1 || unknown[0].StatusURL != "" {
		t.Fatalf("unknown api=%+v", unknown)
	}

	dupBody, dup := board(t, now, []ics.Event{
		{UID: "g", Summary: "Flight to Cancún (AC 1885)", Location: "Montreal YUL", Start: at(16, 10, 0), End: at(16, 15, 0)},
		{UID: "m", Summary: "Flight AC 1885 from YUL to CUN", Start: at(16, 10, 0), End: at(16, 15, 0), StartKind: "tzid", TZID: "America/Toronto"},
		{UID: "later", Summary: "YUL-FLL AC 1887", Start: at(20, 10, 0), End: at(20, 14, 0)},
	})
	if strings.Count(dupBody, `<svg class="qr"`) != 2 {
		t.Fatalf("duplicate pair svg=%d", strings.Count(dupBody, `<svg class="qr"`))
	}
	if len(dup) != 2 || !strings.Contains(dup[0].StatusURL, "f=1885") || !strings.Contains(dup[1].StatusURL, "f=1887") {
		t.Fatalf("dup api=%+v", dup)
	}

	page := serve(t, now, three)
	for _, path := range []string{"/calendar", "/timeline"} {
		view := get(t, page, path).Body.String()
		if strings.Contains(view, `<svg class="qr"`) || strings.Contains(view, "aircanada.com") {
			t.Fatalf("%s drew a status QR", path)
		}
	}
	assertQuietPage(t, body)
}

func TestRealPairOnTheBoard(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, toronto)
	startA := time.Date(2026, 11, 3, 16, 20, 0, 0, toronto)
	startB := time.Date(2026, 11, 3, 17, 20, 0, 0, toronto)
	end := time.Date(2026, 11, 3, 21, 55, 0, 0, toronto)
	fll := time.Date(2026, 11, 15, 14, 10, 0, 0, toronto)
	events := []ics.Event{
		{
			UID: "gmail-1862", Summary: "Flight to Montréal (AC 1862)", Location: "Liberia LIR",
			Start: startA, End: end, StartKind: "tzid", TZID: "America/Toronto",
		},
		{
			UID: "manual-1862", Summary: "Flight AC 1862 from LIR to YUL",
			Location: "Daniel Oduber Quiros International Airport\nBlvd. Aeropuerto s/n\nLiberia\nCosta Rica",
			Start:    startB, End: end, StartKind: "tzid", TZID: "America/Costa_Rica",
		},
		{
			UID: "gmail-1005", Summary: "Flight to Montreal (AC 1005)", Location: "Fort Lauderdale FLL",
			Start: fll, End: fll.Add(3*time.Hour + 20*time.Minute), StartKind: "tzid", TZID: "America/Toronto",
		},
	}
	body, payload := board(t, now, events)
	if strings.Count(body, `<svg class="qr"`) != 2 || len(payload) != 2 {
		t.Fatalf("svg=%d flights=%d", strings.Count(body, `<svg class="qr"`), len(payload))
	}
	if !strings.Contains(body, "17:20") {
		t.Fatal("card did not show the manual departure")
	}
	const want = "https://www.aircanada.com/flifo/flight-details?f=1862&t=20261103&o=LIR&c=AC&l=en"
	if payload[0].StatusURL != want {
		t.Fatalf("1862=%s", payload[0].StatusURL)
	}
	if payload[1].StatusURL != "https://www.aircanada.com/flifo/flight-details?f=1005&t=20261115&o=FLL&c=AC&l=en" {
		t.Fatalf("1005=%s", payload[1].StatusURL)
	}
	assertQuietPage(t, body)
}

func TestFeedStartKinds(t *testing.T) {
	named := mustParse(t, strings.Join([]string{
		"BEGIN:VCALENDAR",
		"BEGIN:VEVENT",
		"UID:named",
		"SUMMARY:Flight AC 1862 from LIR to YUL",
		"DTSTART;TZID=America/Costa_Rica:20261103T162000",
		"DTEND;TZID=America/Costa_Rica:20261103T212000",
		"END:VEVENT",
		"END:VCALENDAR",
	}, "\n"))
	utc := mustParse(t, strings.Join([]string{
		"BEGIN:VCALENDAR",
		"BEGIN:VEVENT",
		"UID:utc",
		"SUMMARY:Flight AC 1862 from LIR to YUL",
		"DTSTART:20261104T023000Z",
		"DTEND:20261104T063000Z",
		"END:VEVENT",
		"END:VCALENDAR",
	}, "\n"))
	now := time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)
	_, namedAPI := board(t, now, named)
	_, utcAPI := board(t, now, utc)
	if len(namedAPI) != 1 || namedAPI[0].StatusURL != "https://www.aircanada.com/flifo/flight-details?f=1862&t=20261103&o=LIR&c=AC&l=en" {
		t.Fatalf("named=%+v", namedAPI)
	}
	if len(utcAPI) != 1 || !strings.Contains(utcAPI[0].StatusURL, "t=20261103&o=LIR") || strings.Contains(utcAPI[0].StatusURL, "t=20261104") {
		t.Fatalf("utc=%+v", utcAPI)
	}
}

type apiFlight struct {
	StatusURL string `json:"statusUrl"`
}

func board(t *testing.T, now time.Time, events []ics.Event) (string, []apiFlight) {
	t.Helper()
	page := serve(t, now, events)
	res := get(t, page, "/")
	api := get(t, page, "/api/flights")
	var payload struct {
		Flights []apiFlight `json:"flights"`
	}
	if err := json.Unmarshal(api.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	return res.Body.String(), payload.Flights
}

func serve(t *testing.T, now time.Time, events []ics.Event) http.Handler {
	t.Helper()
	return web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return events, nil
	})
}

func mustParse(t *testing.T, raw string) []ics.Event {
	t.Helper()
	events, err := ics.Parse(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return events
}

var hrefAttr = regexp.MustCompile(`(?i)\shref="[^"]*"`)

func assertQuietPage(t *testing.T, body string) {
	t.Helper()
	for _, bad := range []string{"<img", "<script src", "style=", "@import"} {
		if strings.Contains(body, bad) {
			t.Errorf("page contains %q", bad)
		}
	}
	stripped := hrefAttr.ReplaceAllString(body, ` href=""`)
	if strings.Contains(stripped, "http://") || strings.Contains(stripped, "https://") {
		t.Fatal("page has an http URL outside an href")
	}
	for _, svg := range svgChunks(body) {
		if strings.Contains(svg, "<script") || strings.Contains(svg, "style=") {
			t.Fatal("svg contains a script or a style attribute")
		}
	}
}

func svgChunks(body string) []string {
	var out []string
	rest := body
	for {
		i := strings.Index(rest, "<svg")
		if i < 0 {
			return out
		}
		rest = rest[i:]
		j := strings.Index(rest, "</svg>")
		if j < 0 {
			return out
		}
		out = append(out, rest[:j])
		rest = rest[j+6:]
	}
}
