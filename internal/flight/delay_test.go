package flight_test

import (
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

func TestParseDelay(t *testing.T) {
	tests := []struct {
		name string
		in   string
		ok   bool
		want time.Duration
	}{
		{name: "minutes", in: "delayed 45m", ok: true, want: 45 * time.Minute},
		{name: "by minutes", in: "Delayed by 45 minutes", ok: true, want: 45 * time.Minute},
		{name: "hours", in: "delayed 2h", ok: true, want: 2 * time.Hour},
		{name: "by hours", in: "delayed by 2 hours", ok: true, want: 2 * time.Hour},
		{name: "upper case", in: "DELAYED 45M", ok: true, want: 45 * time.Minute},
		{name: "sentence", in: "Crew note: delayed 45m at the gate.", ok: true, want: 45 * time.Minute},
		{name: "on time", in: "on time", ok: false},
		{name: "word only", in: "delayed", ok: false},
		{name: "number without a unit", in: "delayed 45", ok: false},
		{name: "empty", in: "", ok: false},
		{name: "zero", in: "delayed 0m", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := flight.ParseDelay(tt.in)
			if ok != tt.ok || got != tt.want {
				t.Fatalf("ParseDelay(%q)=%s,%v want %s,%v", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}
