package config_test

import (
	"errors"
	"flag"
	"strings"
	"testing"

	"github.com/samuel-poirier/flight-tracker/internal/config"
)

func TestFrom(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		env      map[string]string
		kind     config.SourceKind
		addr     string
		file     string
		url      string
		wantName string
		wantErr  string
		help     bool
	}{
		{
			name: "url from env",
			env:  map[string]string{"FLIGHT_TRACKER_ICS_URL": "https://example.com/secret.ics"},
			kind: config.SourceURL,
			addr: ":8080",
			url:  "https://example.com/secret.ics",
		},
		{
			name: "file beats url",
			args: []string{"--ics-file", "cal.ics"},
			env:  map[string]string{"FLIGHT_TRACKER_ICS_URL": "https://example.com/secret.ics"},
			kind: config.SourceFile,
			addr: ":8080",
			file: "cal.ics",
			url:  "https://example.com/secret.ics",
		},
		{
			name: "demo beats file",
			args: []string{"--demo", "--ics-file", "cal.ics"},
			kind: config.SourceDemo,
			addr: ":8080",
			file: "cal.ics",
		},
		{
			name: "demo env",
			env:  map[string]string{"FLIGHT_TRACKER_DEMO": "true"},
			kind: config.SourceDemo,
			addr: ":8080",
		},
		{
			name: "demo false uses url",
			args: []string{"--demo=false", "--ics-url", "https://example.com/a.ics"},
			env:  map[string]string{"FLIGHT_TRACKER_DEMO": "true"},
			kind: config.SourceURL,
			addr: ":8080",
			url:  "https://example.com/a.ics",
		},
		{
			name: "addr flag",
			args: []string{"--demo", "--addr", "127.0.0.1:9090"},
			kind: config.SourceDemo,
			addr: "127.0.0.1:9090",
		},
		{
			name:    "missing source",
			wantErr: "FLIGHT_TRACKER_ICS_URL",
		},
		{
			name:    "bad ttl",
			env:     map[string]string{"FLIGHT_TRACKER_CACHE_TTL": "nope", "FLIGHT_TRACKER_DEMO": "1"},
			wantErr: "CACHE_TTL",
		},
		{
			name:    "zero ttl",
			args:    []string{"--demo", "--cache-ttl", "0s"},
			wantErr: "positive",
		},
		{
			name:     "name from env",
			args:     []string{"--demo"},
			env:      map[string]string{"FLIGHT_TRACKER_NAME": "Avery"},
			kind:     config.SourceDemo,
			addr:     ":8080",
			wantName: "Avery",
		},
		{
			name:     "blank name uses the default",
			args:     []string{"--demo", "--name", "   "},
			kind:     config.SourceDemo,
			addr:     ":8080",
			wantName: "Flights",
		},
		{
			name:     "name flag overrides env",
			args:     []string{"--demo", "--name", "Riley"},
			env:      map[string]string{"FLIGHT_TRACKER_NAME": "Avery"},
			kind:     config.SourceDemo,
			addr:     ":8080",
			wantName: "Riley",
		},
		{
			name: "help",
			args: []string{"--help"},
			help: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := config.From(tt.args, func(k string) string { return tt.env[k] })
			if tt.help {
				if !errors.Is(err, flag.ErrHelp) {
					t.Fatalf("err=%v, want help", err)
				}
				return
			}
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err=%v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Kind != tt.kind || cfg.Addr != tt.addr || cfg.ICSFile != tt.file || cfg.ICSURL != tt.url {
				t.Fatalf("cfg=%+v", cfg)
			}
			wantName := tt.wantName
			if wantName == "" {
				wantName = "Flights"
			}
			if cfg.Name != wantName {
				t.Fatalf("name=%q, want %q", cfg.Name, wantName)
			}
			if cfg.CacheTTL <= 0 {
				t.Fatalf("ttl=%s", cfg.CacheTTL)
			}
		})
	}
}
