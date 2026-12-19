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
	"github.com/samuel-poirier/flight-tracker/internal/qr"
)

//go:embed templates/*.html
var templateFiles embed.FS

var pageTmpl = template.Must(template.New("pages").Funcs(template.FuncMap{"rail": railFor}).ParseFS(templateFiles, "templates/*.html"))

// railView is the left navigation rail every page draws.
// Active is "next", "calendar", "timeline", or "settings".
type railView struct {
	Home      string
	Active    string
	MonthHref string
}

// railFor keeps the Month tab on the month being viewed. Other pages pass "".
func railFor(home, active, monthHref string) railView {
	if monthHref == "" {
		monthHref = "/calendar"
	}
	return railView{Home: home, Active: active, MonthHref: monthHref}
}

type server struct {
	name string
	home string
	now  func() time.Time
	load func(context.Context) ([]ics.Event, error)
	exit func()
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
	StatusURL       string
	QR              template.HTML
	QRNote          string
}

type pageData struct {
	Name    string
	Home    string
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
	StatusURL       string `json:"statusUrl,omitempty"`
}

// New serves the board, the pairing views, the JSON feed, and the health check.
// name is the heading. A blank name uses "Flights".
// home is the airport pairings leave and return to. A blank home uses YUL.
// load errors are replaced with a fixed sentence so a secret calendar URL cannot leak into the page.
func New(name, home string, now func() time.Time, load func(context.Context) ([]ics.Event, error), opts ...Option) http.Handler {
	if now == nil {
		now = time.Now
	}
	name = strings.TrimSpace(name)
	if name == "" {
		name = "Flights"
	}
	home = strings.ToUpper(strings.TrimSpace(home))
	if home == "" {
		home = "YUL"
	}
	s := &server{name: name, home: home, now: now, load: load}
	for _, opt := range opts {
		opt(s)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /api/flights", s.api)
	mux.HandleFunc("GET /calendar", s.calendar)
	mux.HandleFunc("GET /timeline", s.timeline)
	mux.HandleFunc("GET /settings", s.settings)
	if s.exit != nil {
		mux.HandleFunc("POST /settings/exit", s.exitApp)
	}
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
				StatusURL:       item.StatusURL,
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
	data := pageData{Name: s.name, Home: s.home}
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
	_ = pageTmpl.ExecuteTemplate(w, "next", data)
}

func (s *server) flights(r *http.Request) ([]flight.Flight, error) {
	all, err := s.loadAll(r)
	if err != nil {
		return nil, err
	}
	return flight.Upcoming(s.now(), all), nil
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
		link, svg, note := statusCode(item)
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
			StatusURL:       link,
			QR:              svg,
			QRNote:          note,
		}
	}
	return cards
}

func statusCode(item flight.Flight) (string, template.HTML, string) {
	link, note := flight.ACStatusURL(item, "en")
	if link == "" {
		return "", "", note
	}
	matrix, err := qr.Encode(link)
	if err != nil {
		return "", "", "status link could not be drawn"
	}
	return link, template.HTML(qr.SVG(matrix)), ""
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
