package db

import (
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

const roomStateSchema = `
CREATE TABLE IF NOT EXISTS room_states (
	code TEXT PRIMARY KEY,
	state TEXT NOT NULL,
	is_persistent INTEGER NOT NULL DEFAULT 0,
	updated_at DATETIME NOT NULL
);
`

// SaveRoomStates пишет снапшоты комнат одной транзакцией.
func (s *Store) SaveRoomStates(states []room.State) error {
	if len(states) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(
		`INSERT INTO room_states (code, state, is_persistent, updated_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(code) DO UPDATE SET
		 state=excluded.state,
		 is_persistent=excluded.is_persistent,
		 updated_at=excluded.updated_at`,
	)
	if err != nil {
		return err
	}
	defer stmt.Close()

	now := time.Now()
	for _, state := range states {
		if state.Code == "" {
			continue
		}
		raw, err := json.Marshal(state)
		if err != nil {
			return err
		}
		isPersistent := 0
		if state.IsPersistent {
			isPersistent = 1
		}
		if _, err := stmt.Exec(state.Code, string(raw), isPersistent, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) DeleteRoomState(code string) error {
	_, err := s.db.Exec(`DELETE FROM room_states WHERE code = ?`, code)
	return err
}

// LoadRoomStates возвращает все сохранённые комнаты.
func (s *Store) LoadRoomStates() ([]room.StateRecord, error) {
	rows, err := s.db.Query(`SELECT state, updated_at FROM room_states`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []room.StateRecord
	for rows.Next() {
		var raw string
		var updated time.Time
		if err := rows.Scan(&raw, &updated); err != nil {
			return out, err
		}
		var state room.State
		if err := json.Unmarshal([]byte(raw), &state); err != nil {
			slog.Warn("db.room_state.decode", "err", err)
			continue
		}
		out = append(out, room.StateRecord{State: state, UpdatedAt: updated})
	}
	return out, rows.Err()
}

// DeleteOldRoomStates удаляет просроченные непостоянные комнаты.
func (s *Store) DeleteOldRoomStates(before time.Time) (int64, error) {
	res, err := s.db.Exec(
		`DELETE FROM room_states WHERE is_persistent = 0 AND updated_at < ?`,
		before,
	)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

// RoomStateWriter — асинхронный писатель состояния комнат.
// Комнаты не ждут диск: Save только копирует снапшот в память,
// фоновая горутина с дебаунсом пишет последнее состояние пачкой.
type RoomStateWriter struct {
	store *Store
	log   *slog.Logger

	mu      sync.Mutex
	states  map[string]room.State
	deletes map[string]struct{}

	wake chan struct{}
	done chan struct{}
	once sync.Once
	wg   sync.WaitGroup
}

func NewRoomStateWriter(store *Store, log *slog.Logger) *RoomStateWriter {
	if log == nil {
		log = slog.Default()
	}
	w := &RoomStateWriter{
		store:   store,
		log:     log,
		states:  make(map[string]room.State),
		deletes: make(map[string]struct{}),
		wake:    make(chan struct{}, 1),
		done:    make(chan struct{}),
	}
	w.wg.Add(1)
	go w.loop()
	return w
}

func (w *RoomStateWriter) Save(state room.State) {
	if state.Code == "" {
		return
	}
	w.mu.Lock()
	w.states[state.Code] = state
	delete(w.deletes, state.Code)
	w.mu.Unlock()
	w.signal()
}

func (w *RoomStateWriter) Delete(code string) {
	if code == "" {
		return
	}
	w.mu.Lock()
	delete(w.states, code)
	w.deletes[code] = struct{}{}
	w.mu.Unlock()
	w.signal()
}

func (w *RoomStateWriter) signal() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *RoomStateWriter) loop() {
	defer w.wg.Done()
	const debounce = 150 * time.Millisecond

	for {
		select {
		case <-w.wake:
		case <-w.done:
			w.flush()
			return
		}

		timer := time.NewTimer(debounce)
		select {
		case <-timer.C:
		case <-w.done:
			timer.Stop()
			w.flush()
			return
		}
		w.flush()
	}
}

func (w *RoomStateWriter) flush() {
	w.mu.Lock()
	states := make([]room.State, 0, len(w.states))
	for _, state := range w.states {
		states = append(states, state)
	}
	deletes := make([]string, 0, len(w.deletes))
	for code := range w.deletes {
		deletes = append(deletes, code)
	}
	w.states = make(map[string]room.State)
	w.deletes = make(map[string]struct{})
	w.mu.Unlock()

	if len(states) == 0 && len(deletes) == 0 {
		return
	}
	if err := w.store.SaveRoomStates(states); err != nil {
		w.log.Error("db.rooms.save", "count", len(states), "err", err)
	}
	for _, code := range deletes {
		if err := w.store.DeleteRoomState(code); err != nil {
			w.log.Error("db.rooms.delete", "code", code, "err", err)
		}
	}
}

// Close сбрасывает накопленные изменения на диск и останавливает горутину.
func (w *RoomStateWriter) Close() {
	w.once.Do(func() {
		close(w.done)
		w.wg.Wait()
	})
}
