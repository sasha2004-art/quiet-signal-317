package room

import (
	"strings"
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
	PID       string           `json:"pid"`
	Name      string           `json:"name"`
	AvatarURL string           `json:"avatarUrl,omitempty"`
	Ready     bool             `json:"ready"`
	Status    Status           `json:"status"`
	JoinedAt  time.Time        `json:"joinedAt"`
	GameTime  int64            `json:"gameTime,omitempty"`
	GameTimes map[string]int64 `json:"gameTimes,omitempty"`
	InGame    bool             `json:"inGame,omitempty"`
	Username  string           `json:"username,omitempty"`
	Vote      string           `json:"vote,omitempty"`

	lastSeen time.Time
	commands *commandLRU
}

type ChatMessage struct {
	ID         string `json:"id"`
	PID        string `json:"pid"`
	SenderName string `json:"senderName"`
	Text       string `json:"text"`
	TS         string `json:"ts"`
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
	ChatMessages []ChatMessage `json:"chatMessages"`
	IsPersistent bool          `json:"isPersistent"`
	// MaxParticipants нужен UI, чтобы не хардкодить «3 места».
	MaxParticipants int   `json:"maxParticipants"`
	Seq             int64 `json:"seq"`
}

type Room struct {
	mu sync.Mutex

	code             string
	version          int64
	hostPID          string
	originalHostPID  string
	gameID           string
	launch           *Launch
	launchVersion    int64
	isPersistent     bool
	createdAt        time.Time
	lastActivity     time.Time
	participants     []*Participant
	byPID            map[string]*Participant
	historyGameTimes map[string]map[string]int64
	chatMessages     []ChatMessage
	seq              int64
	events           []Event
	subs             map[string][]chan Event
	lostTimers       map[string]*time.Timer
	lostGrace        time.Duration
	maxParticipants  int
	now              func() time.Time
	persist          Persister
}

// lostGracePeriod — окно, в которое F5/переподключение не считается выходом.
// Иначе хост, обновивший страницу, теряет роль за доли секунды.
const lostGracePeriod = 4 * time.Second

func newRoom(code, hostPID, hostName string, maxParticipants int, isPersistent bool, now func() time.Time) *Room {
	return newRoomWithAvatar(code, hostPID, hostName, "", maxParticipants, isPersistent, now)
}

func newRoomWithAvatar(code, hostPID, hostName, hostAvatarURL string, maxParticipants int, isPersistent bool, now func() time.Time) *Room {
	ts := now()
	r := &Room{
		code:             code,
		version:          1,
		hostPID:          hostPID,
		originalHostPID:  hostPID,
		createdAt:        ts,
		lastActivity:     ts,
		isPersistent:     isPersistent,
		byPID:            make(map[string]*Participant),
		historyGameTimes: make(map[string]map[string]int64),
		subs:             make(map[string][]chan Event),
		lostTimers:       make(map[string]*time.Timer),
		lostGrace:        lostGracePeriod,
		maxParticipants:  maxParticipants,
		now:              now,
	}
	p := &Participant{
		PID:       hostPID,
		Name:      hostName,
		AvatarURL: hostAvatarURL,
		Status:    StatusConnected,
		JoinedAt:  ts,
		lastSeen:  ts,
		GameTimes: make(map[string]int64),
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
		cp := *p
		// GameTimes — живая map комнаты; наружу и в async-персистер
		// отдаём только копию, иначе получаем concurrent map read/write.
		if p.GameTimes != nil {
			gt := make(map[string]int64, len(p.GameTimes))
			for gameID, seconds := range p.GameTimes {
				gt[gameID] = seconds
			}
			cp.GameTimes = gt
		}
		participants = append(participants, cp)
	}

	chatMessages := make([]ChatMessage, len(r.chatMessages))
	copy(chatMessages, r.chatMessages)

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
		Code:            r.code,
		Version:         r.version,
		HostPID:         r.hostPID,
		GameID:          gameID,
		Launch:          launch,
		CreatedAt:       r.createdAt,
		Participants:    participants,
		ChatMessages:    chatMessages,
		IsPersistent:    r.isPersistent,
		MaxParticipants: r.maxParticipants,
		Seq:             r.seq,
	}
}

func (r *Room) BroadcastCatalogUpdated(actorPID string, games any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	// Каталог не входит в optimistic-lock состояние: version не меняем,
	// иначе selectGame сразу после addGame ловит ложный stale_version.
	r.appendEventLocked(EventCatalogUpdated, actorPID, map[string]any{
		"games": games,
	}, true)
	r.persistLocked()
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
		// Повторный вход (в том числе после перезагрузки) во время игры
		// возвращает игрока в оверлей.
		if r.launch != nil && !p.InGame {
			p.InGame = true
			r.appendEventLocked(EventGameEntered, pid, map[string]any{
				"pid":      pid,
				"name":     p.Name,
				"inGame":   true,
				"gameTime": p.GameTime,
			}, true)
		}
		if r.hostPID == "" || r.byPID[r.hostPID] == nil {
			r.transferHostLocked()
		}
		r.persistLocked()
		return r.snapshotLocked(), nil
	}

	if len(r.participants) >= r.maxParticipants {
		return State{}, ErrRoomFull
	}

	now := r.now()
	gt := make(map[string]int64)
	if h, ok := r.historyGameTimes[pid]; ok {
		for k, v := range h {
			gt[k] = v
		}
	}
	p := &Participant{
		PID:       pid,
		Name:      name,
		AvatarURL: avatarURL,
		Status:    StatusConnected,
		JoinedAt:  now,
		lastSeen:  now,
		InGame:    r.launch != nil,
		GameTimes: gt,
		GameTime:  gt[r.gameID],
		commands:  newCommandLRU(commandCacheSize),
	}
	r.participants = append(r.participants, p)
	r.byPID[pid] = p
	r.version++
	r.appendEventLocked(EventParticipantJoined, pid, map[string]any{"participant": *p}, true)
	if r.hostPID == "" || r.byPID[r.hostPID] == nil {
		r.transferHostLocked()
	}
	r.persistLocked()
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

	if p := r.byPID[pid]; p != nil && p.GameTimes != nil {
		h := make(map[string]int64, len(p.GameTimes))
		for k, v := range p.GameTimes {
			h[k] = v
		}
		r.historyGameTimes[pid] = h
	}

	for _, ch := range r.subs[pid] {
		close(ch)
	}
	delete(r.subs, pid)
	if t, ok := r.lostTimers[pid]; ok {
		t.Stop()
		delete(r.lostTimers, pid)
	}
	delete(r.byPID, pid)
	r.participants = append(r.participants[:idx], r.participants[idx+1:]...)
	r.version++
	r.appendEventLocked(EventParticipantLeft, pid, map[string]any{"pid": pid}, true)

	if r.hostPID == pid {
		r.transferHostLocked()
	}
	r.persistLocked()
	return len(r.participants) == 0, nil
}

// Kick удаляет участника по решению хоста. Работает и для connected, и для lost:
// у connected сначала рассылается participant_left, затем закрываются его SSE-потоки.
// Повторный вызов идемпотентен: если участника уже нет — успех.
func (r *Room) Kick(actorPID, targetPID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.byPID[actorPID] == nil {
		return ErrNotMember
	}
	if r.hostPID != actorPID {
		return ErrNotHost
	}
	if targetPID == "" || targetPID == actorPID {
		return ErrCannotKickSelf
	}
	if r.byPID[targetPID] == nil {
		return nil
	}

	r.lastActivity = r.now()
	r.version++
	// Сначала broadcast: удаляемый клиент должен получить participant_left
	// со своим pid и вернуться на главный экран, а не молча словить обрыв SSE.
	r.appendEventLocked(EventParticipantLeft, targetPID, map[string]any{
		"pid":    targetPID,
		"reason": "removed_by_host",
		"by":     actorPID,
	}, true)

	for _, ch := range r.subs[targetPID] {
		close(ch)
	}
	delete(r.subs, targetPID)
	if t, ok := r.lostTimers[targetPID]; ok {
		t.Stop()
		delete(r.lostTimers, targetPID)
	}
	delete(r.byPID, targetPID)
	for i, item := range r.participants {
		if item.PID == targetPID {
			r.participants = append(r.participants[:i], r.participants[i+1:]...)
			break
		}
	}
	r.persistLocked()
	return nil
}

// TransferHost передаёт роль хоста другому участнику по решению текущего хоста.
// Передавать можно только connected-участнику; повтор на себя — no-op.
func (r *Room) TransferHost(actorPID, targetPID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.byPID[actorPID] == nil {
		return ErrNotMember
	}
	if r.hostPID != actorPID {
		return ErrNotHost
	}
	if targetPID == actorPID {
		return nil
	}
	target := r.byPID[targetPID]
	if target == nil {
		return ErrNotMember
	}
	if target.Status != StatusConnected {
		return ErrNotConnected
	}

	r.hostPID = targetPID
	// В постоянной комнате владелец хранится в originalHostPID; иначе
	// следующий lost/leave вернул бы роль старому создателю.
	if r.isPersistent {
		r.originalHostPID = targetPID
	}
	r.lastActivity = r.now()
	r.version++
	r.appendEventLocked(EventHostChanged, actorPID, map[string]any{
		"hostPid":     targetPID,
		"prevHostPid": actorPID,
	}, true)
	r.persistLocked()
	return nil
}

func (r *Room) IsPersistent() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.isPersistent
}

// persistentOwner отдаёт неизменяемые после создания признаки комнаты.
func (r *Room) persistentOwner() (bool, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.isPersistent, r.originalHostPID
}

func (r *Room) IsEmpty() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.participants) == 0
}

// transferHostLocked передаёт роль самому раннему connected, иначе самому раннему
// из оставшихся (в обычных комнатах). В постоянных комнатах хост всегда фиксирован (создатель).
func (r *Room) transferHostLocked() {
	if r.isPersistent {
		r.hostPID = r.originalHostPID
		return
	}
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

// SetParticipantUsername привязывает участника к логину Яндекс ID.
// Логин нужен инвайтам: поиск «занят ли игрок в другой комнате».
func (r *Room) SetParticipantUsername(pid, username string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.byPID[pid]; p != nil {
		trimmed := strings.TrimSpace(username)
		if p.Username != trimmed {
			p.Username = trimmed
			r.persistLocked()
		}
	}
}

func (r *Room) ContainsUser(username string) bool {
	if username == "" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.participants {
		if p.Status == StatusConnected && strings.EqualFold(p.Username, username) {
			return true
		}
	}
	return false
}

// HasParticipant проверяет членство, не отдавая состояние комнаты.
func (r *Room) HasParticipant(pid string) bool {
	if pid == "" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.byPID[pid] != nil
}

func (r *Room) idleSince() time.Time {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.lastActivity
}
