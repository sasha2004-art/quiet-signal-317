package room

import (
	"sync"
	"time"
)

type Manager struct {
	mu              sync.RWMutex
	rooms           map[string]*Room
	ttl             time.Duration
	maxParticipants int
	now             func() time.Time
	persist         Persister
}

func NewManager(ttl time.Duration, maxParticipants int) *Manager {
	if ttl <= 0 {
		ttl = 6 * time.Hour
	}
	if maxParticipants <= 0 || maxParticipants > 64 {
		maxParticipants = maxParticipantsDefault
	}
	return &Manager{
		rooms:           make(map[string]*Room),
		ttl:             ttl,
		maxParticipants: maxParticipants,
		now:             time.Now,
	}
}

const (
	maxParticipantsDefault = 8
	maxPersistentPerHost   = 3
)

func (m *Manager) Create(hostPID, name string, isPersistent bool) (*Room, error) {
	return m.CreateWithAvatar(hostPID, name, "", isPersistent)
}

func (m *Manager) CreateWithAvatar(hostPID, name, avatarURL string, isPersistent bool) (*Room, error) {
	clean, err := SanitizeName(name)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	if isPersistent {
		count := 0
		for _, existing := range m.rooms {
			if persistent, owner := existing.persistentOwner(); persistent && owner == hostPID {
				count++
			}
		}
		if count >= maxPersistentPerHost {
			m.mu.Unlock()
			return nil, ErrTooManyRooms
		}
	}
	for i := 0; i < 10; i++ {
		code, codeErr := NewCode()
		if codeErr != nil {
			m.mu.Unlock()
			return nil, codeErr
		}
		if _, exists := m.rooms[code]; exists {
			continue
		}
		r := newRoomWithAvatar(code, hostPID, clean, avatarURL, m.maxParticipants, isPersistent, m.now)
		r.persist = m.persist
		m.rooms[code] = r
		m.mu.Unlock()
		r.persistNow()
		return r, nil
	}
	m.mu.Unlock()
	return nil, ErrRoomNotFound
}

func (m *Manager) Get(code string) (*Room, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.rooms[code]
	if !ok {
		return nil, ErrRoomNotFound
	}
	return r, nil
}

func (m *Manager) Delete(code string) {
	m.mu.Lock()
	_, existed := m.rooms[code]
	delete(m.rooms, code)
	persist := m.persist
	m.mu.Unlock()

	if existed && persist != nil {
		persist.Delete(code)
	}
}

func (m *Manager) GC() int {
	now := m.now()
	m.mu.Lock()
	removed := make([]string, 0)
	for code, r := range m.rooms {
		// Открытые SSE-потоки держат комнату живой даже без команд.
		if r.Streams() > 0 {
			continue
		}
		if !r.isPersistent && now.Sub(r.idleSince()) > m.ttl {
			delete(m.rooms, code)
			removed = append(removed, code)
		}
	}
	persist := m.persist
	m.mu.Unlock()

	if persist != nil {
		for _, code := range removed {
			persist.Delete(code)
		}
	}
	return len(removed)
}

func (m *Manager) Stats() (rooms, streams int) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rooms = len(m.rooms)
	for _, r := range m.rooms {
		streams += r.Streams()
	}
	return rooms, streams
}

func (m *Manager) IsUserBusyInOtherRoom(targetUsername, currentRoomCode string) bool {
	if targetUsername == "" {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	for code, r := range m.rooms {
		if code == currentRoomCode {
			continue
		}
		if r.ContainsUser(targetUsername) {
			return true
		}
	}
	return false
}

func (m *Manager) RestorePersistentRoom(code, hostPID, name, gameID string) *Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	if existing, ok := m.rooms[code]; ok {
		return existing
	}
	r := newRoom(code, hostPID, name, m.maxParticipants, true, m.now)
	if gameID != "" {
		r.gameID = gameID
	}
	r.persist = m.persist
	m.rooms[code] = r
	return r
}

func (m *Manager) TTL() time.Duration {
	return m.ttl
}

func (m *Manager) MaxParticipants() int {
	return m.maxParticipants
}
