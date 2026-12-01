package web

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/calendar"
	"github.com/samuel-poirier/flight-tracker/internal/flight"
	"github.com/samuel-poirier/flight-tracker/internal/ics"
)

//go:embed templates/index.html
var templateFiles embed.FS

var pageTmpl = template.Must(template.ParseFS(templateFiles, "templates/index.html"))

type server struct {
	name string
	now  func() time.Time
	load func(context.Context) ([]ics.Event, error)
}

type card struct {
	Origin          string
	OriginCity      string
	Destination     string
	DestinationCity string
	Number          string
	DepartClock     string
	DepartDate      string
	ArriveClock     string
	ArriveDate      string
	DepartISO       string
	ArriveISO       string
	Duration        string
	InAir           bool
	Countdown       string
	Status          string
	StatusValue     string
}

type pageData struct {
	Name    string
	Message string
	Flights []card
	Error   bool
}

type apiResponse struct {
	GeneratedAt string      `json:"generatedAt"`
	Timezone    string      `json:"timezone"`
	Flights     []apiFlight `json:"flights"`
	Error       string      `json:"error,omitempty"`
}

type apiFlight struct {
	Origin          string `json:"origin"`
	OriginCity      string `json:"originCity"`
	Destination     string `json:"destination"`
	DestinationCity string `json:"destinationCity"`
	FlightNumber    string `json:"flightNumber"`
	Departure       string `json:"departure"`
	Arrival         string `json:"arrival"`
	Duration        string `json:"duration"`
	Status          string `json:"status"`
}

// New serves the board, the JSON feed, and the health check.
// name is the heading. A blank name uses "Flights".
// load errors are replaced with a fixed sentence so a secret calendar URL cannot leak into the page.
func New(name string, now func() time.Time, load func(context.Context) ([]ics.Event, error)) http.Handler {
	if now == nil {
		now = time.Now
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Flights"
	}
	s := &server{name: name, now: now, load: load}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /api/flights", s.api)
	mux.HandleFunc("GET /{$}", s.page)
	return mux
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	commonHeaders(w)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, "ok\n")
}

func (s *server) api(w http.ResponseWriter, r *http.Request) {
	commonHeaders(w)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	now := s.now()
	resp := apiResponse{
		GeneratedAt: now.In(flight.Toronto()).Format(time.RFC3339),
		Timezone:    "America/Toronto",
		Flights:     []apiFlight{},
	}
	status := http.StatusOK
	flights, err := s.flights(r)
	if err != nil {
		resp.Error = userMessage(err)
		status = http.StatusServiceUnavailable
	} else {
		for _, item := range present(now, flights) {
			resp.Flights = append(resp.Flights, apiFlight{
				Origin:          item.Origin,
				OriginCity:      item.OriginCity,
				Destination:     item.Destination,
				DestinationCity: item.DestinationCity,
				FlightNumber:    item.Number,
				Departure:       item.DepartISO,
				Arrival:         item.ArriveISO,
				Duration:        item.Duration,
				Status:          item.StatusValue,
			})
		}
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}

func (s *server) page(w http.ResponseWriter, r *http.Request) {
	commonHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	now := s.now()
	data := pageData{Name: s.name}
	flights, err := s.flights(r)
	if err != nil {
		data.Error = true
		data.Message = userMessage(err)
		if data.Message == "calendar unavailable" {
			data.Message = ""
		}
	} else {
		data.Flights = present(now, flights)
	}
	w.WriteHeader(http.StatusOK)
	_ = pageTmpl.Execute(w, data)
}

func (s *server) flights(r *http.Request) ([]flight.Flight, error) {
	events, err := s.load(r.Context())
	if err != nil {
		return nil, err
	}
	if calendar.BusyOnly(events) {
		return nil, &calendar.Notice{Text: calendar.BusyOnlyMessage}
	}
	inputs := make([]flight.Event, len(events))
	for i, ev := range events {
		inputs[i] = flight.Event{
			Summary:   ev.Summary,
			Start:     ev.Start,
			End:       ev.End,
			AllDay:    ev.AllDay,
			Cancelled: ev.Cancelled,
			UID:       ev.UID,
		}
	}
	return flight.Select(s.now(), inputs), nil
}

func present(now time.Time, flights []flight.Flight) []card {
	cards := make([]card, len(flights))
	for i, item := range flights {
		status := "Upcoming"
		value := "upcoming"
		if item.InAir {
			status = "In the air"
			value = "in_air"
		}
		cards[i] = card{
			Origin:          item.Origin,
			OriginCity:      item.OriginCity,
			Destination:     item.Destination,
			DestinationCity: item.DestinationCity,
			Number:          item.Designator,
			DepartClock:     flight.Clock(item.Departure),
			DepartDate:      flight.DateLabel(now, item.Departure),
			ArriveClock:     flight.Clock(item.Arrival),
			ArriveDate:      flight.DateLabel(now, item.Arrival),
			DepartISO:       item.Departure.In(flight.Toronto()).Format(time.RFC3339),
			ArriveISO:       item.Arrival.In(flight.Toronto()).Format(time.RFC3339),
			Duration:        flight.DurationLabel(item.Arrival.Sub(item.Departure)),
			InAir:           item.InAir,
			Countdown:       flight.Countdown(now, item.Departure, item.Arrival),
			Status:          status,
			StatusValue:     value,
		}
	}
	return cards
}

func userMessage(err error) string {
	var notice *calendar.Notice
	if errors.As(err, &notice) && notice.Text != "" {
		return notice.Text
	}
	return "calendar unavailable"
}

func commonHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
}
