package googleauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	calendarScope = "https://www.googleapis.com/auth/calendar.readonly"
	defaultAuth   = "https://accounts.google.com/o/oauth2/v2/auth"
	defaultToken  = "https://oauth2.googleapis.com/token"
	defaultAPI    = "https://www.googleapis.com/calendar/v3"
)

// SignInError means the board should show the sign-in step again.
type SignInError struct {
	Text string
}

func (e *SignInError) Error() string {
	if e == nil || e.Text == "" {
		return "Sign in with Google"
	}
	return e.Text
}

// BypassCache drops a stale roster when Google rejects the saved sign-in.
func (e *SignInError) BypassCache() {}

// Session is one Google account sign-in and the calendar reads that follow it.
type Session struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	CalendarID   string
	TokenPath    string
	AuthEndpoint string
	TokenURL     string
	APIBase      string
	HTTP         *http.Client
	Now          func() time.Time

	mu        sync.Mutex
	pending   *login
	refresh   string
	access    string
	expiry    time.Time
	loaded    bool
	announced bool
}

type login struct {
	state    string
	verifier string
	at       time.Time
}

// NeedsSignIn reports whether a refresh token is missing.
func (s *Session) NeedsSignIn() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.load()
	return s.refresh == ""
}

// AuthorizationURL returns the Desktop-app consent link, reusing an in-progress sign-in.
// The URL is logged once. It contains the client id, not the client secret.
func (s *Session) AuthorizationURL() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ensurePending(); err != nil {
		return "", err
	}
	link, err := s.authURL(s.pending)
	if err != nil {
		return "", err
	}
	if !s.announced {
		s.announced = true
		slog.Info("google sign-in: open this link, approve, then paste the browser address", "url", link)
	}
	return link, nil
}

// Complete accepts a pasted redirect URL or a bare authorization code.
func (s *Session) Complete(ctx context.Context, paste string) error {
	code, state, hasState, err := parsePaste(paste)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pending == nil || s.now().Sub(s.pending.at) > 15*time.Minute {
		return &SignInError{Text: "Start sign-in again. That link expired."}
	}
	if hasState && state != s.pending.state {
		return &SignInError{Text: "That sign-in does not match the link on this page. Open the link again and paste the new address."}
	}
	verifier := s.pending.verifier
	token, err := s.exchange(ctx, url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"client_id":     {s.ClientID},
		"client_secret": {s.ClientSecret},
		"redirect_uri":  {s.RedirectURI},
		"code_verifier": {verifier},
	})
	if err != nil {
		return err
	}
	if token.RefreshToken == "" {
		return &SignInError{Text: "Google did not return a refresh token. Open the sign-in link again."}
	}
	if err := saveRefreshToken(s.TokenPath, token.RefreshToken); err != nil {
		return errors.New("the sign-in could not be saved")
	}
	s.refresh = token.RefreshToken
	s.access = token.AccessToken
	s.expiry = s.now().Add(time.Duration(token.ExpiresIn) * time.Second)
	s.pending = nil
	s.announced = false
	return nil
}

func (s *Session) ensurePending() error {
	if s.pending != nil && s.now().Sub(s.pending.at) <= 15*time.Minute {
		return nil
	}
	state, err := randomToken()
	if err != nil {
		return err
	}
	verifier, err := randomToken()
	if err != nil {
		return err
	}
	s.pending = &login{state: state, verifier: verifier, at: s.now()}
	s.announced = false
	return nil
}

func (s *Session) authURL(p *login) (string, error) {
	endpoint := s.AuthEndpoint
	if endpoint == "" {
		endpoint = defaultAuth
	}
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("client_id", s.ClientID)
	q.Set("redirect_uri", s.RedirectURI)
	q.Set("response_type", "code")
	q.Set("scope", calendarScope)
	q.Set("access_type", "offline")
	q.Set("prompt", "consent")
	q.Set("state", p.state)
	q.Set("code_challenge", codeChallenge(p.verifier))
	q.Set("code_challenge_method", "S256")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (s *Session) exchange(ctx context.Context, form url.Values) (tokenResponse, error) {
	endpoint := s.TokenURL
	if endpoint == "" {
		endpoint = defaultToken
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return tokenResponse{}, errors.New("the sign-in request could not be created")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.http().Do(req)
	if err != nil {
		return tokenResponse{}, errors.New("the sign-in server could not be reached")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return tokenResponse{}, errors.New("the sign-in response could not be read")
	}
	var token tokenResponse
	if err := json.Unmarshal(body, &token); err != nil {
		return tokenResponse{}, errors.New("the sign-in response was not understood")
	}
	if token.Error == "invalid_grant" {
		s.forget()
		return tokenResponse{}, &SignInError{Text: "Google rejected the saved sign-in. Approve the link again."}
	}
	if token.Error != "" || resp.StatusCode != http.StatusOK || token.AccessToken == "" {
		return tokenResponse{}, &SignInError{Text: "Google did not accept that code. Paste the full address from the browser bar."}
	}
	return token, nil
}

func (s *Session) accessToken(ctx context.Context) (string, error) {
	s.load()
	if s.refresh == "" {
		return "", &SignInError{Text: "Sign in with Google"}
	}
	if s.access != "" && s.now().Before(s.expiry.Add(-time.Minute)) {
		return s.access, nil
	}
	token, err := s.exchange(ctx, url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {s.refresh},
		"client_id":     {s.ClientID},
		"client_secret": {s.ClientSecret},
	})
	if err != nil {
		return "", err
	}
	s.access = token.AccessToken
	s.expiry = s.now().Add(time.Duration(token.ExpiresIn) * time.Second)
	if token.RefreshToken != "" {
		s.refresh = token.RefreshToken
		if err := saveRefreshToken(s.TokenPath, s.refresh); err != nil {
			return "", errors.New("the sign-in could not be saved")
		}
	}
	return s.access, nil
}

func (s *Session) forget() {
	s.refresh = ""
	s.access = ""
	s.expiry = time.Time{}
	_ = deleteRefreshToken(s.TokenPath)
}

func (s *Session) load() {
	if s.loaded {
		return
	}
	s.loaded = true
	token, err := loadRefreshToken(s.TokenPath)
	if err != nil || token == "" {
		return
	}
	s.refresh = token
}

func (s *Session) http() *http.Client {
	if s.HTTP != nil {
		return s.HTTP
	}
	return &http.Client{Timeout: 15 * time.Second}
}

func (s *Session) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func parsePaste(paste string) (code, state string, hasState bool, err error) {
	paste = strings.TrimSpace(paste)
	if paste == "" {
		return "", "", false, &SignInError{Text: "Paste the address from the browser bar, or the code itself."}
	}
	if strings.Contains(paste, "://") || strings.HasPrefix(paste, "http") {
		parsed, err := url.Parse(paste)
		if err != nil {
			return "", "", false, &SignInError{Text: "That address could not be read. Paste the full browser address."}
		}
		q := parsed.Query()
		if q.Get("error") != "" {
			return "", "", false, &SignInError{Text: "Google did not approve the sign-in. Open the link and allow calendar access."}
		}
		code = q.Get("code")
		state = q.Get("state")
		hasState = state != ""
		if code == "" {
			return "", "", false, &SignInError{Text: "That address has no code. Paste the full browser address."}
		}
		return code, state, hasState, nil
	}
	return paste, "", false, nil
}

func randomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

func codeChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Error        string `json:"error"`
}
