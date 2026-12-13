package room

import (
	"sync"
	"time"
)

type Status string

const (
	StatusConnected Status = "connected"
	StatusLost      Status = "lost"
)

type Launch struct {
	LaunchID string    `json:"launchId"`
	At       time.Time `json:"at"`
	GameURL  string    `json:"gameUrl,omitempty"`
}

type Participant struct {
	PID       string    `json:"pid"`
	Name      string    `json:"name"`
	AvatarURL string    `json:"avatarUrl,omitempty"`
	Ready     bool      `json:"ready"`
	Status    Status    `json:"status"`
	JoinedAt  time.Time `json:"joinedAt"`

	lastSeen time.Time
	commands *commandLRU
}

// State — сериализуемое состояние комнаты без мьютексов и подписчиков.
type State struct {
	Code         string        `json:"code"`
	Version      int64         `json:"version"`
	HostPID      string        `json:"hostPid"`
	GameID       *string       `json:"gameId"`
	Launch       *Launch       `json:"launch"`
	CreatedAt    time.Time     `json:"createdAt"`
	Participants []Participant `json:"participants"`
	Seq          int64         `json:"seq"`
}

type Room struct {
	mu sync.Mutex

	code            string
	version         int64
	hostPID         string
	gameID          string
	launch          *Launch
	launchVersion   int64
	createdAt       time.Time
	lastActivity    time.Time
	participants    []*Participant
	byPID           map[string]*Participant
	seq             int64
	events          []Event
	subs            map[string][]chan Event
	maxParticipants int
	now             func() time.Time
}

func newRoom(code, hostPID, hostName string, maxParticipants int, now func() time.Time) *Room {
	return newRoomWithAvatar(code, hostPID, hostName, "", maxParticipants, now)
}

func newRoomWithAvatar(code, hostPID, hostName, hostAvatarURL string, maxParticipants int, now func() time.Time) *Room {
	ts := now()
	r := &Room{
		code:            code,
		version:         1,
		hostPID:         hostPID,
		createdAt:       ts,
		lastActivity:    ts,
		byPID:           make(map[string]*Participant),
		subs:            make(map[string][]chan Event),
		maxParticipants: maxParticipants,
		now:             now,
	}
	p := &Participant{
		PID:       hostPID,
		Name:      hostName,
		AvatarURL: hostAvatarURL,
		Status:    StatusConnected,
		JoinedAt:  ts,
		lastSeen:  ts,
		commands:  newCommandLRU(commandCacheSize),
	}
	r.participants = []*Participant{p}
	r.byPID[hostPID] = p
	r.appendEventLocked(EventRoomCreated, hostPID, map[string]any{
		"code":    code,
		"hostPid": hostPID,
	}, false)
	return r
}

func (r *Room) Code() string {
	return r.code
}

func (r *Room) Snapshot() State {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.snapshotLocked()
}

func (r *Room) snapshotLocked() State {
	participants := make([]Participant, 0, len(r.participants))
	for _, p := range r.participants {
		participants = append(participants, *p)
	}

	var launch *Launch
	if r.launch != nil {
		cp := *r.launch
		launch = &cp
	}
	var gameID *string
	if r.gameID != "" {
		g := r.gameID
		gameID = &g
	}

	return State{
		Code:         r.code,
		Version:      r.version,
		HostPID:      r.hostPID,
		GameID:       gameID,
		Launch:       launch,
		CreatedAt:    r.createdAt,
		Participants: participants,
		Seq:          r.seq,
	}
}

func (r *Room) Join(pid, rawName string) (State, error) {
	return r.JoinWithAvatar(pid, rawName, "")
}

func (r *Room) JoinWithAvatar(pid, rawName, avatarURL string) (State, error) {
	name, err := SanitizeName(rawName)
	if err != nil {
		return State{}, err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	if p := r.byPID[pid]; p != nil {
		changed := false
		if p.Name != name {
			p.Name = name
			changed = true
		}
		if p.AvatarURL != avatarURL {
			p.AvatarURL = avatarURL
			changed = true
		}
		if changed {
			r.version++
			r.appendEventLocked(EventParticipantJoined, pid, map[string]any{"participant": *p}, true)
		}
		return r.snapshotLocked(), nil
	}

	if len(r.participants) >= r.maxParticipants {
		return State{}, ErrRoomFull
	}

	now := r.now()
	p := &Participant{
		PID:       pid,
		Name:      name,
		AvatarURL: avatarURL,
		Status:    StatusConnected,
		JoinedAt:  now,
		lastSeen:  now,
		commands:  newCommandLRU(commandCacheSize),
	}
	r.participants = append(r.participants, p)
	r.byPID[pid] = p
	r.version++
	r.appendEventLocked(EventParticipantJoined, pid, map[string]any{"participant": *p}, true)
	return r.snapshotLocked(), nil
}

// Leave удаляет участника. Возвращает true, если комната опустела.
func (r *Room) Leave(pid string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	idx := -1
	for i, p := range r.participants {
		if p.PID == pid {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false, ErrNotMember
	}

	for _, ch := range r.subs[pid] {
		close(ch)
	}
	delete(r.subs, pid)
	delete(r.byPID, pid)
	r.participants = append(r.participants[:idx], r.participants[idx+1:]...)
	r.version++
	r.appendEventLocked(EventParticipantLeft, pid, map[string]any{"pid": pid}, true)

	if r.hostPID == pid {
		r.transferHostLocked()
	}
	return len(r.participants) == 0, nil
}

func (r *Room) IsEmpty() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.participants) == 0
}

// transferHostLocked передаёт роль самому раннему connected, иначе самому раннему
// из оставшихся. Вызывать только под r.mu.
func (r *Room) transferHostLocked() {
	prev := r.hostPID
	var best *Participant
	for _, p := range r.participants {
		if p.PID == prev {
			continue
		}
		if p.Status != StatusConnected {
			continue
		}
		if best == nil || p.JoinedAt.Before(best.JoinedAt) {
			best = p
		}
	}
	if best == nil {
		for _, p := range r.participants {
			if p.PID == prev {
				continue
			}
			if best == nil || p.JoinedAt.Before(best.JoinedAt) {
				best = p
			}
		}
	}
	if best == nil {
		r.hostPID = ""
		return
	}
	r.hostPID = best.PID
	r.version++
	r.appendEventLocked(EventHostChanged, best.PID, map[string]any{
		"hostPid":     best.PID,
		"prevHostPid": prev,
	}, true)
}

func (r *Room) idleSince() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastActivity
}
