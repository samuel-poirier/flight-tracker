package web

import "net/http"

// Option changes how New serves the board.
type Option func(*server)

// WithExit shows an Exit app button on Settings and serves POST /settings/exit,
// which calls exit. Only the desktop window passes it: the headless server has
// no window to close, and a page on the network must not be able to stop it.
func WithExit(exit func()) Option {
	return func(s *server) { s.exit = exit }
}

type settingsPage struct {
	Name    string
	Home    string
	CanExit bool
	Confirm bool
	Closing bool
}

func (s *server) settings(w http.ResponseWriter, r *http.Request) {
	page := settingsPage{Name: s.name, Home: s.home, CanExit: s.exit != nil}
	page.Confirm = page.CanExit && r.URL.Query().Get("confirm") == "exit"
	s.renderSettings(w, page)
}

func (s *server) exitApp(w http.ResponseWriter, _ *http.Request) {
	s.renderSettings(w, settingsPage{Name: s.name, Home: s.home, Closing: true})
	s.exit()
}

func (s *server) renderSettings(w http.ResponseWriter, page settingsPage) {
	commonHeaders(w)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = pageTmpl.ExecuteTemplate(w, "settings", page)
}
