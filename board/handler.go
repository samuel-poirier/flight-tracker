package board

import (
	"net/http"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/app"
	"github.com/samuel-poirier/flight-tracker/internal/config"
	"github.com/samuel-poirier/flight-tracker/internal/web"
)

// Option changes how the board is served.
type Option = web.Option

// WithExit shows an Exit app button on Settings. Confirming it calls exit.
// The desktop window passes it; the headless server does not.
func WithExit(exit func()) Option {
	return web.WithExit(exit)
}

// NewHandler builds the board HTTP handler from the same flags and
// FLIGHT_TRACKER_* variables as the headless server.
// It does not listen. The listen address is still parsed, so one environment
// file can start either program, and the desktop window ignores it.
func NewHandler(args []string, getenv func(string) string, now func() time.Time, opts ...Option) (http.Handler, error) {
	cfg, err := config.From(args, getenv)
	if err != nil {
		return nil, err
	}
	return app.Handler(cfg, now, opts...)
}
