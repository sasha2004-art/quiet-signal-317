package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/db"
)

var (
	ErrUserExists   = errors.New("пользователь с таким логином уже существует")
	ErrUserNotFound = errors.New("пользователь не найден")
	ErrInvalidPass  = errors.New("неверный пароль")
	ErrInvalidInput = errors.New("некорректные данные для регистрации")
	ErrUnauthorized = errors.New("требуется авторизация")
)

type User = db.User

type Service struct {
	mu    sync.RWMutex
	store *db.Store
	now   func() time.Time
}

func New(store *db.Store) *Service {
	if store == nil {
		var err error
		store, err = db.New(":memory:")
		if err != nil {
			panic(fmt.Sprintf("failed to init sqlite db: %v", err))
		}
	}
	return &Service{
		store: store,
		now:   time.Now,
	}
}

func hashPassword(password string) string {
	h := sha256.Sum256([]byte("salt_qs317_" + password))
	return hex.EncodeToString(h[:])
}

func (s *Service) Register(username, password, name string) (*User, string, error) {
	username = strings.TrimSpace(strings.ToLower(username))
	name = strings.TrimSpace(name)
	if username == "" || len(username) < 3 || password == "" || name == "" {
		return nil, "", ErrInvalidInput
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.store.GetUserByUsername(username); err == nil {
		return nil, "", ErrUserExists
	}

	userID := fmt.Sprintf("u_%d", s.now().UnixNano())
	u := &User{
		ID:        userID,
		Username:  username,
		Password:  hashPassword(password),
		Name:      name,
		CreatedAt: s.now(),
	}

	if err := s.store.SaveUser(u); err != nil {
		return nil, "", fmt.Errorf("save user: %w", err)
	}

	token := fmt.Sprintf("sess_%d_%s", s.now().UnixNano(), username)
	if err := s.store.SaveSession(token, userID); err != nil {
		return nil, "", fmt.Errorf("save session: %w", err)
	}

	return u, token, nil
}

func (s *Service) Login(username, password string) (*User, string, error) {
	username = strings.TrimSpace(strings.ToLower(username))
	s.mu.Lock()
	defer s.mu.Unlock()

	u, err := s.store.GetUserByUsername(username)
	if err != nil {
		return nil, "", ErrUserNotFound
	}

	if u.Password != hashPassword(password) {
		return nil, "", ErrInvalidPass
	}

	token := fmt.Sprintf("sess_%d_%s", s.now().UnixNano(), username)
	if err := s.store.SaveSession(token, u.ID); err != nil {
		return nil, "", fmt.Errorf("save session: %w", err)
	}
	return u, token, nil
}

func (s *Service) GetByToken(token string) (*User, bool) {
	if token == "" {
		return nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, err := s.store.GetUserByToken(token)
	if err != nil {
		return nil, false
	}
	return u, true
}

func (s *Service) FindByUsername(username string) (*User, bool) {
	username = strings.TrimSpace(strings.ToLower(username))
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, err := s.store.GetUserByUsername(username)
	if err != nil {
		return nil, false
	}
	return u, true
}

func (s *Service) ListUsers() []*User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users, err := s.store.ListUsers()
	if err != nil {
		return nil
	}
	return users
}

func (s *Service) Store() *db.Store {
	return s.store
}
