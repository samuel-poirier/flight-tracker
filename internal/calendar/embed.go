package calendar

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

const (
	// PublicAccessMessage is shown when a public feed returns an error page or HTML.
	PublicAccessMessage = "The public calendar feed was not available. In Google Calendar, open Settings, choose the calendar, then Access permissions, turn on Make available to public, and select See all event details. Or set the secret iCal address instead."

	// NotCalendarMessage is shown when a public feed responds with something other than a calendar.
	NotCalendarMessage = "The public calendar feed was not an iCalendar file. If the calendar is public as free/busy only, titles are hidden. Choose See all event details under Access permissions, or set the secret iCal address instead."

	// BusyOnlyMessage is shown when every event title is Busy.
	BusyOnlyMessage = "Every event is titled Busy, so this calendar is public as free/busy only and flight titles are hidden. In Google Calendar, open Settings, then Access permissions, and set Make available to public to See all event details. Or use the secret iCal address."

	// MissingSrcMessage is shown when an embed link has no calendar id.
	MissingSrcMessage = "The embed link has no src calendar id. Paste the full embed URL, including every src parameter, or use the secret iCal address."
)

// Notice is a safe message for the page and the JSON feed.
// It must not contain a secret calendar URL.
type Notice struct {
	Text string
}

func (n *Notice) Error() string {
	if n == nil {
		return ""
	}
	return n.Text
}

// IsEmbedURL reports whether raw is a Google Calendar embed link.
func IsEmbedURL(raw string) bool {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || parsed.Hostname() == "" {
		return false
	}
	host := strings.TrimPrefix(strings.ToLower(parsed.Hostname()), "www.")
	if host != "calendar.google.com" {
		return false
	}
	for _, segment := range strings.Split(parsed.Path, "/") {
		if strings.EqualFold(segment, "embed") {
			return true
		}
	}
	return false
}

// ParseEmbedURL reads calendar ids from an embed link.
// ok is false when raw is not an embed link. An embed link with no src returns an error.
func ParseEmbedURL(raw string) ([]string, bool, error) {
	if !IsEmbedURL(raw) {
		return nil, false, nil
	}
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, false, nil
	}
	var ids []string
	for _, src := range parsed.Query()["src"] {
		src = strings.TrimSpace(src)
		if src == "" {
			continue
		}
		ids = append(ids, src)
	}
	if len(ids) == 0 {
		return nil, false, &Notice{Text: MissingSrcMessage}
	}
	return ids, true, nil
}

// PublicFeedURL is the public basic.ics address for one calendar id.
// The id is escaped as one path segment, so @ in a group or gmail id becomes %40.
func PublicFeedURL(id string) string {
	// PathEscape leaves @ unescaped. A calendar id is one path segment, so @
	// still has to become %40 or the next segment is wrong.
	segment := strings.ReplaceAll(url.PathEscape(id), "@", "%40")
	return "https://calendar.google.com/calendar/ical/" + segment + "/public/basic.ics"
}

// Embed reads every src calendar on an embed link and merges the events.
// The same UID is kept once, from the earliest feed. A feed that fails fails
// the whole read, so the board does not show a partial roster.
func Embed(raw string, client *http.Client) Loader {
	client = clientWithRedirects(client)
	return func(ctx context.Context) ([]ics.Event, error) {
		ids, ok, err := ParseEmbedURL(raw)
		if err != nil {
			return nil, err
		}
		if !ok {
			return nil, errors.New("not an embed URL")
		}
		groups := make([][]ics.Event, 0, len(ids))
		for _, id := range ids {
			events, err := fetchPublic(ctx, client, id)
			if err != nil {
				return nil, err
			}
			groups = append(groups, events)
		}
		return mergeEvents(groups), nil
	}
}

// BusyOnly reports whether every event title is Busy.
// An empty calendar is not busy-only; it simply has no events.
func BusyOnly(events []ics.Event) bool {
	if len(events) == 0 {
		return false
	}
	for _, ev := range events {
		if !strings.EqualFold(strings.TrimSpace(ev.Summary), "Busy") {
			return false
		}
	}
	return true
}

func fetchPublic(ctx context.Context, client *http.Client, id string) ([]ics.Event, error) {
	feed := PublicFeedURL(id)
	if err := AllowedURL(feed); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feed, nil)
	if err != nil {
		return nil, errors.New("calendar request could not be created")
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "text/calendar, text/plain;q=0.9")
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("calendar fetch failed")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 20<<20+1))
	if err != nil {
		return nil, errors.New("calendar could not be read")
	}
	if len(body) > 20<<20 {
		return nil, errors.New("calendar is too large")
	}
	if resp.StatusCode == http.StatusOK && bytes.Contains(bytes.ToUpper(body), []byte("BEGIN:VCALENDAR")) {
		return ics.Parse(bytes.NewReader(body))
	}
	if resp.StatusCode == http.StatusNotFound || looksLikeHTML(resp.Header.Get("Content-Type"), body) {
		return nil, &Notice{Text: PublicAccessMessage}
	}
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("calendar responded with status " + resp.Status)
	}
	return nil, &Notice{Text: NotCalendarMessage}
}

func looksLikeHTML(contentType string, body []byte) bool {
	ct := strings.ToLower(contentType)
	if strings.Contains(ct, "text/html") || strings.Contains(ct, "application/xhtml") {
		return true
	}
	head := strings.ToLower(string(bytes.TrimSpace(body)))
	if len(head) > 64 {
		head = head[:64]
	}
	return strings.HasPrefix(head, "<!doctype html") || strings.HasPrefix(head, "<html") || strings.HasPrefix(head, "<head")
}

func mergeEvents(groups [][]ics.Event) []ics.Event {
	seen := make(map[string]bool)
	var out []ics.Event
	for _, group := range groups {
		for _, ev := range group {
			if ev.UID != "" {
				if seen[ev.UID] {
					continue
				}
				seen[ev.UID] = true
			}
			out = append(out, ev)
		}
	}
	return out
}
