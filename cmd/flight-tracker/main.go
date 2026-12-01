package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/app"
	"github.com/samuel-poirier/flight-tracker/internal/config"
	"github.com/samuel-poirier/flight-tracker/internal/googleauth"
)

const usageText = `flight-tracker shows the next two flights.

  flight-tracker --demo
  flight-tracker --name Avery --demo
  flight-tracker --auth=google
  flight-tracker auth
  flight-tracker --embed-url 'https://calendar.google.com/calendar/embed?src=...&ctz=America/Toronto'
  flight-tracker --ics-url https://calendar.google.com/calendar/ical/.../basic.ics
  flight-tracker --ics-file ./calendar.ics

Flags override the same FLIGHT_TRACKER_* environment variables.
The iCal URL is a secret. It is never printed.
`

func main() {
	args := os.Args[1:]
	authCmd := len(args) > 0 && args[0] == "auth"
	if authCmd {
		args = append([]string{"--auth=google"}, args[1:]...)
	}
	cfg, err := config.From(args, os.Getenv)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(os.Stdout, usageText)
			os.Exit(0)
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if authCmd {
		if err := googleauth.RunCLI(context.Background(), app.GoogleSession(cfg, time.Now), os.Stdin, os.Stdout); err != nil {
			fmt.Fprintln(os.Stderr, err.Error())
			os.Exit(1)
		}
		return
	}
	if err := serve(cfg); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func serve(cfg config.Config) error {
	handler, err := app.Handler(cfg, time.Now)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	slog.Info("listening", "addr", cfg.Addr, "source", string(cfg.Kind))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func() {
		err := srv.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	case err := <-errCh:
		return err
	}
}
