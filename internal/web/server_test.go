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

	handler := web.New("Avery", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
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
		"min-width: 900px",
		`http-equiv="refresh"`,
		"setInterval",
		"noindex",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page missing %q", want)
		}
	}
	for _, absent := range []string{"Dentist", "Layover", "FLL", "Caroline", secret} {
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
	empty := web.New("Avery", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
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

	broken := web.New("Avery", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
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
			handler := web.New("Avery", func() time.Time { return now }, func(context.Context) ([]ics.Event, error) {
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

func get(t *testing.T, handler http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
