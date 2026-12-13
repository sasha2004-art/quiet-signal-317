package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

func newFakeOAuth(t *testing.T, challenge *string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			if err := r.ParseForm(); err != nil {
				t.Errorf("parse form: %v", err)
			}
			if got := r.Form.Get("grant_type"); got != "authorization_code" {
				t.Errorf("grant_type = %q", got)
			}
			if got := r.Form.Get("code"); got != "code-1" {
				t.Errorf("code = %q", got)
			}
			if got := r.Form.Get("client_id"); got != "client" {
				t.Errorf("client_id = %q", got)
			}
			if got := r.Form.Get("client_secret"); got != "secret" {
				t.Errorf("client_secret = %q", got)
			}
			if got := CodeChallenge(r.Form.Get("code_verifier")); got != *challenge {
				t.Errorf("code_challenge = %q, want %q", got, *challenge)
			}
			writeJSON(t, w, map[string]any{
				"access_token":  "token-1",
				"token_type":    "bearer",
				"expires_in":    3600,
				"refresh_token": "refresh-1",
			})
		case "/info":
			if got := r.Header.Get("Authorization"); got != "OAuth token-1" {
				t.Errorf("authorization = %q", got)
			}
			writeJSON(t, w, map[string]any{
				"id":                "1000034426",
				"login":             "ivan",
				"display_name":      "Иван",
				"is_avatar_empty":   false,
				"default_avatar_id": "131652443",
			})
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encode: %v", err)
	}
}

func TestServiceBeginFinish(t *testing.T) {
	t.Parallel()

	var challenge string
	srv := newFakeOAuth(t, &challenge)
	defer srv.Close()

	svc, err := NewService(Config{
		OAuth: OAuthConfig{
			ClientID:     "client",
			ClientSecret: "secret",
			RedirectURI:  "http://localhost/callback",
			AuthorizeURL: srv.URL + "/authorize",
			TokenURL:     srv.URL + "/token",
			UserInfoURL:  srv.URL + "/info",
		},
		SessionTTL: time.Hour,
		PendingTTL: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}

	redirect, err := svc.Begin("/?room=ABC")
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(redirect)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("client_id") != "client" {
		t.Fatalf("client_id = %q", q.Get("client_id"))
	}
	if q.Get("redirect_uri") != "http://localhost/callback" {
		t.Fatalf("redirect_uri = %q", q.Get("redirect_uri"))
	}
	if q.Get("scope") != "login:info login:avatar" {
		t.Fatalf("scope = %q", q.Get("scope"))
	}
	if q.Get("code_challenge_method") != "S256" {
		t.Fatalf("challenge method = %q", q.Get("code_challenge_method"))
	}
	state := q.Get("state")
	challenge = q.Get("code_challenge")
	if state == "" || challenge == "" {
		t.Fatal("state or challenge is empty")
	}

	session, account, returnTo, err := svc.Finish(context.Background(), "code-1", state)
	if err != nil {
		t.Fatal(err)
	}
	if returnTo != "/?room=ABC" {
		t.Fatalf("returnTo = %q", returnTo)
	}
	if session.ID == "" || session.AccountID != "1000034426" {
		t.Fatalf("session = %+v", session)
	}
	if account.Name != "Иван" {
		t.Fatalf("account.Name = %q", account.Name)
	}
	if account.AvatarURL != "https://avatars.yandex.net/get-yapic/131652443/islands-200" {
		t.Fatalf("avatar = %q", account.AvatarURL)
	}

	got, ok := svc.AccountBySession(session.ID)
	if !ok || got.ID != account.ID {
		t.Fatalf("AccountBySession = %+v, %v", got, ok)
	}

	svc.Logout(session.ID)
	if _, ok := svc.AccountBySession(session.ID); ok {
		t.Fatal("session still valid after logout")
	}
}

func TestFinishRejectsUnknownState(t *testing.T) {
	t.Parallel()

	svc, err := NewService(Config{
		OAuth: OAuthConfig{
			ClientID:     "client",
			ClientSecret: "secret",
			RedirectURI:  "http://localhost/callback",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, _, err = svc.Finish(context.Background(), "code", "unknown")
	if !errors.Is(err, ErrInvalidState) {
		t.Fatalf("err = %v, want ErrInvalidState", err)
	}
}

func TestPendingExpires(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	svc, err := NewService(Config{
		OAuth: OAuthConfig{
			ClientID:     "client",
			ClientSecret: "secret",
			RedirectURI:  "http://localhost/callback",
		},
		PendingTTL: time.Minute,
		Now:        func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	redirect, err := svc.Begin("/")
	if err != nil {
		t.Fatal(err)
	}
	state := mustQuery(t, redirect).Get("state")
	now = now.Add(2 * time.Minute)
	_, _, _, err = svc.Finish(context.Background(), "code", state)
	if !errors.Is(err, ErrInvalidState) {
		t.Fatalf("err = %v, want ErrInvalidState", err)
	}
}

func TestSessionExpires(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	var challenge string
	srv := newFakeOAuth(t, &challenge)
	defer srv.Close()

	svc, err := NewService(Config{
		OAuth: OAuthConfig{
			ClientID:     "client",
			ClientSecret: "secret",
			RedirectURI:  "http://localhost/callback",
			AuthorizeURL: srv.URL + "/authorize",
			TokenURL:     srv.URL + "/token",
			UserInfoURL:  srv.URL + "/info",
		},
		SessionTTL: time.Hour,
		Now:        func() time.Time { return now },
	})
	if err != nil {
		t.Fatal(err)
	}
	redirect, err := svc.Begin("/")
	if err != nil {
		t.Fatal(err)
	}
	q := mustQuery(t, redirect)
	state := q.Get("state")
	challenge = q.Get("code_challenge")
	session, _, _, err := svc.Finish(context.Background(), "code-1", state)
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(2 * time.Hour)
	if _, ok := svc.AccountBySession(session.ID); ok {
		t.Fatal("expired session is still valid")
	}
}

func TestAccountNameFallbackAndTruncate(t *testing.T) {
	t.Parallel()

	now := time.Now()
	account := accountFromUserInfo(UserInfo{
		ID:        "1",
		Login:     "ivan",
		FirstName: "Иван",
		LastName:  "Иванов",
	}, now)
	if account.Name != "Иван Иванов" {
		t.Fatalf("name = %q", account.Name)
	}
	long := accountFromUserInfo(UserInfo{
		ID:          "2",
		DisplayName: strings.Repeat("я", 40),
	}, now)
	if got := len([]rune(long.Name)); got != 24 {
		t.Fatalf("name length = %d, want 24", got)
	}
}

func mustQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query()
}

type memStore struct {
	mu       sync.Mutex
	accounts map[string]Account
	sessions map[string]Session
}

func newMemStore() *memStore {
	return &memStore{accounts: map[string]Account{}, sessions: map[string]Session{}}
}

func (m *memStore) SaveAccount(account Account) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.accounts[account.ID] = account
	return nil
}

func (m *memStore) GetAccount(id string) (Account, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	account, ok := m.accounts[id]
	return account, ok, nil
}

func (m *memStore) ListAccounts() ([]Account, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Account, 0, len(m.accounts))
	for _, account := range m.accounts {
		out = append(out, account)
	}
	return out, nil
}

func (m *memStore) SaveSession(session Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[session.ID] = session
	return nil
}

func (m *memStore) GetSession(id string) (Session, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session, ok := m.sessions[id]
	return session, ok, nil
}

func (m *memStore) ListSessions() ([]Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]Session, 0, len(m.sessions))
	for _, session := range m.sessions {
		out = append(out, session)
	}
	return out, nil
}

func (m *memStore) DeleteSession(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.sessions, id)
	return nil
}

func (m *memStore) DeleteExpiredSessions(before time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, session := range m.sessions {
		if session.ExpiresAt.Before(before) {
			delete(m.sessions, id)
		}
	}
	return nil
}

func TestSessionSurvivesServiceRestart(t *testing.T) {
	t.Parallel()

	store := newMemStore()
	var challenge string
	srv := newFakeOAuth(t, &challenge)
	defer srv.Close()

	oauth := OAuthConfig{
		ClientID:     "client",
		ClientSecret: "secret",
		RedirectURI:  "http://localhost/callback",
		AuthorizeURL: srv.URL + "/authorize",
		TokenURL:     srv.URL + "/token",
		UserInfoURL:  srv.URL + "/info",
	}
	first, err := NewService(Config{OAuth: oauth, SessionTTL: time.Hour, Store: store})
	if err != nil {
		t.Fatal(err)
	}
	redirect, err := first.Begin("/")
	if err != nil {
		t.Fatal(err)
	}
	q := mustQuery(t, redirect)
	challenge = q.Get("code_challenge")
	session, account, _, err := first.Finish(context.Background(), "code-1", q.Get("state"))
	if err != nil {
		t.Fatal(err)
	}

	// Новый процесс: кэш поднимается из хранилища.
	second, err := NewService(Config{OAuth: oauth, SessionTTL: time.Hour, Store: store})
	if err != nil {
		t.Fatal(err)
	}
	second.LoadCache()
	got, ok := second.AccountBySession(session.ID)
	if !ok || got.ID != account.ID || got.AvatarURL != account.AvatarURL {
		t.Fatalf("session lost after restart: %+v, %v", got, ok)
	}

	// Процесс без LoadCache тоже находит сессию через fallback в БД.
	third, err := NewService(Config{OAuth: oauth, SessionTTL: time.Hour, Store: store})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := third.AccountBySession(session.ID); !ok {
		t.Fatal("session not found via store fallback")
	}

	third.Logout(session.ID)
	if _, ok, _ := store.GetSession(session.ID); ok {
		t.Fatal("logout must delete session from store")
	}
}
