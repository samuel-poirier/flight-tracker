package web_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/calendar"
	"github.com/samuel-poirier/flight-tracker/internal/ics"
	"github.com/samuel-poirier/flight-tracker/internal/web"
)

func TestBoardAndAPI(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	const secret = "super-secret-token"
	events, err := ics.Parse(strings.NewReader(strings.Join([]string{
		"BEGIN:VCALENDAR",
		"BEGIN:VEVENT",
		"UID:air@example.com",
		"SUMMARY:YUL-CUN 1884",
		"DTSTART;TZID=America/Toronto:20260615T100000",
		"DTEND;TZID=America/Toronto:20260615T150000",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:next@example.com",
		"SUMMARY:CUN-YUL TS1885",
		"DTSTART:20260616T133000Z",
		"DTEND:20260616T180000Z",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:later@example.com",
		"SUMMARY:YUL-FLL 200",
		"DTSTART:20260620T150000Z",
		"DTEND:20260620T200000Z",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:layover@example.com",
		"SUMMARY:Layover Cancún",
		"DTSTART;VALUE=DATE:20260615",
		"DTEND;VALUE=DATE:20260616",
		"END:VEVENT",
		"BEGIN:VEVENT",
		"UID:other@example.com",
		"SUMMARY:Dentist",
		"DTSTART;TZID=America/Toronto:20260615T180000",
		"DTEND;TZID=America/Toronto:20260615T190000",
		"END:VEVENT",
		"END:VCALENDAR",
	}, "\n")))
	if err != nil {
		t.Fatal(err)
	}

	handler := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return events, nil
	})

	page := get(t, handler, "/")
	if page.Code != http.StatusOK {
		t.Fatalf("status=%d", page.Code)
	}
	if ct := page.Header().Get("Content-Type"); !strings.Contains(ct, "text/html") {
		t.Fatalf("content type=%s", ct)
	}
	if page.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("cache-control=%s", page.Header().Get("Cache-Control"))
	}
	body := page.Body.String()
	for _, want := range []string{
		"Avery",
		"Avery · next flights",
		"YUL", "CUN", "Montreal", "Cancún",
		"1884", "TS 1885",
		"In the air", "Upcoming",
		"10:00", "15:00", "09:30",
		"Mon 15 Jun", "Tue 16 Jun",
		"5h", "4h 30m",
		"Lands in 3h", "Departs in 21h 30m",
		`name="viewport"`,
		"font-size: var(--text-key)",
		"font-size: var(--text-body)",
		"font-size: var(--text-floor)",
		"touch-action: pan-y",
		"min-height: 88px",
		"--text-key: 40px",
		"--text-body: 24px",
		"--text-floor: 20px",
		`http-equiv="refresh"`,
		"setInterval",
		"noindex",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %q", want)
		}
	}
	for _, absent := range []string{"Dentist", "Layover", "FLL", "Caroline", secret, "max-height: 640px", "--wails-draggable"} {
		if strings.Contains(body, absent) {
			t.Errorf("page should not contain %q", absent)
		}
	}

	api := get(t, handler, "/api/flights")
	if api.Code != http.StatusOK {
		t.Fatalf("api status=%d body=%s", api.Code, api.Body.String())
	}
	if !strings.Contains(api.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("api content type=%s", api.Header().Get("Content-Type"))
	}
	var payload struct {
		Timezone    string `json:"timezone"`
		GeneratedAt string `json:"generatedAt"`
		Flights     []struct {
			Origin          string `json:"origin"`
			OriginCity      string `json:"originCity"`
			Destination     string `json:"destination"`
			DestinationCity string `json:"destinationCity"`
			FlightNumber    string `json:"flightNumber"`
			Departure       string `json:"departure"`
			Arrival         string `json:"arrival"`
			Duration        string `json:"duration"`
			Status          string `json:"status"`
		} `json:"flights"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(api.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Error != "" || payload.Timezone != "America/Toronto" {
		t.Fatalf("payload=%+v", payload)
	}
	if payload.GeneratedAt != "2026-06-15T12:00:00-04:00" {
		t.Fatalf("generatedAt=%s", payload.GeneratedAt)
	}
	if len(payload.Flights) != 2 {
		t.Fatalf("flights=%d", len(payload.Flights))
	}
	first := payload.Flights[0]
	if first.FlightNumber != "1884" || first.Status != "in_air" || first.OriginCity != "Montreal" || first.DestinationCity != "Cancún" {
		t.Fatalf("first=%+v", first)
	}
	if first.Departure != "2026-06-15T10:00:00-04:00" || first.Arrival != "2026-06-15T15:00:00-04:00" || first.Duration != "5h" {
		t.Fatalf("first times=%+v", first)
	}
	second := payload.Flights[1]
	if second.FlightNumber != "TS 1885" || second.Status != "upcoming" || second.Departure != "2026-06-16T09:30:00-04:00" {
		t.Fatalf("second=%+v", second)
	}
	if strings.Contains(api.Body.String(), secret) {
		t.Fatal("api leaked secret")
	}

	health := get(t, handler, "/healthz")
	if health.Code != http.StatusOK || health.Body.String() != "ok\n" {
		t.Fatalf("health=%d %q", health.Code, health.Body.String())
	}

	missing := get(t, handler, "/missing")
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing=%d", missing.Code)
	}
	post := httptest.NewRequest(http.MethodPost, "/api/flights", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, post)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("post=%d", rec.Code)
	}
}

func TestEmptyAndHiddenErrors(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	const secret = "super-secret-token"
	empty := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return nil, nil
	})
	page := get(t, empty, "/")
	if !strings.Contains(page.Body.String(), "No upcoming flights") {
		t.Fatalf("body=%s", page.Body.String())
	}
	api := get(t, empty, "/api/flights")
	if !strings.Contains(api.Body.String(), `"flights":[]`) {
		t.Fatalf("api=%s", api.Body.String())
	}

	broken := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return nil, errors.New("fetch https://calendar.google.com/calendar/ical/" + secret + "/basic.ics failed")
	})
	failedPage := get(t, broken, "/")
	if failedPage.Code != http.StatusOK || !strings.Contains(failedPage.Body.String(), "Calendar unavailable") {
		t.Fatalf("status=%d body=%s", failedPage.Code, failedPage.Body.String())
	}
	if strings.Contains(failedPage.Body.String(), secret) {
		t.Fatal("page leaked the calendar URL")
	}
	failedAPI := get(t, broken, "/api/flights")
	if failedAPI.Code != http.StatusServiceUnavailable {
		t.Fatalf("api status=%d", failedAPI.Code)
	}
	if strings.Contains(failedAPI.Body.String(), secret) || !strings.Contains(failedAPI.Body.String(), "calendar unavailable") {
		t.Fatalf("api=%s", failedAPI.Body.String())
	}
}

func TestPublicCalendarMessages(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	tests := []struct {
		name   string
		events []ics.Event
		err    error
		phrase string
	}{
		{
			name:   "not public",
			err:    &calendar.Notice{Text: calendar.PublicAccessMessage},
			phrase: "Make available to public",
		},
		{
			name: "free busy only",
			events: []ics.Event{
				{UID: "a", Summary: "Busy"},
				{UID: "b", Summary: "busy"},
			},
			phrase: "titled Busy",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
				return tt.events, tt.err
			})
			page := get(t, handler, "/")
			if !strings.Contains(page.Body.String(), tt.phrase) || !strings.Contains(page.Body.String(), "See all event details") {
				t.Fatalf("page=%s", page.Body.String())
			}
			if strings.Contains(page.Body.String(), "No upcoming flights") {
				t.Fatal("busy or private calendar looked like an empty roster")
			}
			api := get(t, handler, "/api/flights")
			if api.Code != http.StatusServiceUnavailable {
				t.Fatalf("status=%d", api.Code)
			}
			if !strings.Contains(api.Body.String(), tt.phrase) || !strings.Contains(api.Body.String(), "secret iCal") {
				t.Fatalf("api=%s", api.Body.String())
			}
		})
	}
}

func TestPairingViews(t *testing.T) {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.December, 2, 15, 0, 0, 0, loc)
	events, err := calendar.ParseDemo(now)
	if err != nil {
		t.Fatal(err)
	}
	const secret = "super-secret-token"
	handler := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return events, nil
	})

	cal := get(t, handler, "/calendar")
	if cal.Code != http.StatusOK {
		t.Fatalf("calendar status=%d", cal.Code)
	}
	body := cal.Body.String()
	for _, want := range []string{
		"Avery · Month",
		"<strong>YUL</strong>",
		">Next<",
		"Timeline",
		"is-active",
		"YUL–MIA–YUL",
		"YUL–CUN–YUL",
		"YUL–YYZ–LAX–YUL",
		"YUL–FLL–YUL",
		"YUL–MCO",
		"Delayed",
		"Open",
		">Mon<",
		"Dec 2026",
		"min-height: 48px",
		"flex: 0 0 auto",
		"font-size: var(--text-key)",
		"touch-action: pan-y",
		"--text-floor: 20px",
		"gc-2-3",
		"gc-6-7",
		"gc-4-8",
		"gc-3-5",
		"lane-0",
		`class="days"`,
		"data-today",
		"Previous month",
		"Next month",
		"data-swipe",
		"month=2026-11",
		"month=2027-01",
		"60000",
		`href="/"`,
		`href="/timeline"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("calendar missing %q", want)
		}
	}
	for _, absent := range []string{"Dentist", "Layover Los Angeles", "YUL-BOS", secret, `http-equiv="refresh"`, "is-with-sheet", "nth-child(n+4)", "max-height: 640px", "--wails-draggable"} {
		if strings.Contains(body, absent) {
			t.Errorf("calendar should not contain %q", absent)
		}
	}

	selected := get(t, handler, "/calendar?month=2026-12&pairing=demo-yyz@example.com")
	if selected.Code != http.StatusOK {
		t.Fatalf("selected status=%d", selected.Code)
	}
	sheet := selected.Body.String()
	for _, want := range []string{
		"YUL → YYZ → LAX → YUL",
		"layover in Toronto, 2 nights in Los Angeles",
		"Delayed 45m",
		"412", "791", "780",
		"08:10", "09:25", "11:50", "17:15", "19:40", "00:55&#43;1",
		`class="overlay"`,
		`data-overlay`,
		`role="dialog"`,
		`aria-modal="true"`,
		"aria-label=\"Close\"",
		"Escape",
		`type="button"`,
		`data-scroll-up`,
		`data-scroll-down`,
		`aria-label="Scroll pairing up"`,
		`aria-label="Scroll pairing down"`,
		`class="view-sheet"`,
		"2 nights",
		"Los Angeles",
		"Home",
	} {
		if !strings.Contains(sheet, want) {
			t.Errorf("sheet missing %q", want)
		}
	}
	if strings.Contains(sheet, `class="cal"`) {
		t.Error("selected calendar should replace the month grid with the overlay")
	}
	for _, absent := range []string{`class="overlay"`, `role="dialog"`, `class="scroll-btn"`, "Scroll pairing"} {
		if strings.Contains(body, absent) {
			t.Errorf("plain calendar should not contain %q", absent)
		}
	}

	bogus := get(t, handler, "/calendar?month=nope")
	if !strings.Contains(bogus.Body.String(), "Dec 2026") {
		t.Fatal("bad month did not fall back to the current month")
	}

	line := get(t, handler, "/timeline")
	if line.Code != http.StatusOK {
		t.Fatalf("timeline status=%d", line.Code)
	}
	track := line.Body.String()
	for _, want := range []string{
		"Avery · Timeline",
		"is-stacked",
		"1-day turn",
		"overnight layover",
		"Landed",
		"On time",
		"Delayed",
		"Open",
		"YUL → MIA → YUL",
		"TS 1885",
		"2 nights",
		"1 night",
		"330",
		"is-active",
		"60000",
	} {
		if !strings.Contains(track, want) {
			t.Errorf("timeline missing %q", want)
		}
	}
	if strings.Contains(track, "Dentist") || strings.Contains(track, "440") {
		t.Fatal("timeline showed a non-flight or a trip outside the month")
	}

	open := get(t, handler, "/timeline?pairing=demo-yyz@example.com")
	expanded := open.Body.String()
	for _, want := range []string{
		"Earlier",
		"Later",
		"landed",
		"YUL → MIA → YUL",
		"YUL → FLL → YUL",
		"Delayed 45m",
		"412",
		"layover in Toronto, 2 nights in Los Angeles",
	} {
		if !strings.Contains(expanded, want) {
			t.Errorf("expanded timeline missing %q", want)
		}
	}

	other := web.New("Avery", "yyz", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return []ics.Event{
			{UID: "a", Summary: "YYZ-YUL 10", Start: now.Add(24 * time.Hour), End: now.Add(30 * time.Hour)},
			{UID: "b", Summary: "YUL-YYZ 11", Start: now.Add(48 * time.Hour), End: now.Add(54 * time.Hour)},
		}, nil
	})
	home := get(t, other, "/timeline")
	if !strings.Contains(home.Body.String(), "<strong>YYZ</strong>") || !strings.Contains(home.Body.String(), "YYZ → YUL → YYZ") {
		t.Fatalf("home body=%s", home.Body.String())
	}

	broken := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return nil, errors.New("fetch https://calendar.google.com/calendar/ical/" + secret + "/basic.ics failed")
	})
	failed := get(t, broken, "/calendar")
	if failed.Code != http.StatusOK || strings.Contains(failed.Body.String(), secret) || !strings.Contains(failed.Body.String(), "Calendar unavailable") {
		t.Fatalf("failed calendar status=%d", failed.Code)
	}

	root := get(t, handler, "/")
	rootBody := root.Body.String()
	if !strings.Contains(rootBody, "<strong>YUL</strong>") || !strings.Contains(rootBody, `href="/calendar"`) || !strings.Contains(rootBody, `href="/timeline"`) {
		t.Fatal("next-flights header is missing the home chip or the view links")
	}
	if strings.Contains(rootBody, "data-swipe") {
		t.Fatal("the default view should stay on its own refresh")
	}
}

func TestTimelineScrollButtons(t *testing.T) {
	loc, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.December, 2, 15, 0, 0, 0, loc)
	events, err := calendar.ParseDemo(now)
	if err != nil {
		t.Fatal(err)
	}
	handler := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return events, nil
	})

	timeline := get(t, handler, "/timeline").Body.String()
	for _, want := range []string{
		`type="button"`,
		`aria-label="Scroll timeline up"`,
		`aria-label="Scroll timeline down"`,
		`data-scroll-up`,
		`data-scroll-down`,
	} {
		if !strings.Contains(timeline, want) {
			t.Errorf("timeline missing %q", want)
		}
	}

	for _, path := range []string{"/", "/calendar"} {
		body := get(t, handler, path).Body.String()
		if strings.Contains(body, "Scroll timeline up") || strings.Contains(body, "Scroll timeline down") {
			t.Errorf("%s showed timeline scroll buttons", path)
		}
	}

	empty := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return nil, nil
	})
	emptyBody := get(t, empty, "/timeline").Body.String()
	if !strings.Contains(emptyBody, `aria-label="Scroll timeline up"`) || !strings.Contains(emptyBody, `aria-label="Scroll timeline down"`) {
		t.Fatal("empty timeline hid the scroll buttons")
	}
}

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func TestSettingsTab(t *testing.T) {
	now := time.Date(2026, time.December, 2, 15, 0, 0, 0, time.UTC)
	load := func(context.Context) ([]ics.Event, error) { return nil, nil }
	handler := web.New("Avery", "YUL", func() time.Time { return now }, load)

	for _, path := range []string{"/", "/calendar", "/timeline"} {
		body := get(t, handler, path).Body.String()
		if !strings.Contains(body, `href="/settings"`) {
			t.Errorf("%s has no Settings tab", path)
		}
	}

	rec := get(t, handler, "/settings")
	body := rec.Body.String()
	if rec.Code != http.StatusOK || !strings.Contains(body, "· Settings</title>") {
		t.Fatalf("settings status=%d", rec.Code)
	}
	if !strings.Contains(body, `href="/settings" aria-current="page"`) {
		t.Error("Settings tab is not marked active on its own page")
	}
	if !strings.Contains(body, "YUL") {
		t.Error("settings does not show the home airport")
	}
	if strings.Contains(body, "Exit app") || strings.Contains(body, "/settings/exit") {
		t.Error("server build offered an exit button")
	}
	if !strings.Contains(body, "60000") || !strings.Contains(body, `location.assign("/")`) {
		t.Error("settings does not return to Next flights when idle")
	}
	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/settings/exit", nil))
	if post.Code == http.StatusOK || post.Code == http.StatusSeeOther {
		t.Fatalf("server build accepted exit: %d", post.Code)
	}
}

func TestSettingsExitInDesktopMode(t *testing.T) {
	now := time.Date(2026, time.December, 2, 15, 0, 0, 0, time.UTC)
	load := func(context.Context) ([]ics.Event, error) { return nil, nil }
	exits := 0
	handler := web.New("Avery", "YUL", func() time.Time { return now }, load, web.WithExit(func() { exits++ }))

	body := get(t, handler, "/settings").Body.String()
	if !strings.Contains(body, "Exit app") || !strings.Contains(body, `href="/settings?confirm=exit"`) {
		t.Fatal("desktop settings has no Exit app button")
	}
	if strings.Contains(body, `action="/settings/exit"`) {
		t.Fatal("exit runs without a confirm step")
	}

	confirm := get(t, handler, "/settings?confirm=exit").Body.String()
	for _, want := range []string{`method="post"`, `action="/settings/exit"`, `href="/settings"`} {
		if !strings.Contains(confirm, want) {
			t.Errorf("confirm step missing %q", want)
		}
	}

	if rec := get(t, handler, "/settings/exit"); rec.Code == http.StatusOK || exits != 0 {
		t.Fatalf("GET exit status=%d exits=%d", rec.Code, exits)
	}
	post := httptest.NewRecorder()
	handler.ServeHTTP(post, httptest.NewRequest(http.MethodPost, "/settings/exit", nil))
	if post.Code != http.StatusOK || exits != 1 {
		t.Fatalf("POST exit status=%d exits=%d", post.Code, exits)
	}
}

func TestNavigationRail(t *testing.T) {
	now := time.Date(2026, time.December, 2, 15, 0, 0, 0, time.UTC)
	handler := web.New("Avery", "YUL", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
		return calendar.ParseDemo(now)
	}, web.WithExit(func() {}))

	for _, c := range []struct{ path, current string }{
		{"/", `href="/"`},
		{"/calendar?month=2026-12", `href="/calendar?month=2026-12"`},
		{"/timeline", `href="/timeline"`},
		{"/settings", `href="/settings"`},
	} {
		body := get(t, handler, c.path).Body.String()
		if strings.Count(body, `<nav class="rail"`) != 1 {
			t.Errorf("%s: want one navigation rail", c.path)
			continue
		}
		if strings.Contains(body, `<header class="top">`) {
			t.Errorf("%s still draws the top bar", c.path)
		}
		if !strings.Contains(body, "body { padding-left: var(--rail); }") || !strings.Contains(body, "--rail: 104px") || strings.Contains(body, "ZgotmplZ") {
			t.Errorf("%s rail styles did not render", c.path)
		}
		start := strings.Index(body, `<nav class="rail"`)
		rail := body[start : start+strings.Index(body[start:], "</nav>")]
		for _, want := range []string{`href="/"`, `href="/timeline"`, `href="/settings"`, "<strong>YUL</strong>", ">Next<", ">Month<", ">Timeline<", ">Settings<"} {
			if !strings.Contains(rail, want) {
				t.Errorf("%s rail missing %q", c.path, want)
			}
		}
		if strings.Count(rail, `aria-current="page"`) != 1 || !strings.Contains(rail, c.current+` aria-current="page"`) {
			t.Errorf("%s rail does not mark %s as current", c.path, c.current)
		}
		if strings.Contains(rail, "Previous month") {
			t.Errorf("%s rail holds the month arrows", c.path)
		}
	}

	month := get(t, handler, "/calendar?month=2026-12").Body.String()
	start := strings.Index(month, `class="month-head"`)
	if start < 0 {
		t.Fatal("month view has no month header")
	}
	head := month[start:]
	for _, want := range []string{"Dec 2026", `aria-label="Previous month"`, `aria-label="Next month"`, "month=2026-11", "month=2027-01"} {
		if !strings.Contains(head, want) {
			t.Errorf("month header missing %q", want)
		}
	}
}
