package room

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// CommandResult — сохранённый результат команды для идемпотентных повторов.
type CommandResult struct {
	Seq     int64
	Version int64
	Data    any
}

type commandLRU struct {
	capacity int
	order    []string
	items    map[string]CommandResult
}

func newCommandLRU(capacity int) *commandLRU {
	if capacity <= 0 {
		capacity = 1
	}
	return &commandLRU{
		capacity: capacity,
		items:    make(map[string]CommandResult, capacity),
	}
}

func (l *commandLRU) get(id string) (CommandResult, bool) {
	res, ok := l.items[id]
	return res, ok
}

func (l *commandLRU) put(id string, res CommandResult) {
	if _, exists := l.items[id]; !exists {
		l.order = append(l.order, id)
	}
	l.items[id] = res
	for len(l.order) > l.capacity {
		oldest := l.order[0]
		l.order = l.order[1:]
		delete(l.items, oldest)
	}
}

// checkCommandLocked возвращает сохранённый результат, если команда уже выполнялась,
// и пишет duplicate_ignored в журнал (без broadcast).
func (r *Room) checkCommandLocked(p *Participant, commandID, command string) (CommandResult, bool) {
	if p.commands == nil {
		return CommandResult{}, false
	}
	res, ok := p.commands.get(commandID)
	if !ok {
		return CommandResult{}, false
	}
	r.appendEventLocked(EventDuplicateIgnored, p.PID, map[string]any{
		"commandId": commandID,
		"command":   command,
	}, false)
	return res, true
}

func (r *Room) rejectLocked(pid, commandID, command string, err error) {
	r.appendEventLocked(EventCommandRejected, pid, map[string]any{
		"commandId": commandID,
		"command":   command,
		"error":     err.Error(),
	}, false)
}

func (r *Room) ChangeGame(pid, commandID, gameID string, expectedVersion int64) (CommandResult, error) {
	if commandID == "" {
		return CommandResult{}, ErrEmptyCommand
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	p := r.byPID[pid]
	if p == nil {
		return CommandResult{}, ErrNotMember
	}
	if res, ok := r.checkCommandLocked(p, commandID, "game"); ok {
		return res, nil
	}
	if r.hostPID != pid {
		err := ErrNotHost
		r.rejectLocked(pid, commandID, "game", err)
		return CommandResult{}, err
	}
	if expectedVersion != r.version {
		err := ErrStaleVersion
		r.rejectLocked(pid, commandID, "game", err)
		return CommandResult{}, err
	}
	if gameID == "" {
		err := ErrNoGame
		r.rejectLocked(pid, commandID, "game", err)
		return CommandResult{}, err
	}

	prev := r.gameID
	r.gameID = gameID
	r.version++
	for _, item := range r.participants {
		item.Ready = false
		item.InGame = false
		// Голоса не сбрасываем: хост пролистывает карточки, и голос гостя
		// за другую игру не должен исчезать от смены активной игры.
		if item.GameTimes != nil {
			item.GameTime = item.GameTimes[gameID]
		} else {
			item.GameTime = 0
		}
	}
	// Новая игра — новая сессия: старый запуск больше не актуален.
	r.launch = nil
	r.launchVersion = 0
	ev := r.appendEventLocked(EventGameChanged, pid, map[string]any{
		"gameId":     gameID,
		"prevGameId": prev,
	}, true)

	res := CommandResult{Seq: ev.Seq, Version: r.version}
	p.commands.put(commandID, res)
	r.persistLocked()
	return res, nil
}

func (r *Room) SetReady(pid, commandID string, ready bool) (CommandResult, error) {
	if commandID == "" {
		return CommandResult{}, ErrEmptyCommand
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	p := r.byPID[pid]
	if p == nil {
		return CommandResult{}, ErrNotMember
	}
	if res, ok := r.checkCommandLocked(p, commandID, "ready"); ok {
		return res, nil
	}
	if p.Status != StatusConnected {
		err := ErrNotConnected
		r.rejectLocked(pid, commandID, "ready", err)
		return CommandResult{}, err
	}
	if p.Ready == ready {
		res := CommandResult{Seq: r.seq, Version: r.version}
		p.commands.put(commandID, res)
		return res, nil
	}

	p.Ready = ready
	r.version++
	ev := r.appendEventLocked(EventReadyChanged, pid, map[string]any{
		"pid":   pid,
		"ready": ready,
	}, true)
	res := CommandResult{Seq: ev.Seq, Version: r.version}
	p.commands.put(commandID, res)
	r.persistLocked()
	return res, nil
}

// Vote фиксирует голос участника за игру. Голосование не меняет version:
// это подсказка хосту, а не lock-состояние комнаты.
func (r *Room) Vote(pid, commandID, gameID string) (CommandResult, error) {
	if commandID == "" {
		return CommandResult{}, ErrEmptyCommand
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	p := r.byPID[pid]
	if p == nil {
		return CommandResult{}, ErrNotMember
	}
	if res, ok := r.checkCommandLocked(p, commandID, "vote"); ok {
		return res, nil
	}
	if gameID == "" {
		return CommandResult{}, ErrNoGame
	}

	if p.Vote != gameID {
		p.Vote = gameID
		r.appendEventLocked(EventVoteChanged, pid, map[string]any{
			"pid":    pid,
			"name":   p.Name,
			"gameId": gameID,
		}, true)
		r.persistLocked()
	}

	res := CommandResult{Seq: r.seq, Version: r.version}
	p.commands.put(commandID, res)
	return res, nil
}

func (r *Room) LaunchGame(pid, commandID string, expectedVersion int64, gameURL string) (CommandResult, error) {
	if commandID == "" {
		return CommandResult{}, ErrEmptyCommand
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	p := r.byPID[pid]
	if p == nil {
		return CommandResult{}, ErrNotMember
	}
	if res, ok := r.checkCommandLocked(p, commandID, "launch"); ok {
		return res, nil
	}
	if r.hostPID != pid {
		err := ErrNotHost
		r.rejectLocked(pid, commandID, "launch", err)
		return CommandResult{}, err
	}
	if r.gameID == "" {
		err := ErrNoGame
		r.rejectLocked(pid, commandID, "launch", err)
		return CommandResult{}, err
	}
	if expectedVersion != r.version {
		err := ErrStaleVersion
		r.rejectLocked(pid, commandID, "launch", err)
		return CommandResult{}, err
	}
	if r.launch != nil && r.launchVersion == r.version {
		res := CommandResult{Seq: r.seq, Version: r.version, Data: *r.launch}
		p.commands.put(commandID, res)
		return res, nil
	}
	// Участники без связи не блокируют запуск: их неготовность не учитываем,
	// иначе закрытая вкладка одного игрока останавливает всю комнату.
	// Второй участник должен быть в составе, но может быть offline.
	if len(r.participants) < 2 {
		err := ErrNotAllReady
		r.rejectLocked(pid, commandID, "launch", err)
		return CommandResult{}, err
	}
	connected := 0
	for _, item := range r.participants {
		if item.Status != StatusConnected {
			continue
		}
		connected++
		if !item.Ready {
			err := ErrNotAllReady
			r.rejectLocked(pid, commandID, "launch", err)
			return CommandResult{}, err
		}
	}
	if connected == 0 {
		err := ErrNotAllReady
		r.rejectLocked(pid, commandID, "launch", err)
		return CommandResult{}, err
	}

	launchID, err := newLaunchID()
	if err != nil {
		return CommandResult{}, err
	}
	r.version++
	r.launch = &Launch{
		LaunchID: launchID,
		At:       r.now(),
		GameURL:  gameURL,
	}
	r.launchVersion = r.version
	// Запуск открывает оверлей у всех, кто в сети: иначе гость получает
	// inGame=false в game_time_updated и оверлей закрывается через 3 секунды.
	for _, item := range r.participants {
		if item.Status == StatusConnected {
			item.InGame = true
		}
	}
	ev := r.appendEventLocked(EventLaunched, pid, map[string]any{
		"launchId": launchID,
		"gameId":   r.gameID,
		"gameUrl":  gameURL,
		"at":       r.launch.At,
	}, true)

	res := CommandResult{Seq: ev.Seq, Version: r.version, Data: *r.launch}
	p.commands.put(commandID, res)
	r.persistLocked()
	return res, nil
}

func (r *Room) SendChatMessage(pid, text string) (CommandResult, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return CommandResult{}, errors.New("текст сообщения пуст")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	p := r.byPID[pid]
	if p == nil {
		return CommandResult{}, ErrNotMember
	}

	msgID := fmt.Sprintf("msg_%d_%s", r.now().UnixNano(), pid)
	cMsg := ChatMessage{
		ID:         msgID,
		PID:        pid,
		SenderName: p.Name,
		Text:       text,
		TS:         r.now().Format(time.RFC3339),
	}
	r.chatMessages = append(r.chatMessages, cMsg)
	if len(r.chatMessages) > 100 {
		r.chatMessages = r.chatMessages[len(r.chatMessages)-100:]
	}

	// Чат не входит в optimistic-lock состояние: version не меняем,
	// иначе сообщение гостя ломает expectedVersion у хоста.
	ev := r.appendEventLocked(EventChatMessage, pid, cMsg, true)

	r.persistLocked()
	return CommandResult{Seq: ev.Seq, Version: r.version}, nil
}

func (r *Room) SetInGame(pid string, inGame bool) (CommandResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	p := r.byPID[pid]
	if p == nil {
		return CommandResult{}, ErrNotMember
	}

	if p.InGame == inGame {
		return CommandResult{Seq: r.seq, Version: r.version}, nil
	}

	p.InGame = inGame
	eventType := EventGameEntered
	if !inGame {
		eventType = EventGameExited
	}

	ev := r.appendEventLocked(eventType, pid, map[string]any{
		"pid":      pid,
		"name":     p.Name,
		"inGame":   inGame,
		"gameTime": p.GameTime,
	}, true)

	r.persistLocked()
	return CommandResult{Seq: ev.Seq, Version: r.version}, nil
}

func (r *Room) UpdateGameTime(pid string, addSeconds int64) (CommandResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	p := r.byPID[pid]
	if p == nil {
		return CommandResult{}, ErrNotMember
	}

	if p.GameTimes == nil {
		p.GameTimes = make(map[string]int64)
	}

	if addSeconds > 0 {
		if addSeconds > 3600 {
			addSeconds = 3600
		}
		gID := r.gameID
		if gID == "" {
			gID = "default"
		}
		p.GameTimes[gID] += addSeconds
		p.GameTime = p.GameTimes[gID]
	}

	// Таймер тикает каждые 3 секунды; version не трогаем, иначе
	// ready/launch ловят ложный stale_version.
	ev := r.appendEventLocked(EventGameTimeUpdated, pid, map[string]any{
		"pid":       pid,
		"gameId":    r.gameID,
		"gameTime":  p.GameTime,
		"gameTimes": p.GameTimes,
		"inGame":    p.InGame,
	}, true)

	r.persistLocked()
	return CommandResult{Seq: ev.Seq, Version: r.version}, nil
}

func (r *Room) InviteUser(fromPid, toUsername string) (CommandResult, error) {
	toUsername = strings.TrimSpace(toUsername)
	if toUsername == "" {
		return CommandResult{}, errors.New("не указан логин получателя")
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastActivity = r.now()

	p := r.byPID[fromPid]
	if p == nil {
		return CommandResult{}, ErrNotMember
	}

	inviteID := fmt.Sprintf("inv_%d_%s", r.now().UnixNano(), toUsername)
	ev := r.appendEventLocked(EventUserInvited, fromPid, map[string]any{
		"inviteId":   inviteID,
		"roomCode":   r.code,
		"fromPid":    fromPid,
		"fromName":   p.Name,
		"toUsername": toUsername,
		"createdAt":  r.now().Format(time.RFC3339),
	}, true)

	r.persistLocked()
	return CommandResult{Seq: ev.Seq, Version: r.version, Data: inviteID}, nil
}
