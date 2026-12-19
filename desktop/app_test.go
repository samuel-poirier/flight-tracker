package main

import (
	"bytes"
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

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
	if opts.Width != 1024 || opts.Height != 600 {
		t.Fatalf("window=%dx%d, want 1024x600", opts.Width, opts.Height)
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

func TestDesktopCanOpenAnotherView(t *testing.T) {
	var got *options.App
	err := start([]string{"--demo"}, func(key string) string {
		if key == "FLIGHT_TRACKER_DESKTOP_OPEN" {
			return "/calendar?month=2099-06"
		}
		return ""
	}, func(opts *options.App) error {
		got = opts
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	got.AssetServer.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "· Month") {
		t.Fatalf("status=%d body missing month view", rec.Code)
	}
}

func TestStartDemoServesTheBoardWithoutListening(t *testing.T) {
	var got *options.App
	err := start([]string{"--demo"}, func(string) string { return "" }, func(opts *options.App) error {
		got = opts
		return nil
	}, nil)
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
	}, nil)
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
	}, nil)
	if err == nil || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

func TestFitProbeInjectsTheMeasurement(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	var got *options.App
	err := start([]string{"--demo"}, func(key string) string {
		if key == "FLIGHT_TRACKER_FIT_PROBE" {
			return "1"
		}
		return ""
	}, func(opts *options.App) error {
		got = opts
		return nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	page := httptest.NewRecorder()
	got.AssetServer.Handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	body := page.Body.String()
	if page.Code != http.StatusOK || !strings.Contains(body, "function fitProbe") || !strings.Contains(body, "</script>") {
		t.Fatal("probe script was not injected into the page")
	}
	if !strings.Contains(body, "Flights") || strings.Index(body, "function fitProbe") > strings.LastIndex(body, "</body>") {
		t.Fatal("probe script replaced the page")
	}
	health := httptest.NewRecorder()
	got.AssetServer.Handler.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Body.String() != "ok\n" || strings.Contains(health.Body.String(), "fitProbe") {
		t.Fatalf("health=%q", health.Body.String())
	}
	posted := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/__fit", strings.NewReader(`{"scrollWidth":1024,"scrollHeight":600,"bad":[]}`))
	got.AssetServer.Handler.ServeHTTP(posted, req)
	if posted.Code != http.StatusNoContent || !strings.Contains(buf.String(), `fit-probe {"scrollWidth":1024`) {
		t.Fatalf("status=%d log=%q", posted.Code, buf.String())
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

func TestDesktopSettingsExitQuitsTheWindow(t *testing.T) {
	var got *options.App
	quit := make(chan context.Context, 1)
	err := start([]string{"--demo"}, func(string) string { return "" }, func(opts *options.App) error {
		got = opts
		return nil
	}, func(ctx context.Context) { quit <- ctx })
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.WithValue(context.Background(), struct{}{}, "wails")
	got.OnStartup(ctx)

	page := httptest.NewRecorder()
	got.AssetServer.Handler.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/settings", nil))
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Exit app") {
		t.Fatalf("settings=%d without Exit app", page.Code)
	}

	exit := httptest.NewRecorder()
	got.AssetServer.Handler.ServeHTTP(exit, httptest.NewRequest(http.MethodPost, "/settings/exit", nil))
	if exit.Code != http.StatusOK {
		t.Fatalf("exit=%d", exit.Code)
	}
	select {
	case gotCtx := <-quit:
		if gotCtx != ctx {
			t.Fatal("quit did not get the Wails startup context")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("exit did not quit the window")
	}
}
