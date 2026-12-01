package googleauth_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/googleauth"
	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

func TestAuthorizationURLUsesPKCE(t *testing.T) {
	sess := newSession(t, "http://example.test/token", "http://example.test/calendar/v3")
	link, err := sess.AuthorizationURL()
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	q := parsed.Query()
	for key, want := range map[string]string{
		"client_id":             "test-client-id",
		"redirect_uri":          "http://127.0.0.1:1",
		"response_type":         "code",
		"scope":                 "https://www.googleapis.com/auth/calendar.readonly",
		"access_type":           "offline",
		"prompt":                "consent",
		"code_challenge_method": "S256",
	} {
		if q.Get(key) != want {
			t.Fatalf("%s=%q, want %q", key, q.Get(key), want)
		}
	}
	if q.Get("state") == "" || q.Get("code_challenge") == "" {
		t.Fatalf("missing state or challenge: %s", link)
	}
	if strings.Contains(link, "test-client-secret") {
		t.Fatal("auth URL contains the client secret")
	}
}

func TestPasteAndRefresh(t *testing.T) {
	var (
		tokenCalls int
		lastForm   url.Values
		pages      int
	)
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		tokenCalls++
		body, _ := io.ReadAll(r.Body)
		lastForm, _ = url.ParseQuery(string(body))
		if lastForm.Get("refresh_token") == "revoked-refresh" || lastForm.Get("code") == "revoked-code" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": "invalid_grant"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access-" + lastForm.Get("grant_type"),
			"refresh_token": "refresh-1",
			"expires_in":    3600,
		})
	})
	mux.HandleFunc("/calendar/v3/calendars/", func(w http.ResponseWriter, r *http.Request) {
		pages++
		if r.Header.Get("Authorization") != "Bearer access-refresh_token" && r.Header.Get("Authorization") != "Bearer access-authorization_code" {
			t.Errorf("authorization=%q", r.Header.Get("Authorization"))
		}
		q := r.URL.Query()
		if q.Get("pageToken") == "" {
			if q.Get("singleEvents") != "true" || q.Get("orderBy") != "startTime" || q.Get("maxResults") != "250" {
				t.Errorf("query=%s", r.URL.RawQuery)
			}
			min, err := time.Parse(time.RFC3339, q.Get("timeMin"))
			if err != nil {
				t.Fatal(err)
			}
			now := fixedNow()
			if !min.Equal(now.Add(-48 * time.Hour)) {
				t.Errorf("timeMin=%s, want 48h before now", min)
			}
			if !strings.Contains(r.URL.RequestURI(), "team%40group.calendar.google.com") {
				t.Errorf("path=%s", r.URL.RequestURI())
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"nextPageToken": "page-2",
				"items": []map[string]any{
					{
						"id":      "timed",
						"summary": "YUL-CUN 1884",
						"status":  "confirmed",
						"start":   map[string]string{"dateTime": "2026-06-15T10:00:00-04:00", "timeZone": "America/Toronto"},
						"end":     map[string]string{"dateTime": "2026-06-15T15:00:00-04:00", "timeZone": "America/Toronto"},
					},
				},
			})
			return
		}
		if q.Get("pageToken") != "page-2" {
			t.Errorf("pageToken=%q", q.Get("pageToken"))
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"items": []map[string]any{
				{
					"id":      "all-day",
					"summary": "Layover",
					"start":   map[string]string{"date": "2026-06-15"},
					"end":     map[string]string{"date": "2026-06-16"},
				},
				{
					"id":      "cancelled",
					"summary": "YUL-CUN 9",
					"status":  "cancelled",
					"start":   map[string]string{"dateTime": "2026-06-16T10:00:00Z"},
					"end":     map[string]string{"dateTime": "2026-06-16T12:00:00Z"},
				},
			},
		})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	sess := newSession(t, srv.URL+"/token", srv.URL+"/calendar/v3")
	link, err := sess.AuthorizationURL()
	if err != nil {
		t.Fatal(err)
	}
	state := mustQuery(t, link, "state")
	if err := sess.Complete(context.Background(), "http://127.0.0.1:1/?code=good-code&state=wrong"); err == nil {
		t.Fatal("state mismatch should fail")
	}
	if tokenCalls != 0 {
		t.Fatalf("token calls=%d, want 0 on state mismatch", tokenCalls)
	}

	pasted := "http://127.0.0.1:1/?state=" + url.QueryEscape(state) + "&code=good-code"
	if err := sess.Complete(context.Background(), pasted); err != nil {
		t.Fatal(err)
	}
	if lastForm.Get("grant_type") != "authorization_code" || lastForm.Get("code") != "good-code" {
		t.Fatalf("form=%v", lastForm)
	}
	if lastForm.Get("code_verifier") == "" || lastForm.Get("client_secret") != "test-client-secret" {
		t.Fatalf("form missing verifier or secret marker")
	}
	sum := sha256.Sum256([]byte(lastForm.Get("code_verifier")))
	wantChallenge := base64.RawURLEncoding.EncodeToString(sum[:])
	if mustQuery(t, link, "code_challenge") != wantChallenge {
		t.Fatal("PKCE challenge does not match the verifier")
	}
	info, err := os.Stat(sessPath(t, sess))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("token mode=%o, want 0600", info.Mode().Perm())
	}
	dirInfo, err := os.Stat(filepath.Dir(sessPath(t, sess)))
	if err != nil {
		t.Fatal(err)
	}
	if dirInfo.Mode().Perm() != 0o700 {
		t.Fatalf("dir mode=%o, want 0700", dirInfo.Mode().Perm())
	}

	events, err := sess.Events(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if pages != 2 {
		t.Fatalf("pages=%d, want the first list to follow nextPageToken", pages)
	}
	byID := map[string]ics.Event{}
	for _, ev := range events {
		byID[ev.UID] = ev
	}
	timed := byID["timed"]
	if timed.AllDay || timed.Summary != "YUL-CUN 1884" {
		t.Fatalf("timed=%+v", timed)
	}
	wantStart := time.Date(2026, time.June, 15, 14, 0, 0, 0, time.UTC)
	if !timed.Start.Equal(wantStart) {
		t.Fatalf("start=%s, want %s", timed.Start, wantStart)
	}
	if !byID["all-day"].AllDay {
		t.Fatal("all-day event was not flagged")
	}
	if !byID["cancelled"].Cancelled {
		t.Fatal("cancelled event was not flagged")
	}

	tokenCallsAfterList := tokenCalls
	if _, err := sess.Events(context.Background()); err != nil {
		t.Fatal(err)
	}
	if tokenCalls != tokenCallsAfterList {
		t.Fatal("access token was refreshed before it expired")
	}
}

func TestBareCodeAndInvalidGrant(t *testing.T) {
	var grant string
	mux := http.NewServeMux()
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		form, _ := url.ParseQuery(string(body))
		grant = form.Get("grant_type")
		if form.Get("refresh_token") == "refresh-1" {
			w.WriteHeader(http.StatusBadRequest)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error":             "invalid_grant",
				"error_description": "expired " + form.Get("client_secret"),
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access",
			"refresh_token": "refresh-1",
			"expires_in":    3600,
		})
	})
	mux.HandleFunc("/calendar/v3/calendars/", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []any{}})
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	now := fixedNow()
	sess := newSession(t, srv.URL+"/token", srv.URL+"/calendar/v3")
	sess.Now = func() time.Time { return now }
	if _, err := sess.AuthorizationURL(); err != nil {
		t.Fatal(err)
	}
	if err := sess.Complete(context.Background(), "bare-code"); err != nil {
		t.Fatal(err)
	}
	if grant != "authorization_code" {
		t.Fatalf("grant=%s", grant)
	}
	if _, err := sess.Events(context.Background()); err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour)
	_, err := sess.Events(context.Background())
	var sign *googleauth.SignInError
	if err == nil || !errorIsSignIn(err, &sign) {
		t.Fatalf("err=%v, want sign-in", err)
	}
	if strings.Contains(err.Error(), "test-client-secret") || strings.Contains(err.Error(), "bare-code") {
		t.Fatalf("error leaked a secret: %s", err)
	}
	if !sess.NeedsSignIn() {
		t.Fatal("still signed in after invalid_grant")
	}
	if _, statErr := os.Stat(sessPath(t, sess)); !os.IsNotExist(statErr) {
		t.Fatalf("token file still present: %v", statErr)
	}
}

func TestSignInPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"access_token":  "access",
			"refresh_token": "refresh-1",
			"expires_in":    3600,
		})
	}))
	defer srv.Close()
	sess := newSession(t, srv.URL, srv.URL)
	board := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("board"))
	})
	handler := googleauth.Routes(sess, board)
	page := get(t, handler, "/")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "address bar") {
		t.Fatalf("page=%d %s", page.Code, page.Body.String())
	}
	if strings.Contains(page.Body.String(), "test-client-secret") {
		t.Fatal("page contains the client secret")
	}
	link := attr(t, page.Body.String(), `href="`)
	state := mustQuery(t, link, "state")
	form := url.Values{"callback": {"http://127.0.0.1:1/?code=from-phone&state=" + state}}
	req := httptest.NewRequest(http.MethodPost, "/auth/google", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusSeeOther {
		t.Fatalf("post=%d %s", rec.Code, rec.Body.String())
	}
	again := get(t, handler, "/")
	if again.Body.String() != "board" {
		t.Fatalf("after sign-in body=%s", again.Body.String())
	}
}

func newSession(t *testing.T, tokenURL, api string) *googleauth.Session {
	t.Helper()
	dir := t.TempDir()
	return &googleauth.Session{
		ClientID:     "test-client-id",
		ClientSecret: "test-client-secret",
		RedirectURI:  "http://127.0.0.1:1",
		CalendarID:   "team@group.calendar.google.com",
		TokenPath:    filepath.Join(dir, "google-token.json"),
		TokenURL:     tokenURL,
		APIBase:      api,
		Now:          fixedNow,
	}
}

func sessPath(t *testing.T, s *googleauth.Session) string {
	t.Helper()
	return s.TokenPath
}

func fixedNow() time.Time {
	return time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)
}

func mustQuery(t *testing.T, raw, key string) string {
	t.Helper()
	parsed, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return parsed.Query().Get(key)
}

func errorIsSignIn(err error, target **googleauth.SignInError) bool {
	sign, ok := err.(*googleauth.SignInError)
	if !ok {
		return false
	}
	*target = sign
	return true
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func attr(t *testing.T, html, prefix string) string {
	t.Helper()
	i := strings.Index(html, prefix)
	if i < 0 {
		t.Fatalf("missing %s in %s", prefix, html)
	}
	rest := html[i+len(prefix):]
	j := strings.Index(rest, `"`)
	return strings.ReplaceAll(rest[:j], "&amp;", "&")
}
