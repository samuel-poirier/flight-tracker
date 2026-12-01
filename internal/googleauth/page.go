package googleauth

import (
	"errors"
	"html/template"
	"net/http"
)

var signInTmpl = template.Must(template.New("signin").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta name="robots" content="noindex">
  <title>Sign in · flight tracker</title>
  <style>
    :root { color-scheme: dark; }
    body {
      margin: 0;
      min-height: 100vh;
      color: #f4f1ea;
      background: #10151c;
      font-family: "Segoe UI", "Liberation Sans", sans-serif;
    }
    main { width: min(40rem, calc(100% - 2rem)); margin: 2rem auto; }
    h1 { font-weight: 500; font-size: 2.4rem; margin: 0 0 0.5rem; }
    p, li { line-height: 1.45; }
    ol { padding-left: 1.2rem; }
    a { color: #e6b35a; }
    .err { color: #f0b4a4; }
    textarea, button {
      width: 100%;
      box-sizing: border-box;
      font: inherit;
    }
    textarea {
      min-height: 7rem;
      margin: 1rem 0;
      padding: 0.8rem;
      border-radius: 12px;
      border: 1px solid rgba(244,241,234,0.3);
      background: #1b232e;
      color: inherit;
    }
    button {
      padding: 0.9rem 1rem;
      border: 0;
      border-radius: 999px;
      background: #e6b35a;
      color: #1b1408;
      font-weight: 700;
    }
  </style>
</head>
<body>
  <main>
    <p>Flight tracker</p>
    <h1>Sign in with Google</h1>
    <p>Do this on the phone or laptop you use for Google. The Pi only needs the address you paste back.</p>
    <ol>
      <li>Open <a href="{{.AuthURL}}" target="_blank" rel="noopener">Sign in with Google</a>.</li>
      <li>Choose your account and allow calendar access. Google may warn that the app is unverified. That warning is expected for personal use.</li>
      <li>The browser then tries to open 127.0.0.1 and fails. That is expected. Nothing is running there.</li>
      <li>Copy the full address from the address bar. It starts with http://127.0.0.1 and contains a code.</li>
      <li>Paste it below. A bare code works too.</li>
    </ol>
    {{if .Error}}<p class="err">{{.Error}}</p>{{end}}
    <form method="post" action="/auth/google">
      <label for="callback">Browser address or code</label>
      <textarea id="callback" name="callback" autocomplete="off" spellcheck="false"></textarea>
      <button type="submit">Finish sign-in</button>
    </form>
  </main>
</body>
</html>
`))

type signInData struct {
	AuthURL string
	Error   string
}

// Routes serves the sign-in page and paste form in front of the flight board.
func Routes(s *Session, board http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /auth/google", s.serveComplete)
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		if s.NeedsSignIn() {
			s.serveSignIn(w, r, "")
			return
		}
		rec := newCapture()
		board.ServeHTTP(rec, r)
		if s.NeedsSignIn() {
			s.serveSignIn(w, r, "")
			return
		}
		rec.writeTo(w)
	})
	mux.HandleFunc("GET /api/flights", func(w http.ResponseWriter, r *http.Request) {
		if s.NeedsSignIn() {
			http.Error(w, `{"error":"Sign in with Google"}`+"\n", http.StatusServiceUnavailable)
			return
		}
		rec := newCapture()
		board.ServeHTTP(rec, r)
		if s.NeedsSignIn() {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"Sign in with Google"}` + "\n"))
			return
		}
		rec.writeTo(w)
	})
	mux.Handle("/", board)
	return mux
}

func (s *Session) serveSignIn(w http.ResponseWriter, _ *http.Request, message string) {
	link, err := s.AuthorizationURL()
	if err != nil {
		http.Error(w, "Sign-in could not be started.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = signInTmpl.Execute(w, signInData{AuthURL: link, Error: message})
}

func (s *Session) serveComplete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		s.serveSignIn(w, r, "That form could not be read.")
		return
	}
	if err := s.Complete(r.Context(), r.FormValue("callback")); err != nil {
		var sign *SignInError
		if errors.As(err, &sign) {
			s.serveSignIn(w, r, sign.Error())
			return
		}
		s.serveSignIn(w, r, "Sign-in could not be finished.")
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type capture struct {
	header http.Header
	code   int
	body   []byte
}

func newCapture() *capture {
	return &capture{header: make(http.Header), code: http.StatusOK}
}

func (c *capture) Header() http.Header { return c.header }

func (c *capture) WriteHeader(status int) { c.code = status }

func (c *capture) Write(p []byte) (int, error) {
	c.body = append(c.body, p...)
	return len(p), nil
}

func (c *capture) writeTo(w http.ResponseWriter) {
	for k, values := range c.header {
		for _, v := range values {
			w.Header().Add(k, v)
		}
	}
	w.WriteHeader(c.code)
	_, _ = w.Write(c.body)
}
