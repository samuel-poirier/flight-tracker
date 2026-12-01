package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/calendar"
)

// SourceKind selects where events come from.
type SourceKind string

const (
	SourceDemo   SourceKind = "demo"
	SourceFile   SourceKind = "file"
	SourceEmbed  SourceKind = "embed"
	SourceGoogle SourceKind = "google"
	SourceURL    SourceKind = "url"
)

// DefaultName is the heading when no name is configured.
const DefaultName = "Flights"

// Config is the process configuration. Flags override environment variables.
type Config struct {
	Addr          string
	Name          string
	Kind          SourceKind
	ICSURL        string
	EmbedURL      string
	ICSFile       string
	CacheTTL      time.Duration
	ClientID      string
	ClientSecret  string
	CalendarID    string
	TokenFile     string
	OAuthRedirect string
}

// From reads args and the environment.
// Demo wins, then Google Calendar API sign-in, then a file, then an embed URL, then a direct iCal URL.
// An embed link placed in the iCal URL setting is read as an embed URL.
// When both an embed URL and a direct iCal URL are set, the embed URL wins.
// FLIGHT_TRACKER_AUTH=google opts into the Calendar API even if a file or URL is also set.
func From(args []string, getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	fs := flag.NewFlagSet("flight-tracker", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	demo := fs.Bool("demo", envBool(getenv("FLIGHT_TRACKER_DEMO")), "serve built-in example flights")
	authMode := fs.String("auth", getenv("FLIGHT_TRACKER_AUTH"), "set to google to use the Calendar API")
	addr := fs.String("addr", envOr(getenv, "FLIGHT_TRACKER_ADDR", ":8080"), "listen address")
	icsURL := fs.String("ics-url", getenv("FLIGHT_TRACKER_ICS_URL"), "secret iCal URL, or an embed URL")
	embedURL := fs.String("embed-url", getenv("FLIGHT_TRACKER_EMBED_URL"), "Google Calendar embed URL")
	icsFile := fs.String("ics-file", getenv("FLIGHT_TRACKER_ICS_FILE"), "local .ics path")
	boardName := fs.String("name", envOr(getenv, "FLIGHT_TRACKER_NAME", DefaultName), "name shown on the board")
	calendarID := fs.String("calendar-id", getenv("GOOGLE_CALENDAR_ID"), "Google calendar id, default primary")
	tokenFile := fs.String("token-file", getenv("FLIGHT_TRACKER_TOKEN_FILE"), "where the refresh token is saved")
	redirectURI := fs.String("oauth-redirect", getenv("FLIGHT_TRACKER_OAUTH_REDIRECT"), "loopback redirect URI")
	ttlRaw := envOr(getenv, "FLIGHT_TRACKER_CACHE_TTL", "5m")
	ttlDefault, err := time.ParseDuration(ttlRaw)
	if err != nil {
		return Config{}, errors.New("FLIGHT_TRACKER_CACHE_TTL is not a duration")
	}
	ttl := fs.Duration("cache-ttl", ttlDefault, "how long a fetched calendar is reused")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	directURL := strings.TrimSpace(*icsURL)
	publicEmbed := strings.TrimSpace(*embedURL)
	if publicEmbed == "" && calendar.IsEmbedURL(directURL) {
		publicEmbed = directURL
	}
	cfg := Config{
		Addr:          *addr,
		Name:          strings.TrimSpace(*boardName),
		ICSURL:        directURL,
		EmbedURL:      publicEmbed,
		ICSFile:       strings.TrimSpace(*icsFile),
		CacheTTL:      *ttl,
		ClientID:      strings.TrimSpace(getenv("GOOGLE_CLIENT_ID")),
		ClientSecret:  strings.TrimSpace(getenv("GOOGLE_CLIENT_SECRET")),
		CalendarID:    strings.TrimSpace(*calendarID),
		TokenFile:     strings.TrimSpace(*tokenFile),
		OAuthRedirect: strings.TrimSpace(*redirectURI),
	}
	if cfg.Name == "" {
		cfg.Name = DefaultName
	}
	auth := strings.ToLower(strings.TrimSpace(*authMode))
	if auth != "" && auth != "google" {
		return Config{}, errors.New("FLIGHT_TRACKER_AUTH must be google or empty")
	}
	switch {
	case *demo:
		cfg.Kind = SourceDemo
	case auth == "google":
		cfg.Kind = SourceGoogle
	case cfg.ICSFile != "":
		cfg.Kind = SourceFile
	case cfg.EmbedURL != "":
		cfg.Kind = SourceEmbed
	case cfg.ICSURL != "":
		cfg.Kind = SourceURL
	default:
		return Config{}, errors.New("set FLIGHT_TRACKER_ICS_URL, FLIGHT_TRACKER_EMBED_URL, FLIGHT_TRACKER_ICS_FILE, FLIGHT_TRACKER_AUTH=google, or --demo")
	}
	if cfg.Kind == SourceGoogle {
		if cfg.ClientID == "" || cfg.ClientSecret == "" {
			return Config{}, errors.New("set GOOGLE_CLIENT_ID and GOOGLE_CLIENT_SECRET")
		}
		if cfg.CalendarID == "" {
			cfg.CalendarID = "primary"
		}
		if cfg.TokenFile == "" {
			cfg.TokenFile = defaultTokenFile(getenv("HOME"))
		}
		if cfg.OAuthRedirect == "" {
			cfg.OAuthRedirect = "http://127.0.0.1:1"
		}
	}
	if cfg.CacheTTL <= 0 {
		return Config{}, fmt.Errorf("cache TTL must be positive")
	}
	if cfg.Addr == "" {
		return Config{}, errors.New("listen address is empty")
	}
	return cfg, nil
}

func defaultTokenFile(home string) string {
	if strings.TrimSpace(home) == "" {
		return filepath.Join(".flight-tracker", "google-token.json")
	}
	return filepath.Join(home, ".config", "flight-tracker", "google-token.json")
}

func envOr(getenv func(string) string, key, fallback string) string {
	if v := strings.TrimSpace(getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes":
		return true
	default:
		return false
	}
}
