package db

import (
	"database/sql"
	"errors"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/auth"
)

// Store реализует auth.Store: аккаунты Яндекс ID и серверные сессии
// переживают перезапуск сервера.
var _ auth.Store = (*Store)(nil)

func (s *Store) SaveAccount(account auth.Account) error {
	login := account.Login
	if login == "" {
		login = account.ID
	}
	createdAt := account.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now()
	}
	_, err := s.db.Exec(
		`INSERT INTO users (id, username, password, name, created_at, avatar_url)
		 VALUES (?, ?, '', ?, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET
		 username=excluded.username,
		 name=excluded.name,
		 avatar_url=excluded.avatar_url`,
		account.ID, login, account.Name, createdAt, account.AvatarURL,
	)
	return err
}

func (s *Store) GetAccount(id string) (auth.Account, bool, error) {
	var account auth.Account
	err := s.db.QueryRow(
		`SELECT id, username, name, avatar_url, created_at FROM users WHERE id = ?`,
		id,
	).Scan(&account.ID, &account.Login, &account.Name, &account.AvatarURL, &account.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.Account{}, false, nil
	}
	if err != nil {
		return auth.Account{}, false, err
	}
	return account, true, nil
}

func (s *Store) ListAccounts() ([]auth.Account, error) {
	rows, err := s.db.Query(`SELECT id, username, name, avatar_url, created_at FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []auth.Account
	for rows.Next() {
		var account auth.Account
		if err := rows.Scan(&account.ID, &account.Login, &account.Name, &account.AvatarURL, &account.CreatedAt); err != nil {
			return out, err
		}
		out = append(out, account)
	}
	return out, rows.Err()
}

func (s *Store) SaveSession(session auth.Session) error {
	_, err := s.db.Exec(
		`INSERT INTO sessions (token, user_id, created_at, expires_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT(token) DO UPDATE SET
		 user_id=excluded.user_id,
		 expires_at=excluded.expires_at`,
		session.ID, session.AccountID, time.Now(), session.ExpiresAt,
	)
	return err
}

func (s *Store) GetSession(id string) (auth.Session, bool, error) {
	var session auth.Session
	var expires sql.NullTime
	err := s.db.QueryRow(
		`SELECT token, user_id, expires_at FROM sessions WHERE token = ?`,
		id,
	).Scan(&session.ID, &session.AccountID, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return auth.Session{}, false, nil
	}
	if err != nil {
		return auth.Session{}, false, err
	}
	if expires.Valid {
		session.ExpiresAt = expires.Time
	}
	return session, true, nil
}

func (s *Store) ListSessions() ([]auth.Session, error) {
	rows, err := s.db.Query(`SELECT token, user_id, expires_at FROM sessions`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []auth.Session
	for rows.Next() {
		var session auth.Session
		var expires sql.NullTime
		if err := rows.Scan(&session.ID, &session.AccountID, &expires); err != nil {
			return out, err
		}
		if expires.Valid {
			session.ExpiresAt = expires.Time
		}
		out = append(out, session)
	}
	return out, rows.Err()
}

func (s *Store) DeleteSession(id string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, id)
	return err
}

func (s *Store) DeleteExpiredSessions(before time.Time) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE expires_at IS NOT NULL AND expires_at < ?`, before)
	return err
}
