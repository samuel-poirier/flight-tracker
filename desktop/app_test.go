package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v2/pkg/options"
)

func TestAppOptionsIsFullscreenFrameless(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "ok\n")
	})
	opts := AppOptions(handler)
	if !opts.Frameless || !opts.Fullscreen || opts.WindowStartState != options.Fullscreen {
		t.Fatalf("frameless=%v fullscreen=%v state=%v", opts.Frameless, opts.Fullscreen, opts.WindowStartState)
	}
	if opts.AssetServer == nil || opts.AssetServer.Assets != nil || opts.AssetServer.Handler == nil {
		t.Fatal("asset server must delegate every request to the board handler")
	}
	rec := httptest.NewRecorder()
	opts.AssetServer.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Body.String() != "ok\n" {
		t.Fatalf("body=%q", rec.Body.String())
	}
}

func TestStartDemoServesTheBoardWithoutListening(t *testing.T) {
	var got *options.App
	err := start([]string{"--demo"}, func(string) string { return "" }, func(opts *options.App) error {
		got = opts
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.AssetServer == nil || got.AssetServer.Handler == nil {
		t.Fatal("missing handler")
	}
	if !got.Frameless || got.WindowStartState != options.Fullscreen {
		t.Fatal("window is not fullscreen and frameless")
	}
	rec := httptest.NewRecorder()
	got.AssetServer.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "ok\n" {
		t.Fatalf("health=%d %q", rec.Code, rec.Body.String())
	}
	page := httptest.NewRecorder()
	got.AssetServer.Handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Flights") {
		t.Fatalf("page=%d", page.Code)
	}
}

func TestStartHelpDoesNotRun(t *testing.T) {
	var stdout bytes.Buffer
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	called := false
	runErr := start([]string{"-h"}, func(string) string { return "" }, func(*options.App) error {
		called = true
		return nil
	})
	_ = w.Close()
	os.Stdout = old
	_, _ = io.Copy(&stdout, r)
	if runErr != nil || called {
		t.Fatalf("err=%v called=%v", runErr, called)
	}
	if !strings.Contains(stdout.String(), "does not open a port") {
		t.Fatalf("usage=%q", stdout.String())
	}
}

func TestStartMissingSourceDoesNotRun(t *testing.T) {
	called := false
	err := start(nil, func(string) string { return "" }, func(*options.App) error {
		called = true
		return nil
	})
	if err == nil || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

func TestDesktopSourceDoesNotListen(t *testing.T) {
	for _, name := range []string{"app.go", "main.go"} {
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(src)
		for _, bad := range []string{"ListenAndServe", "net.Listen(", "http.Server{"} {
			if strings.Contains(text, bad) {
				t.Errorf("%s contains %s", name, bad)
			}
		}
	}
}
