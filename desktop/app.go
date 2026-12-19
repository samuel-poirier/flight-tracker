package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/samuel-poirier/flight-tracker/board"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"
)

const usageText = `flight-tracker-desktop shows the next two flights in a window.

  flight-tracker-desktop --demo
  flight-tracker-desktop --name Avery --demo
  flight-tracker-desktop --home YYZ --demo

Flags and FLIGHT_TRACKER_* variables match the headless flight-tracker binary.
This build does not open a port. FLIGHT_TRACKER_ADDR is accepted and ignored.
The iCal URL is a secret. It is never printed.
`

// AppOptions is the Wails window. Assets is nil so every request is served by
// the board handler inside the process, on the wails:// scheme.
// 1024 by 600 is the panel. The page scrolls inside the webview; the window
// does not set --wails-draggable, so a touch scrolls instead of dragging.
func AppOptions(handler http.Handler) *options.App {
	return &options.App{
		Title:            "Flight tracker",
		Width:            1024,
		Height:           600,
		Frameless:        true,
		Fullscreen:       true,
		DisableResize:    true,
		WindowStartState: options.Fullscreen,
		BackgroundColour: options.NewRGB(0x10, 0x15, 0x1c),
		AssetServer: &assetserver.Options{
			Handler: handler,
		},
		Linux: &linux.Options{
			ProgramName:      "flight-tracker-desktop",
			WebviewGpuPolicy: linux.WebviewGpuPolicyOnDemand,
		},
	}
}

// openView serves path at `/` when path is a same-origin board path.
// The window always loads `/`. The variable lets a kiosk open Month or Timeline.
func openView(next http.Handler, raw string) http.Handler {
	path, query, ok := boardPath(raw)
	if !ok {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			clone := r.Clone(r.Context())
			clone.URL.Path = path
			clone.URL.RawQuery = query
			r = clone
		}
		next.ServeHTTP(w, r)
	})
}

func boardPath(raw string) (path, query string, ok bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "/" {
		return "", "", false
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.IsAbs() || parsed.Host != "" {
		return "", "", false
	}
	if !strings.HasPrefix(parsed.Path, "/") || strings.HasPrefix(parsed.Path, "//") {
		return "", "", false
	}
	return parsed.Path, parsed.RawQuery, true
}

func loggingHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// start builds the window options and hands them to run. run is wails.Run in
// the desktop build. Tests pass a stub so this package does not open a display
// or a socket. quit is runtime.Quit in the desktop build; it gets the context
// Wails passes to OnStartup. A nil quit leaves the Exit app button off.
func start(args []string, getenv func(string) string, run func(*options.App) error, quit func(context.Context)) error {
	var appCtx atomic.Value
	var opts []board.Option
	if quit != nil {
		opts = append(opts, board.WithExit(func() {
			ctx, _ := appCtx.Load().(context.Context)
			if ctx == nil {
				return
			}
			// The asset server writes the "Closing" page after the handler
			// returns, so the window closes from another goroutine.
			go quit(ctx)
		}))
	}
	handler, err := board.NewHandler(args, getenv, time.Now, opts...)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(os.Stdout, usageText)
			return nil
		}
		return err
	}
	handler = loggingHandler(openView(handler, getenv("FLIGHT_TRACKER_DESKTOP_OPEN")))
	if getenv("FLIGHT_TRACKER_FIT_PROBE") == "1" {
		handler = withFitProbe(handler)
	}
	app := AppOptions(handler)
	app.OnStartup = func(ctx context.Context) {
		appCtx.Store(ctx)
		slog.Info("desktop ready")
	}
	return run(app)
}
