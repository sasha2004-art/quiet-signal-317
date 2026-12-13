package room

import (
	"log/slog"
	"time"
)

// Persister сохраняет состояние комнат между перезапусками сервера.
// Реализация обязана не блокировать вызывающего: сохранение асинхронное,
// последний снапшот комнаты побеждает предыдущий.
type Persister interface {
	Save(state State)
	Delete(code string)
}

// StateRecord — сохранённый снапшот комнаты и время последнего изменения.
type StateRecord struct {
	State     State
	UpdatedAt time.Time
}

// SetPersister включает персистентность. Вызывать до создания комнат.
func (m *Manager) SetPersister(p Persister) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.persist = p
}

// persistNow сохраняет снапшот новой комнаты, которую ещё не видно другим.
func (r *Room) persistNow() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.persistLocked()
}

// persistLocked ставит снапшот в очередь на запись в БД.
// Вызывать только под r.mu: снапшот должен соответствовать мутации.
func (r *Room) persistLocked() {
	if r.persist == nil {
		return
	}
	r.persist.Save(r.snapshotLocked())
}

// RestoreStates поднимает комнаты из БД. Участники помечаются lost:
// SSE-соединений после рестарта нет, статус вернётся при подключении.
// Просроченные непостоянные комнаты не восстанавливаются.
func (m *Manager) RestoreStates(records []StateRecord) int {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := m.now()
	restored := 0
	for _, rec := range records {
		state := rec.State
		if state.Code == "" {
			continue
		}
		if _, exists := m.rooms[state.Code]; exists {
			continue
		}
		if !state.IsPersistent {
			updated := rec.UpdatedAt
			if updated.IsZero() {
				updated = state.CreatedAt
			}
			if now.Sub(updated) > m.ttl {
				continue
			}
		}
		if len(state.Participants) == 0 && !state.IsPersistent {
			continue
		}
		r := m.restoreRoomLocked(state, rec.UpdatedAt)
		if r == nil {
			continue
		}
		m.rooms[state.Code] = r
		restored++
	}
	return restored
}

func (m *Manager) restoreRoomLocked(state State, updatedAt time.Time) *Room {
	gameID := ""
	if state.GameID != nil {
		gameID = *state.GameID
	}
	if updatedAt.IsZero() {
		updatedAt = state.CreatedAt
	}
	if state.Version < 1 {
		state.Version = 1
	}

	r := &Room{
		code:             state.Code,
		version:          state.Version,
		hostPID:          state.HostPID,
		originalHostPID:  state.HostPID,
		gameID:           gameID,
		launch:           state.Launch,
		isPersistent:     state.IsPersistent,
		createdAt:        state.CreatedAt,
		lastActivity:     updatedAt,
		byPID:            make(map[string]*Participant, len(state.Participants)),
		historyGameTimes: make(map[string]map[string]int64),
		chatMessages:     append([]ChatMessage(nil), state.ChatMessages...),
		seq:              state.Seq,
		subs:             make(map[string][]chan Event),
		lostTimers:       make(map[string]*time.Timer),
		lostGrace:        lostGracePeriod,
		maxParticipants:  m.maxParticipants,
		now:              m.now,
		persist:          m.persist,
	}
	r.events = make([]Event, 0, maxEvents)
	if r.createdAt.IsZero() {
		r.createdAt = r.now()
	}
	if r.lastActivity.IsZero() {
		r.lastActivity = r.createdAt
	}

	for i := range state.Participants {
		p := state.Participants[i]
		if p.PID == "" {
			continue
		}
		p.Status = StatusLost
		p.Ready = false
		p.lastSeen = r.now()
		p.commands = newCommandLRU(commandCacheSize)
		if p.GameTimes == nil {
			p.GameTimes = make(map[string]int64)
		}
		p.GameTime = p.GameTimes[r.gameID]
		r.participants = append(r.participants, &p)
		r.byPID[p.PID] = &p
	}

	// Хост должен существовать; иначе передаём роль, как при обычном выходе.
	if r.hostPID == "" || (r.byPID[r.hostPID] == nil && !r.isPersistent) {
		r.transferHostLocked()
	}

	slog.Info("room.restored", "room", r.code, "participants", len(r.participants),
		"version", r.version, "seq", r.seq, "persistent", r.isPersistent)
	return r
}
