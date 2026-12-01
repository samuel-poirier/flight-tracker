package calendar

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

// Loader reads the current calendar events.
type Loader func(context.Context) ([]ics.Event, error)

const userAgent = "flight-tracker"

// AllowedURL accepts https, and http only for a local demo or test server.
// The returned error never includes the URL: the secret iCal address is a credential.
func AllowedURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return errors.New("calendar URL is invalid")
	}
	if parsed.Scheme == "https" {
		return nil
	}
	host := parsed.Hostname()
	if parsed.Scheme == "http" && (host == "localhost" || host == "127.0.0.1" || host == "::1") {
		return nil
	}
	return errors.New("calendar URL must use https")
}

// URL fetches an iCalendar document. Errors omit the request URL.
func URL(raw string, client *http.Client) Loader {
	client = clientWithRedirects(client)
	return func(ctx context.Context) ([]ics.Event, error) {
		if err := AllowedURL(raw); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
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
		if resp.StatusCode != http.StatusOK {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<20))
			return nil, fmt.Errorf("calendar responded with status %d", resp.StatusCode)
		}
		return ics.Parse(io.LimitReader(resp.Body, 20<<20+1))
	}
}

// File reads a local .ics file. The error does not include the path.
func File(path string) Loader {
	return func(context.Context) ([]ics.Event, error) {
		handle, err := os.Open(path)
		if err != nil {
			return nil, errors.New("calendar file could not be read")
		}
		defer handle.Close()
		return ics.Parse(io.LimitReader(handle, 20<<20+1))
	}
}

// Cache reuses a successful read for ttl. A failed refresh keeps the previous
// events and does not extend the deadline, so the next request tries again.
type Cache struct {
	ttl     time.Duration
	now     func() time.Time
	load    Loader
	OnError func(error)

	mu      sync.Mutex
	fetched time.Time
	events  []ics.Event
	have    bool
}

// NewCache wraps load. now may be nil, in which case time.Now is used.
func NewCache(load Loader, ttl time.Duration, now func() time.Time) *Cache {
	if now == nil {
		now = time.Now
	}
	return &Cache{ttl: ttl, now: now, load: load}
}

// Events returns the cached calendar, refreshing it when the deadline has passed.
func (c *Cache) Events(ctx context.Context) ([]ics.Event, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.have && c.now().Sub(c.fetched) < c.ttl {
		return cloneEvents(c.events), nil
	}
	events, err := c.load(ctx)
	if err != nil {
		if c.OnError != nil {
			c.OnError(err)
		}
		// A revoked sign-in must not keep serving the previous roster.
		if c.have && !bypassesCache(err) {
			return cloneEvents(c.events), nil
		}
		c.have = false
		c.events = nil
		return nil, err
	}
	c.events = cloneEvents(events)
	c.have = true
	c.fetched = c.now()
	return cloneEvents(c.events), nil
}

// cacheBypass marks a load error that should not be hidden behind stale events.
type cacheBypass interface {
	BypassCache()
}

func bypassesCache(err error) bool {
	var marker cacheBypass
	return errors.As(err, &marker)
}

func cloneEvents(in []ics.Event) []ics.Event {
	if in == nil {
		return nil
	}
	out := make([]ics.Event, len(in))
	copy(out, in)
	return out
}

func clientWithRedirects(client *http.Client) *http.Client {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	if client.CheckRedirect != nil {
		return client
	}
	clone := *client
	clone.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return AllowedURL(req.URL.String())
	}
	return &clone
}
