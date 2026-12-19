package app

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/calendar"
	"github.com/samuel-poirier/flight-tracker/internal/config"
	"github.com/samuel-poirier/flight-tracker/internal/web"
)

// Handler wires the configured calendar source to the board.
func Handler(cfg config.Config, now func() time.Time, opts ...web.Option) (http.Handler, error) {
	if now == nil {
		now = time.Now
	}
	load, err := loader(cfg, now)
	if err != nil {
		return nil, err
	}
	cache := calendar.NewCache(load, cfg.CacheTTL, now)
	cache.OnError = func(err error) {
		// Loader errors are written so they do not contain the secret URL.
		slog.Warn("calendar refresh failed", "err", err.Error())
	}
	return web.New(cfg.Name, cfg.Home, now, cache.Events, opts...), nil
}

func loader(cfg config.Config, now func() time.Time) (calendar.Loader, error) {
	switch cfg.Kind {
	case config.SourceDemo:
		return calendar.Demo(now), nil
	case config.SourceFile:
		if cfg.ICSFile == "" {
			return nil, errors.New("calendar file is not set")
		}
		info, err := os.Stat(cfg.ICSFile)
		if err != nil || info.IsDir() {
			return nil, errors.New("calendar file could not be read")
		}
		return calendar.File(cfg.ICSFile), nil
	case config.SourceEmbed:
		if err := calendar.AllowedURL(cfg.EmbedURL); err != nil {
			return nil, err
		}
		return calendar.Embed(cfg.EmbedURL, nil), nil
	case config.SourceURL:
		if err := calendar.AllowedURL(cfg.ICSURL); err != nil {
			return nil, err
		}
		return calendar.URL(cfg.ICSURL, nil), nil
	default:
		return nil, errors.New("calendar source is not set")
	}
}
