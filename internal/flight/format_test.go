package flight_test

import (
	"testing"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/flight"
)

func TestClockAndDateUseToronto(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC)

	winter := time.Date(2026, time.January, 15, 15, 0, 0, 0, time.UTC)
	if got := flight.Clock(winter); got != "10:00" {
		t.Fatalf("winter clock=%q, want 10:00 EST", got)
	}
	if got := flight.DateLabel(now, winter); got != "Thu 15 Jan" {
		t.Fatalf("winter date=%q, want Thu 15 Jan", got)
	}

	summer := time.Date(2026, time.July, 15, 15, 0, 0, 0, time.UTC)
	if got := flight.Clock(summer); got != "11:00" {
		t.Fatalf("summer clock=%q, want 11:00 EDT", got)
	}
	if got := flight.DateLabel(now, summer); got != "Wed 15 Jul" {
		t.Fatalf("summer date=%q, want Wed 15 Jul", got)
	}

	nextYear := time.Date(2027, time.January, 15, 15, 0, 0, 0, time.UTC)
	if got := flight.DateLabel(now, nextYear); got != "Fri 15 Jan 2027" {
		t.Fatalf("next year date=%q, want Fri 15 Jan 2027", got)
	}
}

func TestDurationLabel(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{4*time.Hour + 30*time.Minute, "4h 30m"},
		{5 * time.Hour, "5h"},
		{45 * time.Minute, "45m"},
		{0, "0m"},
		{90 * time.Minute, "1h 30m"},
	}
	for _, tt := range tests {
		if got := flight.DurationLabel(tt.d); got != tt.want {
			t.Fatalf("DurationLabel(%s)=%q, want %q", tt.d, got, tt.want)
		}
	}
}

func TestCountdown(t *testing.T) {
	now := time.Date(2026, time.June, 15, 16, 0, 0, 0, time.UTC) // 12:00 in Toronto
	tests := []struct {
		name   string
		depart time.Time
		arrive time.Time
		want   string
	}{
		{
			name:   "before departure",
			depart: now.Add(3*time.Hour + 30*time.Minute),
			arrive: now.Add(8 * time.Hour),
			want:   "Departs in 3h 30m",
		},
		{
			name:   "in the air",
			depart: now.Add(-90 * time.Minute),
			arrive: now.Add(2*time.Hour + 10*time.Minute),
			want:   "Lands in 2h 10m",
		},
		{
			name:   "already landed",
			depart: now.Add(-6 * time.Hour),
			arrive: now.Add(-time.Hour),
			want:   "Landed",
		},
		{
			name:   "days away",
			depart: now.Add(50 * time.Hour),
			arrive: now.Add(55 * time.Hour),
			want:   "Departs in 2d 2h",
		},
		{
			name:   "under a minute",
			depart: now.Add(20 * time.Second),
			arrive: now.Add(4 * time.Hour),
			want:   "Departs in 0m",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := flight.Countdown(now, tt.depart, tt.arrive)
			if got != tt.want {
				t.Fatalf("Countdown=%q, want %q", got, tt.want)
			}
		})
	}
}
