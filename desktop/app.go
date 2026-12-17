package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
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
func AppOptions(handler http.Handler) *options.App {
	return &options.App{
		Title:            "Flight tracker",
		Width:            1280,
		Height:           720,
		Frameless:        true,
		Fullscreen:       true,
		DisableResize:    true,
		WindowStartState: options.Fullscreen,
		BackgroundColour: options.NewRGB(0x10, 0x15, 0x1c),
		AssetServer: &assetserver.Options{
			Handler: handler,
		},
		Linux: &linux.Options{
			ProgramName: "flight-tracker-desktop",
		},
	}
}

func loggingHandler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.Info("request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// start builds the window options and hands them to run. run is wails.Run in
// the desktop build. Tests pass a stub so this package does not open a display
// or a socket.
func start(args []string, getenv func(string) string, run func(*options.App) error) error {
	handler, err := board.NewHandler(args, getenv, time.Now)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(os.Stdout, usageText)
			return nil
		}
		return err
	}
	opts := AppOptions(loggingHandler(handler))
	opts.OnStartup = func(context.Context) {
		slog.Info("desktop ready")
	}
	return run(opts)
}
