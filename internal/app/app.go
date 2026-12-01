package app

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/samuel-poirier/flight-tracker/internal/calendar"
	"github.com/samuel-poirier/flight-tracker/internal/config"
	"github.com/samuel-poirier/flight-tracker/internal/googleauth"
	"github.com/samuel-poirier/flight-tracker/internal/web"
)

// Handler wires the configured calendar source to the board.
func Handler(cfg config.Config, now func() time.Time) (http.Handler, error) {
	if now == nil {
		now = time.Now
	}
	if cfg.Kind == config.SourceGoogle {
		sess := googleSession(cfg, now)
		if sess.NeedsSignIn() {
			if _, err := sess.AuthorizationURL(); err != nil {
				return nil, err
			}
		}
		cache := calendar.NewCache(sess.Events, cfg.CacheTTL, now)
		cache.OnError = func(err error) {
			slog.Warn("calendar refresh failed", "err", err.Error())
		}
		board := web.New(cfg.Name, now, cache.Events)
		return googleauth.Routes(sess, board), nil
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
	return web.New(cfg.Name, now, cache.Events), nil
}

// GoogleSession builds the Calendar API client from configuration.
func GoogleSession(cfg config.Config, now func() time.Time) *googleauth.Session {
	return googleSession(cfg, now)
}

func googleSession(cfg config.Config, now func() time.Time) *googleauth.Session {
	if now == nil {
		now = time.Now
	}
	return &googleauth.Session{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		RedirectURI:  cfg.OAuthRedirect,
		CalendarID:   cfg.CalendarID,
		TokenPath:    cfg.TokenFile,
		Now:          now,
	}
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
