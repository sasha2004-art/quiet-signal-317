package room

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
	if len(r.participants) < 2 {
		err := ErrNotAllReady
		r.rejectLocked(pid, commandID, "launch", err)
		return CommandResult{}, err
	}
	for _, item := range r.participants {
		if item.Status != StatusConnected || !item.Ready {
			err := ErrNotAllReady
			r.rejectLocked(pid, commandID, "launch", err)
			return CommandResult{}, err
		}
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
	ev := r.appendEventLocked(EventLaunched, pid, map[string]any{
		"launchId": launchID,
		"gameId":   r.gameID,
		"gameUrl":  gameURL,
		"at":       r.launch.At,
	}, true)

	res := CommandResult{Seq: ev.Seq, Version: r.version, Data: *r.launch}
	p.commands.put(commandID, res)
	return res, nil
}
