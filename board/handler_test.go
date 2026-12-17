package board_test

import (
	"errors"
	"flag"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/board"
)

func TestNewHandlerServesDemoWithoutListening(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	handler, err := board.NewHandler([]string{"--demo", "--name", "Avery"}, func(string) string { return "" }, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}

	health := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthRec := httptest.NewRecorder()
	handler.ServeHTTP(healthRec, health)
	if healthRec.Code != http.StatusOK || healthRec.Body.String() != "ok\n" {
		t.Fatalf("health=%d %q", healthRec.Code, healthRec.Body.String())
	}

	page := httptest.NewRequest(http.MethodGet, "/", nil)
	pageRec := httptest.NewRecorder()
	handler.ServeHTTP(pageRec, page)
	if pageRec.Code != http.StatusOK {
		t.Fatalf("status=%d", pageRec.Code)
	}
	body := pageRec.Body.String()
	for _, want := range []string{"Avery", "Upcoming", "Montreal"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}

	calendar := httptest.NewRequest(http.MethodGet, "/calendar", nil)
	calendarRec := httptest.NewRecorder()
	handler.ServeHTTP(calendarRec, calendar)
	if calendarRec.Code != http.StatusOK || !strings.Contains(calendarRec.Body.String(), "Avery") {
		t.Fatalf("calendar=%d", calendarRec.Code)
	}
}

func TestNewHandlerRequiresASource(t *testing.T) {
	_, err := board.NewHandler(nil, func(string) string { return "" }, time.Now)
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestNewHandlerHelp(t *testing.T) {
	_, err := board.NewHandler([]string{"-h"}, func(string) string { return "" }, time.Now)
	if !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("err=%v", err)
	}
}

func TestNewHandlerHidesTheCalendarURL(t *testing.T) {
	const secret = "super-secret-token"
	_, err := board.NewHandler(
		[]string{"--ics-url", "http://example.com/" + secret + "/basic.ics"},
		func(string) string { return "" },
		time.Now,
	)
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("err=%v", err)
	}
}
