package googleauth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

// Events lists calendar events, refreshing the access token when it is close to expiry.
// timeMin starts 48 hours ago so a flight that is already in the air is included.
func (s *Session) Events(ctx context.Context) ([]ics.Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	token, err := s.accessToken(ctx)
	if err != nil {
		return nil, err
	}
	now := s.now()
	var (
		page  string
		out   []ics.Event
		pages int
	)
	for {
		pages++
		if pages > 20 {
			break
		}
		batch, next, err := s.listPage(ctx, token, now, page)
		if err != nil {
			return nil, err
		}
		out = append(out, batch...)
		if next == "" || next == page {
			break
		}
		page = next
	}
	return out, nil
}

func (s *Session) listPage(ctx context.Context, token string, now time.Time, page string) ([]ics.Event, string, error) {
	base := s.APIBase
	if base == "" {
		base = defaultAPI
	}
	endpoint, err := url.Parse(strings.TrimRight(base, "/") + "/calendars/" + pathSegment(s.CalendarID) + "/events")
	if err != nil {
		return nil, "", err
	}
	q := endpoint.Query()
	q.Set("singleEvents", "true")
	q.Set("orderBy", "startTime")
	q.Set("timeMin", now.Add(-48*time.Hour).UTC().Format(time.RFC3339))
	q.Set("timeMax", now.Add(180*24*time.Hour).UTC().Format(time.RFC3339))
	q.Set("maxResults", "250")
	if page != "" {
		q.Set("pageToken", page)
	}
	endpoint.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, "", errors.New("the calendar request could not be created")
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := s.http().Do(req)
	if err != nil {
		return nil, "", errors.New("the calendar could not be reached")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20+1))
	if err != nil {
		return nil, "", errors.New("the calendar response could not be read")
	}
	if resp.StatusCode == http.StatusUnauthorized {
		var token tokenResponse
		_ = json.Unmarshal(body, &token)
		if token.Error == "invalid_grant" {
			s.forget()
			return nil, "", &SignInError{Text: "Google rejected the saved sign-in. Approve the link again."}
		}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, "", errors.New("the calendar responded with an error")
	}
	var listed listResponse
	if err := json.Unmarshal(body, &listed); err != nil {
		return nil, "", errors.New("the calendar response was not understood")
	}
	events := make([]ics.Event, 0, len(listed.Items))
	for _, item := range listed.Items {
		ev, ok := item.toICS()
		if ok {
			events = append(events, ev)
		}
	}
	return events, listed.NextPageToken, nil
}

func pathSegment(id string) string {
	if id == "" {
		id = "primary"
	}
	return strings.ReplaceAll(url.PathEscape(id), "@", "%40")
}

type listResponse struct {
	Items         []apiEvent `json:"items"`
	NextPageToken string     `json:"nextPageToken"`
}

type apiEvent struct {
	ID      string  `json:"id"`
	Status  string  `json:"status"`
	Summary string  `json:"summary"`
	Start   apiWhen `json:"start"`
	End     apiWhen `json:"end"`
}

type apiWhen struct {
	DateTime string `json:"dateTime"`
	Date     string `json:"date"`
	TimeZone string `json:"timeZone"`
}

func (e apiEvent) toICS() (ics.Event, bool) {
	start, allDay, ok := parseWhen(e.Start)
	if !ok {
		return ics.Event{}, false
	}
	end, endAll, ok := parseWhen(e.End)
	if !ok {
		return ics.Event{}, false
	}
	return ics.Event{
		UID:       e.ID,
		Summary:   e.Summary,
		Start:     start,
		End:       end,
		AllDay:    allDay || endAll,
		Cancelled: strings.EqualFold(e.Status, "cancelled"),
	}, true
}

func parseWhen(w apiWhen) (time.Time, bool, bool) {
	if w.Date != "" {
		loc := loadZone(w.TimeZone)
		t, err := time.ParseInLocation("2006-01-02", w.Date, loc)
		if err != nil {
			return time.Time{}, false, false
		}
		return t, true, true
	}
	if w.DateTime == "" {
		return time.Time{}, false, false
	}
	if t, err := time.Parse(time.RFC3339, w.DateTime); err == nil {
		return t, false, true
	}
	loc := loadZone(w.TimeZone)
	t, err := time.ParseInLocation("2006-01-02T15:04:05", w.DateTime, loc)
	if err != nil {
		return time.Time{}, false, false
	}
	return t, false, true
}

func loadZone(name string) *time.Location {
	if name == "" {
		loc, err := time.LoadLocation("America/Toronto")
		if err != nil {
			return time.UTC
		}
		return loc
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		fallback, ferr := time.LoadLocation("America/Toronto")
		if ferr != nil {
			return time.UTC
		}
		return fallback
	}
	return loc
}
