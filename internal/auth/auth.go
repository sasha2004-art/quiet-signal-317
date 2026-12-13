package auth

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	defaultSessionTTL = 30 * 24 * time.Hour
	defaultPendingTTL = 10 * time.Minute
	maxNameRunes      = 24
)

var ErrInvalidState = errors.New("auth: invalid or expired state")

type Account struct {
	ID        string
	Login     string
	Name      string
	AvatarURL string
	CreatedAt time.Time
}

type Session struct {
	ID        string
	AccountID string
	ExpiresAt time.Time
}

type PendingAuth struct {
	State        string
	CodeVerifier string
	ReturnTo     string
	ExpiresAt    time.Time
}

type Config struct {
	OAuth      OAuthConfig
	SessionTTL time.Duration
	PendingTTL time.Duration
	Now        func() time.Time
}

// Service — OAuth-вход и серверные сессии. Токены Яндекса живут только
// внутри Finish и никуда не сохраняются.
type Service struct {
	oauth      *OAuthClient
	sessionTTL time.Duration
	pendingTTL time.Duration
	now        func() time.Time

	mu       sync.Mutex
	accounts map[string]Account // Account.ID -> Account
	sessions map[string]Session // Session.ID -> Session
	pending  map[string]PendingAuth
}

func NewService(cfg Config) (*Service, error) {
	oauth, err := NewOAuthClient(cfg.OAuth)
	if err != nil {
		return nil, err
	}
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = defaultSessionTTL
	}
	if cfg.PendingTTL <= 0 {
		cfg.PendingTTL = defaultPendingTTL
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	return &Service{
		oauth:      oauth,
		sessionTTL: cfg.SessionTTL,
		pendingTTL: cfg.PendingTTL,
		now:        cfg.Now,
		accounts:   make(map[string]Account),
		sessions:   make(map[string]Session),
		pending:    make(map[string]PendingAuth),
	}, nil
}

func (s *Service) SessionTTL() time.Duration { return s.sessionTTL }
func (s *Service) PendingTTL() time.Duration { return s.pendingTTL }

// Begin создаёт state + PKCE и возвращает URL страницы согласия.
func (s *Service) Begin(returnTo string) (string, error) {
	state, err := randomToken(32)
	if err != nil {
		return "", err
	}
	verifier, err := NewCodeVerifier()
	if err != nil {
		return "", err
	}
	now := s.now()
	s.mu.Lock()
	s.pending[state] = PendingAuth{
		State:        state,
		CodeVerifier: verifier,
		ReturnTo:     returnTo,
		ExpiresAt:    now.Add(s.pendingTTL),
	}
	s.mu.Unlock()
	return s.oauth.AuthorizeURL(state, CodeChallenge(verifier)), nil
}

// Finish обменивает code на токен, забирает профиль, создаёт аккаунт и сессию.
func (s *Service) Finish(ctx context.Context, code, state string) (Session, Account, string, error) {
	s.mu.Lock()
	pending, ok := s.pending[state]
	delete(s.pending, state)
	s.mu.Unlock()
	if !ok || s.now().After(pending.ExpiresAt) {
		return Session{}, Account{}, "", ErrInvalidState
	}

	token, err := s.oauth.Exchange(ctx, code, pending.CodeVerifier)
	if err != nil {
		return Session{}, Account{}, "", err
	}
	info, err := s.oauth.UserInfo(ctx, token.AccessToken)
	if err != nil {
		return Session{}, Account{}, "", err
	}

	account := accountFromUserInfo(info, s.now())
	sessionID, err := randomToken(32)
	if err != nil {
		return Session{}, Account{}, "", err
	}

	now := s.now()
	s.mu.Lock()
	if existing, exists := s.accounts[account.ID]; exists {
		account.CreatedAt = existing.CreatedAt
	}
	s.accounts[account.ID] = account
	session := Session{
		ID:        sessionID,
		AccountID: account.ID,
		ExpiresAt: now.Add(s.sessionTTL),
	}
	s.sessions[session.ID] = session
	s.mu.Unlock()

	return session, account, pending.ReturnTo, nil
}

func (s *Service) AccountBySession(id string) (Account, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	session, ok := s.sessions[id]
	if !ok {
		return Account{}, false
	}
	if s.now().After(session.ExpiresAt) {
		delete(s.sessions, id)
		return Account{}, false
	}
	account, ok := s.accounts[session.AccountID]
	return account, ok
}

// Accounts возвращает аккаунты, известные сервису (для списка инвайтов).
func (s *Service) Accounts() []Account {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Account, 0, len(s.accounts))
	for _, account := range s.accounts {
		out = append(out, account)
	}
	return out
}

// FindByLogin ищет аккаунт по логину Яндекса без учёта регистра.
func (s *Service) FindByLogin(login string) (Account, bool) {
	login = strings.ToLower(strings.TrimSpace(login))
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, account := range s.accounts {
		if strings.ToLower(account.Login) == login {
			return account, true
		}
	}
	return Account{}, false
}

func (s *Service) Logout(id string) {
	s.mu.Lock()
	delete(s.sessions, id)
	s.mu.Unlock()
}

// GC удаляет просроченные сессии и pending-записи.
func (s *Service) GC() {
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, session := range s.sessions {
		if now.After(session.ExpiresAt) {
			delete(s.sessions, id)
		}
	}
	for state, pending := range s.pending {
		if now.After(pending.ExpiresAt) {
			delete(s.pending, state)
		}
	}
}

func accountFromUserInfo(info UserInfo, now time.Time) Account {
	name := firstNonEmpty(
		strings.TrimSpace(info.DisplayName),
		strings.TrimSpace(info.RealName),
		strings.TrimSpace(strings.Join([]string{info.FirstName, info.LastName}, " ")),
		strings.TrimSpace(info.Login),
		"Игрок",
	)
	name = truncateRunes(name, maxNameRunes)

	avatar := ""
	if !info.IsAvatarEmpty && info.DefaultAvatarID != "" {
		avatar = "https://avatars.yandex.net/get-yapic/" + url.PathEscape(info.DefaultAvatarID) + "/islands-200"
	}

	return Account{
		ID:        info.ID,
		Login:     info.Login,
		Name:      name,
		AvatarURL: avatar,
		CreatedAt: now,
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func truncateRunes(s string, limit int) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) <= limit {
		return string(runes)
	}
	return string(runes[:limit])
}
