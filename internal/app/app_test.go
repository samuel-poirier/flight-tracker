package app_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/app"
	"github.com/samuel-poirier/flight-tracker/internal/config"
)

func TestDemoBoard(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	handler, err := app.Handler(config.Config{
		Kind:     config.SourceDemo,
		CacheTTL: time.Minute,
		Addr:     ":8080",
		Name:     "Avery",
	}, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	body := rec.Body.String()
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d", rec.Code)
	}
	for _, want := range []string{"Avery", "200", "201", "Upcoming", "Montreal", "Fort Lauderdale"} {
		if !strings.Contains(body, want) {
			t.Errorf("missing %q", want)
		}
	}
	for _, absent := range []string{"Dentist", "Layover", "MIA", "1884", "Caroline"} {
		if strings.Contains(body, absent) {
			t.Errorf("showed %q", absent)
		}
	}

	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("second status=%d", rec.Code)
	}
}

func TestRejectsInsecureCalendarAtStartup(t *testing.T) {
	_, err := app.Handler(config.Config{
		Kind:     config.SourceURL,
		ICSURL:   "http://example.com/super-secret-token/basic.ics",
		CacheTTL: time.Minute,
	}, time.Now)
	if err == nil || strings.Contains(err.Error(), "super-secret-token") {
		t.Fatalf("err=%v", err)
	}
}
