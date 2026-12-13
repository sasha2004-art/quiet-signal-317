package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

type Invite struct {
	ID         string    `json:"id"`
	RoomCode   string    `json:"roomCode"`
	FromPID    string    `json:"fromPid"`
	FromName   string    `json:"fromName"`
	ToUsername string    `json:"toUsername"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"createdAt"`
}

type Store struct {
	db *sql.DB
}

func New(dbPath string) (*Store, error) {
	if dbPath == "" {
		dbPath = "./data/quiet_signal.db"
	}
	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("create db dir: %w", err)
		}
	}

	dsn := dbPath
	if dbPath != ":memory:" {
		dsn += "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)"
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite db: %w", err)
	}
	db.SetMaxOpenConns(1)

	s := &Store{db: db}
	if err := s.init(); err != nil {
		db.Close()
		return nil, fmt.Errorf("init db schema: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) init() error {
	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		name TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS sessions (
		token TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS invites (
		id TEXT PRIMARY KEY,
		room_code TEXT NOT NULL,
		from_pid TEXT NOT NULL,
		from_name TEXT NOT NULL,
		to_username TEXT NOT NULL,
		status TEXT NOT NULL,
		created_at DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS rooms (
		code TEXT PRIMARY KEY,
		host_pid TEXT NOT NULL,
		name TEXT NOT NULL,
		game_id TEXT NOT NULL,
		is_persistent INTEGER NOT NULL,
		created_at DATETIME NOT NULL,
		last_activity DATETIME NOT NULL
	);

	CREATE TABLE IF NOT EXISTS user_game_times (
		pid TEXT NOT NULL,
		game_id TEXT NOT NULL,
		seconds INTEGER NOT NULL,
		PRIMARY KEY(pid, game_id)
	);

	CREATE TABLE IF NOT EXISTS catalog_snapshot (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		payload TEXT NOT NULL,
		updated_at DATETIME NOT NULL
	);
	`
	_, err := s.db.Exec(schema)
	if err != nil {
		return err
	}
	// Миграции для БД, созданных до появления этих полей.
	if err := s.ensureColumn("users", "avatar_url", "TEXT NOT NULL DEFAULT ''"); err != nil {
		return err
	}
	if err := s.ensureColumn("sessions", "expires_at", "DATETIME"); err != nil {
		return err
	}
	_, err = s.db.Exec(roomStateSchema)
	return err
}

func (s *Store) ensureColumn(table, column, ddl string) error {
	rows, err := s.db.Query(`PRAGMA table_info(` + table + `)`)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			cid        int
			name       string
			ctype      string
			notNull    int
			defaultV   any
			primaryKey int
		)
		if err := rows.Scan(&cid, &name, &ctype, &notNull, &defaultV, &primaryKey); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = s.db.Exec(`ALTER TABLE ` + table + ` ADD COLUMN ` + column + ` ` + ddl)
	return err
}

type RoomRecord struct {
	Code         string
	HostPID      string
	Name         string
	GameID       string
	IsPersistent bool
	CreatedAt    time.Time
	LastActivity time.Time
}

func (s *Store) SaveRoom(r RoomRecord) error {
	isP := 0
	if r.IsPersistent {
		isP = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO rooms (code, host_pid, name, game_id, is_persistent, created_at, last_activity)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(code) DO UPDATE SET
		 host_pid=excluded.host_pid, game_id=excluded.game_id, last_activity=excluded.last_activity`,
		r.Code, r.HostPID, r.Name, r.GameID, isP, r.CreatedAt, r.LastActivity,
	)
	return err
}

func (s *Store) ListPersistentRooms() ([]RoomRecord, error) {
	rows, err := s.db.Query(`SELECT code, host_pid, name, game_id, is_persistent, created_at, last_activity FROM rooms WHERE is_persistent = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []RoomRecord
	for rows.Next() {
		var r RoomRecord
		var isP int
		if err := rows.Scan(&r.Code, &r.HostPID, &r.Name, &r.GameID, &isP, &r.CreatedAt, &r.LastActivity); err != nil {
			return nil, err
		}
		r.IsPersistent = isP == 1
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) DeleteRoom(code string) error {
	_, err := s.db.Exec(`DELETE FROM rooms WHERE code = ?`, code)
	return err
}

func (s *Store) SaveUserGameTime(pid, gameID string, seconds int64) error {
	if pid == "" || gameID == "" {
		return nil
	}
	_, err := s.db.Exec(
		`INSERT INTO user_game_times (pid, game_id, seconds) VALUES (?, ?, ?)
		 ON CONFLICT(pid, game_id) DO UPDATE SET seconds = excluded.seconds`,
		pid, gameID, seconds,
	)
	return err
}

func (s *Store) GetUserGameTimes(pid string) (map[string]int64, error) {
	if pid == "" {
		return make(map[string]int64), nil
	}
	rows, err := s.db.Query(`SELECT game_id, seconds FROM user_game_times WHERE pid = ?`, pid)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make(map[string]int64)
	for rows.Next() {
		var gID string
		var secs int64
		if err := rows.Scan(&gID, &secs); err != nil {
			return nil, err
		}
		out[gID] = secs
	}
	return out, rows.Err()
}

func (s *Store) SaveUser(u *User) error {
	_, err := s.db.Exec(
		`INSERT INTO users (id, username, password, name, created_at) VALUES (?, ?, ?, ?, ?)`,
		u.ID, strings.ToLower(u.Username), u.Password, u.Name, u.CreatedAt,
	)
	return err
}

func (s *Store) GetUserByUsername(username string) (*User, error) {
	row := s.db.QueryRow(`SELECT id, username, password, name, created_at FROM users WHERE username = ?`, strings.ToLower(username))
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Name, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) GetUserByID(userID string) (*User, error) {
	row := s.db.QueryRow(`SELECT id, username, password, name, created_at FROM users WHERE id = ?`, userID)
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Name, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) ListUsers() ([]*User, error) {
	rows, err := s.db.Query(`SELECT id, username, password, name, created_at FROM users ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Password, &u.Name, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &u)
	}
	return out, rows.Err()
}

func (s *Store) GetUserByToken(token string) (*User, error) {
	row := s.db.QueryRow(
		`SELECT u.id, u.username, u.password, u.name, u.created_at
		 FROM sessions s JOIN users u ON s.user_id = u.id
		 WHERE s.token = ?`,
		token,
	)
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.Password, &u.Name, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Store) SaveInvite(inv *Invite) error {
	_, err := s.db.Exec(
		`INSERT INTO invites (id, room_code, from_pid, from_name, to_username, status, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		inv.ID, inv.RoomCode, inv.FromPID, inv.FromName, strings.ToLower(inv.ToUsername), inv.Status, inv.CreatedAt,
	)
	return err
}

func (s *Store) GetPendingInvites(toUsername string) ([]*Invite, error) {
	rows, err := s.db.Query(
		`SELECT id, room_code, from_pid, from_name, to_username, status, created_at
		 FROM invites WHERE to_username = ? AND status = 'pending' ORDER BY created_at DESC`,
		strings.ToLower(toUsername),
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Invite
	for rows.Next() {
		var inv Invite
		if err := rows.Scan(&inv.ID, &inv.RoomCode, &inv.FromPID, &inv.FromName, &inv.ToUsername, &inv.Status, &inv.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, &inv)
	}
	return out, rows.Err()
}

func (s *Store) DismissInvite(inviteID string) error {
	_, err := s.db.Exec(`UPDATE invites SET status = 'dismissed' WHERE id = ?`, inviteID)
	return err
}

// DismissInviteForUser закрывает инвайт только его получателю.
func (s *Store) DismissInviteForUser(inviteID, username string) (bool, error) {
	res, err := s.db.Exec(
		`UPDATE invites SET status = 'dismissed' WHERE id = ? AND to_username = ? AND status = 'pending'`,
		inviteID, strings.ToLower(strings.TrimSpace(username)),
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// AcceptInvitesForRoom помечает инвайты принятыми после успешного join:
// даже если клиент не отправил dismiss, модалка не вернётся после F5.
func (s *Store) AcceptInvitesForRoom(username, roomCode string) error {
	_, err := s.db.Exec(
		`UPDATE invites SET status = 'accepted'
		 WHERE to_username = ? AND room_code = ? AND status = 'pending'`,
		strings.ToLower(strings.TrimSpace(username)), strings.ToUpper(strings.TrimSpace(roomCode)),
	)
	return err
}
