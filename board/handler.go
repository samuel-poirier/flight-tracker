package board

import (
	"net/http"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/app"
	"github.com/samuel-poirier/flight-tracker/internal/config"
)

// NewHandler builds the board HTTP handler from the same flags and
// FLIGHT_TRACKER_* variables as the headless server.
// It does not listen. The listen address is still parsed, so one environment
// file can start either program, and the desktop window ignores it.
func NewHandler(args []string, getenv func(string) string, now func() time.Time) (http.Handler, error) {
	cfg, err := config.From(args, getenv)
	if err != nil {
		return nil, err
	}
	return app.Handler(cfg, now)
}
