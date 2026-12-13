package room

import (
	"sync"
	"time"
)

const streamBuffer = 64

// Subscribe атомарно отдаёт снапшот, пропущенные события и подписывает на новые.
// Если after=0 или журнал не догнать, reset=true — клиент должен применить снапшот.
func (r *Room) Subscribe(pid string, after int64) (State, []Event, bool, <-chan Event, func(), error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p := r.byPID[pid]
	if p == nil {
		return State{}, nil, false, nil, nil, ErrNotMember
	}

	// Переподключение в пределах grace: отменяем отложенный lost.
	if t, ok := r.lostTimers[pid]; ok {
		t.Stop()
		delete(r.lostTimers, pid)
	}

	events, reset := r.replayLocked(after)

	ch := make(chan Event, streamBuffer)
	r.subs[pid] = append(r.subs[pid], ch)

	// Подключение восстанавливает статус. Событие уйдёт и в новый канал.
	if p.Status == StatusLost {
		p.Status = StatusConnected
		p.lastSeen = r.now()
		r.version++
		r.appendEventLocked(EventStatusChanged, pid, map[string]any{
			"pid":    pid,
			"status": StatusConnected,
		}, true)
	}
	if r.hostPID == "" {
		r.transferHostLocked()
	}
	// Возврат в комнату во время активной игры сразу открывает оверлей:
	// игрок мог быть офлайн в момент запуска или отвалиться во время игры.
	if r.launch != nil && !p.InGame {
		p.InGame = true
		r.appendEventLocked(EventGameEntered, pid, map[string]any{
			"pid":      pid,
			"name":     p.Name,
			"inGame":   true,
			"gameTime": p.GameTime,
		}, true)
	}
	r.lastActivity = r.now()

	state := r.snapshotLocked()
	r.persistLocked()

	var once sync.Once
	cancel := func() {
		once.Do(func() { r.detach(pid, ch) })
	}
	return state, events, reset, ch, cancel, nil
}

func (r *Room) detach(pid string, ch chan Event) {
	r.mu.Lock()
	defer r.mu.Unlock()

	list := r.subs[pid]
	found := false
	for i, item := range list {
		if item == ch {
			found = true
			list = append(list[:i], list[i+1:]...)
			break
		}
	}
	if found {
		if len(list) == 0 {
			delete(r.subs, pid)
		} else {
			r.subs[pid] = list
		}
		close(ch)
	}

	// Другие вкладки/потоки ещё держат участника — статус не меняем.
	if len(r.subs[pid]) > 0 {
		return
	}

	r.scheduleLostLocked(pid)
}

// scheduleLostLocked откладывает lost на grace-период: F5 и краткий
// обрыв сети не должны снимать ready и передавать роль хоста.
func (r *Room) scheduleLostLocked(pid string) {
	p := r.byPID[pid]
	if p == nil || p.Status != StatusConnected {
		return
	}
	if r.lostGrace <= 0 {
		r.markLostLocked(pid)
		return
	}
	if r.lostTimers == nil {
		r.lostTimers = make(map[string]*time.Timer)
	}
	if t, ok := r.lostTimers[pid]; ok {
		t.Stop()
	}
	r.lostTimers[pid] = time.AfterFunc(r.lostGrace, func() {
		r.mu.Lock()
		defer r.mu.Unlock()
		delete(r.lostTimers, pid)
		r.markLostLocked(pid)
	})
}

// markLostLocked фиксирует потерю связи. Вызывать только под r.mu.
func (r *Room) markLostLocked(pid string) {
	if len(r.subs[pid]) > 0 {
		return
	}
	p := r.byPID[pid]
	if p == nil || p.Status != StatusConnected {
		return
	}
	p.Status = StatusLost
	p.Ready = false
	r.version++
	r.appendEventLocked(EventStatusChanged, pid, map[string]any{
		"pid":    pid,
		"status": StatusLost,
	}, true)
	if r.hostPID == pid {
		r.transferHostLocked()
	}
	r.persistLocked()
}

// Streams возвращает число открытых SSE-потоков.
func (r *Room) Streams() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for _, list := range r.subs {
		n += len(list)
	}
	return n
}
