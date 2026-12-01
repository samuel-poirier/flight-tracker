package config

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
)

// SourceKind selects where events come from.
type SourceKind string

const (
	SourceDemo SourceKind = "demo"
	SourceFile SourceKind = "file"
	SourceURL  SourceKind = "url"
)

// DefaultName is the heading when no name is configured.
const DefaultName = "Flights"

// Config is the process configuration. Flags override environment variables.
type Config struct {
	Addr     string
	Name     string
	Kind     SourceKind
	ICSURL   string
	ICSFile  string
	CacheTTL time.Duration
}

// From reads args and the environment. Demo wins over a file, and a file wins over a URL.
func From(args []string, getenv func(string) string) (Config, error) {
	if getenv == nil {
		getenv = func(string) string { return "" }
	}
	fs := flag.NewFlagSet("flight-tracker", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	demo := fs.Bool("demo", envBool(getenv("FLIGHT_TRACKER_DEMO")), "serve built-in example flights")
	addr := fs.String("addr", envOr(getenv, "FLIGHT_TRACKER_ADDR", ":8080"), "listen address")
	icsURL := fs.String("ics-url", getenv("FLIGHT_TRACKER_ICS_URL"), "secret iCal URL")
	icsFile := fs.String("ics-file", getenv("FLIGHT_TRACKER_ICS_FILE"), "local .ics path")
	boardName := fs.String("name", envOr(getenv, "FLIGHT_TRACKER_NAME", DefaultName), "name shown on the board")
	ttlRaw := envOr(getenv, "FLIGHT_TRACKER_CACHE_TTL", "5m")
	ttlDefault, err := time.ParseDuration(ttlRaw)
	if err != nil {
		return Config{}, errors.New("FLIGHT_TRACKER_CACHE_TTL is not a duration")
	}
	ttl := fs.Duration("cache-ttl", ttlDefault, "how long a fetched calendar is reused")
	if err := fs.Parse(args); err != nil {
		return Config{}, err
	}
	cfg := Config{
		Addr:     *addr,
		Name:     strings.TrimSpace(*boardName),
		ICSURL:   strings.TrimSpace(*icsURL),
		ICSFile:  strings.TrimSpace(*icsFile),
		CacheTTL: *ttl,
	}
	if cfg.Name == "" {
		cfg.Name = DefaultName
	}
	switch {
	case *demo:
		cfg.Kind = SourceDemo
	case cfg.ICSFile != "":
		cfg.Kind = SourceFile
	case cfg.ICSURL != "":
		cfg.Kind = SourceURL
	default:
		return Config{}, errors.New("set FLIGHT_TRACKER_ICS_URL, FLIGHT_TRACKER_ICS_FILE, or --demo")
	}
	if cfg.CacheTTL <= 0 {
		return Config{}, fmt.Errorf("cache TTL must be positive")
	}
	if cfg.Addr == "" {
		return Config{}, errors.New("listen address is empty")
	}
	return cfg, nil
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
