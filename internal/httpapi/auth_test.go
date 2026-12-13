package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/auth"
	"github.com/sasha2004-art/quiet-signal-317/internal/catalog"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

func TestAuthFlowAndAccountSnapshot(t *testing.T) {
	var challenge string
	oauthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			_ = r.ParseForm()
			if got := auth.CodeChallenge(r.Form.Get("code_verifier")); got != challenge {
				t.Errorf("code_challenge = %q, want %q", got, challenge)
			}
			writeTestJSON(t, w, map[string]any{
				"access_token": "token-1",
				"token_type":   "bearer",
				"expires_in":   3600,
			})
		case "/info":
			if got := r.Header.Get("Authorization"); got != "OAuth token-1" {
				t.Errorf("authorization = %q", got)
			}
			writeTestJSON(t, w, map[string]any{
				"id":                "1000034426",
				"login":             "ivan",
				"display_name":      "Иван",
				"is_avatar_empty":   false,
				"default_avatar_id": "131652443",
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer oauthSrv.Close()

	svc, err := auth.NewService(auth.Config{
		OAuth: auth.OAuthConfig{
			ClientID:     "client",
			ClientSecret: "secret",
			RedirectURI:  "http://localhost/callback",
			AuthorizeURL: oauthSrv.URL + "/authorize",
			TokenURL:     oauthSrv.URL + "/token",
			UserInfoURL:  oauthSrv.URL + "/info",
		},
		SessionTTL: time.Hour,
	})
	if err != nil {
		t.Fatal(err)
	}
	cat, err := catalog.New()
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(room.NewManager(time.Hour, 8), cat, Config{
		AllowedOrigins: []string{"http://test.local"},
		RateLimitRPS:   1000,
		DBPath:         ":memory:",
		Auth:           svc,
	})
	srv := httptest.NewServer(router)
	defer srv.Close()

	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client := &http.Client{
		Jar:     jar,
		Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	resp := mustGet(t, client, srv.URL+"/api/auth/yandex?returnTo=/?room=ABC")
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("auth start = %d", resp.StatusCode)
	}
	loc, err := url.Parse(resp.Header.Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	challenge = loc.Query().Get("code_challenge")
	state := loc.Query().Get("state")
	if challenge == "" || state == "" {
		t.Fatal("empty state or challenge")
	}

	resp = mustGet(t, client, srv.URL+"/api/auth/yandex/callback?code=code-1&state="+url.QueryEscape(state))
	if resp.StatusCode != http.StatusFound {
		t.Fatalf("callback = %d", resp.StatusCode)
	}
	if got := resp.Header.Get("Location"); got != "/?room=ABC" {
		t.Fatalf("callback location = %q", got)
	}
	if !hasCookie(jar, srv.URL, sessionCookie) {
		t.Fatal("sid cookie is not set")
	}

	status, data := doJSON(t, client, http.MethodGet, srv.URL+"/api/me", nil)
	if status != http.StatusOK {
		t.Fatalf("me = %d %s", status, data)
	}
	var me meResponse
	if err := json.Unmarshal(data, &me); err != nil {
		t.Fatal(err)
	}
	if !me.Enabled || !me.Authenticated || me.Account == nil || me.Account.DisplayName != "Иван" {
		t.Fatalf("me = %+v", me)
	}
	if me.Account.AvatarURL != "https://avatars.yandex.net/get-yapic/131652443/islands-200" {
		t.Fatalf("avatar = %q", me.Account.AvatarURL)
	}

	status, data = doJSON(t, client, http.MethodPost, srv.URL+"/api/rooms", map[string]string{"name": ""})
	if status != http.StatusCreated {
		t.Fatalf("create room = %d %s", status, data)
	}
	var snap snapshotDTO
	if err := json.Unmarshal(data, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.You.Account == nil || snap.You.Account.DisplayName != "Иван" {
		t.Fatalf("snapshot you = %+v", snap.You)
	}
	if len(snap.Room.Participants) != 1 {
		t.Fatalf("participants = %d", len(snap.Room.Participants))
	}
	host := snap.Room.Participants[0]
	if host.Name != "Иван" {
		t.Fatalf("host name = %q", host.Name)
	}
	if host.AvatarURL != "https://avatars.yandex.net/get-yapic/131652443/islands-200" {
		t.Fatalf("host avatar = %q", host.AvatarURL)
	}

	status, data = doJSON(t, client, http.MethodPost, srv.URL+"/api/auth/logout", nil)
	if status != http.StatusNoContent {
		t.Fatalf("logout = %d %s", status, data)
	}
	status, data = doJSON(t, client, http.MethodGet, srv.URL+"/api/me", nil)
	if status != http.StatusOK {
		t.Fatalf("me after logout = %d", status)
	}
	me = meResponse{}
	if err := json.Unmarshal(data, &me); err != nil {
		t.Fatal(err)
	}
	if !me.Enabled || me.Authenticated || me.Account != nil {
		t.Fatalf("me after logout = %+v", me)
	}
}

func TestAuthDisabled(t *testing.T) {
	t.Parallel()

	srv, client := newClient(t)
	defer srv.Close()

	status, data := doJSON(t, client, http.MethodGet, srv.URL+"/api/me", nil)
	if status != http.StatusOK {
		t.Fatalf("me = %d %s", status, data)
	}
	var me meResponse
	if err := json.Unmarshal(data, &me); err != nil {
		t.Fatal(err)
	}
	if me.Enabled || me.Authenticated || me.Account != nil {
		t.Fatalf("me = %+v", me)
	}

	status, _ = doJSON(t, client, http.MethodGet, srv.URL+"/api/auth/yandex", nil)
	if status != http.StatusNotFound {
		t.Fatalf("auth start = %d, want 404", status)
	}
}

func TestSafeReturnTo(t *testing.T) {
	t.Parallel()

	tests := map[string]string{
		"":                      "/",
		"/":                     "/",
		"/?room=ABC":            "/?room=ABC",
		"//evil.example":        "/",
		"https://evil.example":  "/",
		"http://evil.example/x": "/",
		"/\\evil.example":       "/",
		"/%2f%2fevil.example":   "/%2f%2fevil.example",
	}
	for input, want := range tests {
		if got := safeReturnTo(input); got != want {
			t.Errorf("safeReturnTo(%q) = %q, want %q", input, got, want)
		}
	}
}

func mustGet(t *testing.T, client *http.Client, endpoint string) *http.Response {
	t.Helper()
	resp, err := client.Get(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
	return resp
}

func writeTestJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("encode: %v", err)
	}
}

func hasCookie(jar http.CookieJar, endpoint, name string) bool {
	u, err := url.Parse(endpoint)
	if err != nil {
		return false
	}
	for _, cookie := range jar.Cookies(u) {
		if cookie.Name == name && cookie.Value != "" {
			return true
		}
	}
	return false
}
