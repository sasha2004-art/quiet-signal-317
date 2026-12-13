package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

const (
	sseHeartbeat    = 10 * time.Second
	sseWriteTimeout = 20 * time.Second
)

type UserHub struct {
	mu   sync.RWMutex
	subs map[string][]chan string
}

func NewUserHub() *UserHub {
	return &UserHub{
		subs: make(map[string][]chan string),
	}
}

func (h *UserHub) Subscribe(username string) (<-chan string, func()) {
	username = strings.ToLower(username)
	ch := make(chan string, 16)
	h.mu.Lock()
	h.subs[username] = append(h.subs[username], ch)
	h.mu.Unlock()

	cancel := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		list := h.subs[username]
		for i, item := range list {
			if item == ch {
				h.subs[username] = append(list[:i], list[i+1:]...)
				close(ch)
				break
			}
		}
	}
	return ch, cancel
}

func (h *UserHub) BroadcastInvite(toUsername string, payloadJSON string) {
	toUsername = strings.ToLower(toUsername)
	h.mu.RLock()
	defer h.mu.RUnlock()

	for _, ch := range h.subs[toUsername] {
		select {
		case ch <- payloadJSON:
		default:
		}
	}
}

func (a *API) streamUserEvents(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookieName)
	if err != nil || c.Value == "" {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Не авторизован", nil, nil)
		return
	}
	u, ok := a.auth.GetByToken(c.Value)
	if !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Сессия недействительна", nil, nil)
		return
	}

	ch, cancel := a.userHub.Subscribe(u.Username)
	defer cancel()

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))

	if _, err := fmt.Fprint(w, "retry: 800\n\n"); err != nil {
		return
	}
	_ = rc.Flush()

	ticker := time.NewTicker(sseHeartbeat)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg, open := <-ch:
			if !open {
				return
			}
			if err := writeSSE(rc, w, 0, "user_invited", json.RawMessage(msg)); err != nil {
				return
			}
		case <-ticker.C:
			_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			_ = rc.Flush()
		}
	}
}

func (a *API) streamEvents(w http.ResponseWriter, r *http.Request) {
	pid, ok := a.readPID(r)
	if !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Нет идентификатора участника", nil, nil)
		return
	}
	rm, err := a.mgr.Get(r.PathValue("code"))
	if err != nil {
		a.writeRoomError(w, r, nil, pid, err)
		return
	}

	after := parseAfter(r)
	state, events, reset, ch, cancel, err := rm.Subscribe(pid, after)
	if err != nil {
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	defer cancel()

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	rc := http.NewResponseController(w)
	_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))

	if _, err := fmt.Fprint(w, "retry: 800\n\n"); err != nil {
		return
	}
	if err := rc.Flush(); err != nil {
		return
	}

	if reset {
		payload := snapshotEventDTO{
			Room:  state,
			You:   meDTO{PID: pid},
			Games: a.catalog.Games(),
			Seq:   state.Seq,
			Reset: true,
		}
		raw, marshalErr := json.Marshal(payload)
		if marshalErr != nil {
			return
		}
		if err := writeSSE(rc, w, state.Seq, "snapshot", raw); err != nil {
			return
		}
	} else {
		for _, ev := range events {
			if err := writeDomainEvent(rc, w, ev); err != nil {
				return
			}
		}
	}

	ticker := time.NewTicker(sseHeartbeat)
	defer ticker.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case ev, open := <-ch:
			if !open {
				return
			}
			if err := writeDomainEvent(rc, w, ev); err != nil {
				return
			}
		case <-ticker.C:
			_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			if err := rc.Flush(); err != nil {
				return
			}
		}
	}
}

func parseAfter(r *http.Request) int64 {
	raw := r.Header.Get("Last-Event-ID")
	if raw == "" {
		raw = r.URL.Query().Get("lastEventId")
	}
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func writeDomainEvent(rc *http.ResponseController, w http.ResponseWriter, ev room.Event) error {
	raw, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	return writeSSE(rc, w, ev.Seq, string(ev.Type), raw)
}

func writeSSE(rc *http.ResponseController, w http.ResponseWriter, id int64, event string, data json.RawMessage) error {
	_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))
	if id > 0 {
		if _, err := fmt.Fprintf(w, "id: %d\n", id); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "event: %s\n", event); err != nil {
		return err
	}
	if len(data) == 0 {
		data = json.RawMessage("{}")
	}
	if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
		return err
	}
	return rc.Flush()
}
