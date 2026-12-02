package calendar_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/calendar"
	"github.com/samuel-poirier/flight-tracker/internal/flight"
	"github.com/samuel-poirier/flight-tracker/internal/ics"
	"github.com/samuel-poirier/flight-tracker/internal/pairing"
)

func TestAllowedURLHidesTheSecret(t *testing.T) {
	secret := "super-secret-token"
	err := calendar.AllowedURL("http://example.com/calendar/ical/" + secret + "/basic.ics")
	if err == nil {
		t.Fatal("expected http URL to be rejected")
	}
	if strings.Contains(err.Error(), secret) {
		t.Fatalf("error leaked the secret: %s", err)
	}
	if err := calendar.AllowedURL("https://calendar.google.com/calendar/ical/" + secret + "/basic.ics"); err != nil {
		t.Fatal(err)
	}
	if err := calendar.AllowedURL("http://127.0.0.1:9/calendar"); err != nil {
		t.Fatal(err)
	}
	if err := calendar.AllowedURL("not a url"); err == nil {
		t.Fatal("expected invalid URL")
	}
}

func TestURLFetch(t *testing.T) {
	const secret = "super-secret-token"
	const body = "BEGIN:VCALENDAR\r\nBEGIN:VEVENT\r\nUID:u@example.com\r\nSUMMARY:YUL-CUN 1884\r\nDTSTART:20260615T140000Z\r\nDTEND:20260615T180000Z\r\nEND:VEVENT\r\nEND:VCALENDAR\r\n"

	ok := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "flight-tracker" {
			t.Errorf("user agent=%q", r.Header.Get("User-Agent"))
		}
		if !strings.Contains(r.URL.Path, secret) {
			t.Errorf("path=%s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/calendar")
		_, _ = w.Write([]byte(body))
	}))
	defer ok.Close()

	events, err := calendar.URL(ok.URL+"/"+secret+"/basic.ics", ok.Client())(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Summary != "YUL-CUN 1884" {
		t.Fatalf("events=%+v", events)
	}

	status := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, secret, http.StatusInternalServerError)
	}))
	defer status.Close()
	_, err = calendar.URL(status.URL+"/"+secret+"/basic.ics", status.Client())(context.Background())
	if err == nil || strings.Contains(err.Error(), secret) || !strings.Contains(err.Error(), "500") {
		t.Fatalf("err=%v", err)
	}

	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://example.com/"+secret, http.StatusFound)
	}))
	defer redirect.Close()
	_, err = calendar.URL(redirect.URL+"/"+secret+"/basic.ics", redirect.Client())(context.Background())
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("redirect err=%v", err)
	}
}

func TestFileReadOmitsThePath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "calendar.ics")
	body := "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:f@example.com\nSUMMARY:YUL-CUN 1884\nDTSTART:20260615T140000Z\nDTEND:20260615T180000Z\nEND:VEVENT\nEND:VCALENDAR\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	events, err := calendar.File(path)(context.Background())
	if err != nil || len(events) != 1 {
		t.Fatalf("events=%v err=%v", events, err)
	}
	missing := filepath.Join(dir, "missing-secret-name.ics")
	_, err = calendar.File(missing)(context.Background())
	if err == nil || strings.Contains(err.Error(), "missing-secret-name") {
		t.Fatalf("err=%v", err)
	}
}

func TestCacheRefreshesAndKeepsStale(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	calls := 0
	fail := false
	cache := calendar.NewCache(func(context.Context) ([]ics.Event, error) {
		calls++
		if fail {
			return nil, errors.New("calendar fetch failed")
		}
		return []ics.Event{{UID: "n", Summary: "YUL-CUN 1884"}}, nil
	}, time.Minute, func() time.Time { return now })

	if _, err := cache.Events(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Events(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("calls=%d, want 1 within ttl", calls)
	}

	now = now.Add(2 * time.Minute)
	fail = true
	got, err := cache.Events(context.Background())
	if err != nil || len(got) != 1 || got[0].Summary != "YUL-CUN 1884" {
		t.Fatalf("stale=%v err=%v", got, err)
	}
	if _, err := cache.Events(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 3 {
		t.Fatalf("calls=%d, want a retry after a failed refresh", calls)
	}
}

func TestCacheFirstFailure(t *testing.T) {
	cache := calendar.NewCache(func(context.Context) ([]ics.Event, error) {
		return nil, errors.New("calendar fetch failed")
	}, time.Minute, time.Now)
	_, err := cache.Events(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCacheConcurrent(t *testing.T) {
	cache := calendar.NewCache(func(context.Context) ([]ics.Event, error) {
		time.Sleep(time.Millisecond)
		return []ics.Event{{Summary: "YUL-CUN 1884"}}, nil
	}, time.Minute, time.Now)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			events, err := cache.Events(context.Background())
			if err != nil || len(events) != 1 {
				t.Errorf("events=%v err=%v", events, err)
			}
		}()
	}
	wg.Wait()
}

func TestDemoDropsNonFlights(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
	events, err := calendar.ParseDemo(now)
	if err != nil {
		t.Fatal(err)
	}
	got := flight.Select(now, demoInputs(events))
	if len(got) != 2 {
		t.Fatalf("len=%d, want 2", len(got))
	}
	// Mid-month, the Miami and Cancún turns have landed. The next two are the Fort Lauderdale overnight.
	if got[0].Designator != "200" || got[0].InAir || got[0].Origin != "YUL" || got[0].Destination != "FLL" {
		t.Fatalf("first=%+v", got[0])
	}
	if got[1].Designator != "201" || got[1].InAir || got[1].Origin != "FLL" {
		t.Fatalf("second=%+v", got[1])
	}
	var layover bool
	for _, ev := range events {
		if ev.Summary == "Layover Los Angeles" {
			layover = true
			if !ev.AllDay {
				t.Fatal("layover should be all-day")
			}
		}
	}
	if !layover {
		t.Fatal("missing all-day layover")
	}
}

func TestDemoPairings(t *testing.T) {
	now := time.Date(2026, time.December, 2, 15, 0, 0, 0, flight.Toronto())
	events, err := calendar.ParseDemo(now)
	if err != nil {
		t.Fatal(err)
	}
	groups := pairing.Group("YUL", flight.FromEvents(demoInputs(events)))
	wantRoutes := []string{
		"YUL–MIA–YUL",
		"YUL–CUN–YUL",
		"YUL–YYZ–LAX–YUL",
		"YUL–FLL–YUL",
		"YUL–MCO",
		"YUL–YOW–YUL",
	}
	if len(groups) != len(wantRoutes) {
		t.Fatalf("routes=%v", demoRoutes(groups))
	}
	for i, route := range wantRoutes {
		if pairing.RouteDash(groups[i]) != route {
			t.Fatalf("route %d=%s, want %s", i, pairing.RouteDash(groups[i]), route)
		}
	}
	if groups[2].Legs[2].Delay != 45*time.Minute {
		t.Fatalf("delay=%s", groups[2].Legs[2].Delay)
	}
	if groups[3].Gaps[0].Track() != "1 night" {
		t.Fatalf("overnight=%s", groups[3].Gaps[0].Track())
	}
	if !groups[4].Open || !groups[4].StartedAtHome {
		t.Fatalf("open=%+v", groups[4])
	}
	wantState := []pairing.State{pairing.StateLanded, pairing.StateOnTime, pairing.StateDelayed, pairing.StateOnTime, pairing.StateOpen, pairing.StateOnTime}
	for i, state := range wantState {
		if got := groups[i].State(now); got != state {
			t.Fatalf("state %d=%s, want %s", i, got, state)
		}
	}
	next := flight.Select(now, demoInputs(events))
	if len(next) != 2 || next[0].Designator != "1884" || next[0].InAir || next[1].Designator != "TS 1885" {
		t.Fatalf("next=%+v", next)
	}
}

func demoInputs(events []ics.Event) []flight.Event {
	inputs := make([]flight.Event, len(events))
	for i, ev := range events {
		inputs[i] = flight.Event{
			Summary:     ev.Summary,
			Description: ev.Description,
			Start:       ev.Start,
			End:         ev.End,
			AllDay:      ev.AllDay,
			Cancelled:   ev.Cancelled,
			UID:         ev.UID,
		}
	}
	return inputs
}

func demoRoutes(groups []pairing.Pairing) []string {
	out := make([]string, len(groups))
	for i, group := range groups {
		out[i] = pairing.RouteDash(group)
	}
	return out
}
