package calendar_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/samuel-poirier/flight-tracker/internal/calendar"
	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

func TestParseEmbedURL(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		ok      bool
		ids     []string
		wantErr string
	}{
		{
			name: "single src",
			in:   "https://calendar.google.com/calendar/embed?src=abc%40group.calendar.google.com&ctz=America%2FToronto",
			ok:   true,
			ids:  []string{"abc@group.calendar.google.com"},
		},
		{
			name: "gmail address",
			in:   "https://calendar.google.com/calendar/embed?src=person%40gmail.com",
			ok:   true,
			ids:  []string{"person@gmail.com"},
		},
		{
			name: "multiple src with other params",
			in:   "https://calendar.google.com/calendar/u/0/embed?src=one%40gmail.com&ctz=America/Toronto&src=two%40group.calendar.google.com&mode=WEEK",
			ok:   true,
			ids:  []string{"one@gmail.com", "two@group.calendar.google.com"},
		},
		{
			name: "encoded space in id",
			in:   "https://www.calendar.google.com/calendar/embed?src=team%20cal%40group.calendar.google.com",
			ok:   true,
			ids:  []string{"team cal@group.calendar.google.com"},
		},
		{
			name:    "embed without src",
			in:      "https://calendar.google.com/calendar/embed?ctz=America/Toronto",
			wantErr: "src",
		},
		{
			name:    "empty src",
			in:      "https://calendar.google.com/calendar/embed?src=",
			wantErr: "src",
		},
		{
			name: "secret ics url is not an embed",
			in:   "https://calendar.google.com/calendar/ical/abc%40gmail.com/private-token/basic.ics",
		},
		{
			name: "other host",
			in:   "https://example.com/calendar/embed?src=abc%40gmail.com",
		},
		{
			name: "not a url",
			in:   "not a url",
		},
		{
			name: "empty",
			in:   "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ids, ok, err := calendar.ParseEmbedURL(tt.in)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err=%v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if ok != tt.ok {
				t.Fatalf("ok=%v, want %v", ok, tt.ok)
			}
			if strings.Join(ids, "|") != strings.Join(tt.ids, "|") {
				t.Fatalf("ids=%v, want %v", ids, tt.ids)
			}
		})
	}
}

func TestPublicFeedURLEscapesIDs(t *testing.T) {
	tests := []struct {
		id   string
		want string
	}{
		{
			id:   "abc@group.calendar.google.com",
			want: "https://calendar.google.com/calendar/ical/abc%40group.calendar.google.com/public/basic.ics",
		},
		{
			id:   "person@gmail.com",
			want: "https://calendar.google.com/calendar/ical/person%40gmail.com/public/basic.ics",
		},
		{
			id:   "team cal@group.calendar.google.com",
			want: "https://calendar.google.com/calendar/ical/team%20cal%40group.calendar.google.com/public/basic.ics",
		},
	}
	for _, tt := range tests {
		if got := calendar.PublicFeedURL(tt.id); got != tt.want {
			t.Fatalf("PublicFeedURL(%q)=%s, want %s", tt.id, got, tt.want)
		}
	}
}

func TestEmbedFetch(t *testing.T) {
	const group = "abc@group.calendar.google.com"
	const gmail = "person@gmail.com"
	groupICS := vevent("shared@example.com", "YUL-CUN 1884") + vevent("only-group@example.com", "CUN-YUL 1885")
	gmailICS := vevent("shared@example.com", "YUL-FLL 200") + vevent("only-gmail@example.com", "Dentist")

	var paths []string
	mux := http.NewServeMux()
	mux.HandleFunc("/calendar/ical/", func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.RequestURI)
		switch {
		case r.URL.Path == feedPath(t, group):
			w.Header().Set("Content-Type", "text/calendar")
			_, _ = w.Write([]byte(groupICS))
		case r.URL.Path == feedPath(t, gmail):
			w.Header().Set("Content-Type", "text/calendar")
			_, _ = w.Write([]byte(gmailICS))
		case strings.Contains(r.URL.Path, "/not-public"):
			http.NotFound(w, r)
		case strings.Contains(r.URL.Path, "/html-page"):
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte("<!DOCTYPE html><html><body>sign in</body></html>"))
		case strings.Contains(r.URL.Path, "/wrong-body"):
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("this is not a calendar"))
		default:
			http.NotFound(w, r)
		}
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	client := rewriteClient(t, srv)

	t.Run("merge and dedupe", func(t *testing.T) {
		paths = nil
		raw := "https://calendar.google.com/calendar/embed?src=" + url.QueryEscape(group) + "&src=" + url.QueryEscape(gmail)
		events, err := calendar.Embed(raw, client)(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		wantPaths := feedRequestURI(t, group) + " " + feedRequestURI(t, gmail)
		if strings.Join(paths, " ") != wantPaths {
			t.Fatalf("paths=%v, want %s", paths, wantPaths)
		}
		got := map[string]string{}
		for _, ev := range events {
			if _, dup := got[ev.UID]; dup {
				t.Fatalf("duplicate uid %s", ev.UID)
			}
			got[ev.UID] = ev.Summary
		}
		if len(got) != 3 {
			t.Fatalf("events=%v", got)
		}
		if got["shared@example.com"] != "YUL-CUN 1884" {
			t.Fatalf("kept summary %q, want the first feed", got["shared@example.com"])
		}
		if got["only-group@example.com"] == "" || got["only-gmail@example.com"] == "" {
			t.Fatalf("missing unique events: %v", got)
		}
	})

	t.Run("one of several feeds fails the whole read", func(t *testing.T) {
		raw := "https://calendar.google.com/calendar/embed?src=" + url.QueryEscape(group) + "&src=not-public@group.calendar.google.com"
		events, err := calendar.Embed(raw, client)(context.Background())
		if err == nil || events != nil {
			t.Fatalf("events=%v err=%v, want a full failure", events, err)
		}
		assertPublicGuidance(t, err)
		if strings.Contains(err.Error(), "not-public") {
			t.Fatalf("error included the calendar id: %s", err)
		}
	})

	t.Run("404", func(t *testing.T) {
		raw := "https://calendar.google.com/calendar/embed?src=not-public@group.calendar.google.com"
		_, err := calendar.Embed(raw, client)(context.Background())
		assertPublicGuidance(t, err)
	})

	t.Run("html", func(t *testing.T) {
		raw := "https://calendar.google.com/calendar/embed?src=html-page@group.calendar.google.com"
		_, err := calendar.Embed(raw, client)(context.Background())
		assertPublicGuidance(t, err)
	})

	t.Run("wrong content", func(t *testing.T) {
		raw := "https://calendar.google.com/calendar/embed?src=wrong-body@group.calendar.google.com"
		_, err := calendar.Embed(raw, client)(context.Background())
		if err == nil || !strings.Contains(err.Error(), "not an iCalendar") {
			t.Fatalf("err=%v", err)
		}
		if !strings.Contains(err.Error(), "See all event details") || !strings.Contains(err.Error(), "secret iCal") {
			t.Fatalf("err=%v", err)
		}
	})
}

func TestBusyOnly(t *testing.T) {
	if calendar.BusyOnly(nil) {
		t.Fatal("empty calendar is not free/busy only")
	}
	busy := []ics.Event{{Summary: "Busy"}, {Summary: " busy "}}
	if !calendar.BusyOnly(busy) {
		t.Fatal("expected busy-only")
	}
	mixed := []ics.Event{{Summary: "Busy"}, {Summary: "YUL-CUN 1884"}}
	if calendar.BusyOnly(mixed) {
		t.Fatal("a real title is not busy-only")
	}
}

func assertPublicGuidance(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error")
	}
	var notice *calendar.Notice
	if !errors.As(err, &notice) {
		t.Fatalf("err=%T %v, want a notice", err, err)
	}
	for _, phrase := range []string{"Make available to public", "See all event details", "secret iCal"} {
		if !strings.Contains(err.Error(), phrase) {
			t.Fatalf("error missing %q: %s", phrase, err)
		}
	}
}

func feedPath(t *testing.T, id string) string {
	t.Helper()
	parsed, err := url.Parse(calendar.PublicFeedURL(id))
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Path
}

func feedRequestURI(t *testing.T, id string) string {
	t.Helper()
	parsed, err := url.Parse(calendar.PublicFeedURL(id))
	if err != nil {
		t.Fatal(err)
	}
	return parsed.RequestURI()
}

func vevent(uid, summary string) string {
	return "BEGIN:VCALENDAR\nBEGIN:VEVENT\nUID:" + uid + "\nSUMMARY:" + summary + "\nDTSTART:20260615T140000Z\nDTEND:20260615T180000Z\nEND:VEVENT\nEND:VCALENDAR\n"
}

func rewriteClient(t *testing.T, srv *httptest.Server) *http.Client {
	t.Helper()
	base, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	client := srv.Client()
	baseTransport := client.Transport
	client.Transport = roundTrip(func(req *http.Request) (*http.Response, error) {
		clone := req.Clone(req.Context())
		u := *clone.URL
		u.Scheme = base.Scheme
		u.Host = base.Host
		clone.URL = &u
		rt := baseTransport
		if rt == nil {
			rt = http.DefaultTransport
		}
		return rt.RoundTrip(clone)
	})
	return client
}

type roundTrip func(*http.Request) (*http.Response, error)

func (r roundTrip) RoundTrip(req *http.Request) (*http.Response, error) {
	return r(req)
}
