package room

import (
	"encoding/json"
	"log/slog"
	"time"
)

type EventType string

const (
	EventRoomCreated       EventType = "room_created"
	EventParticipantJoined EventType = "participant_joined"
	EventParticipantLeft   EventType = "participant_left"
	EventStatusChanged     EventType = "status_changed"
	EventReadyChanged      EventType = "ready_changed"
	EventGameChanged       EventType = "game_changed"
	EventHostChanged       EventType = "host_changed"
	EventLaunched          EventType = "launched"
	EventDuplicateIgnored  EventType = "duplicate_ignored"
	EventCommandRejected   EventType = "command_rejected"
	EventChatMessage       EventType = "chat_message"
	EventGameTimeUpdated   EventType = "game_time_updated"
	EventGameEntered       EventType = "game_entered"
	EventGameExited        EventType = "game_exited"
	EventUserInvited       EventType = "user_invited"
	EventCatalogUpdated    EventType = "catalog_updated"
	EventVoteChanged       EventType = "vote_changed"
)

type Event struct {
	Seq      int64           `json:"seq"`
	TS       time.Time       `json:"ts"`
	Type     EventType       `json:"type"`
	ActorPID string          `json:"actorPid,omitempty"`
	Version  int64           `json:"version"`
	Payload  json.RawMessage `json:"payload,omitempty"`
}

// appendEventLocked добавляет событие в журнал и, если нужно, рассылает подписчикам.
// Вызывать только под r.mu.
func (r *Room) appendEventLocked(typ EventType, actor string, payload any, broadcast bool) Event {
	r.seq++
	ev := Event{
		Seq:      r.seq,
		TS:       r.now(),
		Type:     typ,
		ActorPID: actor,
		Version:  r.version,
	}
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			slog.Error("room.event.marshal", "room", r.code, "type", typ, "err", err)
		} else {
			ev.Payload = raw
		}
	}

	r.events = append(r.events, ev)
	if len(r.events) > maxEvents {
		r.events = r.events[len(r.events)-maxEvents:]
	}
	if broadcast {
		r.broadcastLocked(ev)
	}
	return ev
}

// broadcastLocked отправляет событие всем подписчикам, отбрасывая медленных клиентов.
// Вызывать только под r.mu.
func (r *Room) broadcastLocked(ev Event) {
	for pid, list := range r.subs {
		alive := list[:0]
		for _, ch := range list {
			select {
			case ch <- ev:
				alive = append(alive, ch)
			default:
				close(ch)
				slog.Warn("room.stream.dropped", "room", r.code, "pid", pid)
			}
		}
		if len(alive) == 0 {
			delete(r.subs, pid)
		} else {
			r.subs[pid] = alive
		}
	}
}

// replayLocked возвращает события после after и признак reset.
// reset=true означает, что клиент не догонит журнал и должен получить снапшот.
// Вызывать только под r.mu.
func (r *Room) replayLocked(after int64) ([]Event, bool) {
	if after <= 0 || after > r.seq {
		return nil, true
	}
	if len(r.events) == 0 {
		return nil, after != r.seq
	}
	oldest := r.events[0].Seq
	if after < oldest-1 {
		return nil, true
	}
	if after == r.seq {
		return nil, false
	}
	out := make([]Event, 0, len(r.events))
	for _, ev := range r.events {
		if ev.Seq > after {
			out = append(out, ev)
		}
	}
	return out, false
}

// LastEvents возвращает последние n событий (для человекочитаемого журнала).
func (r *Room) LastEvents(limit int) []Event {
	r.mu.Lock()
	defer r.mu.Unlock()
	if limit <= 0 || limit > len(r.events) {
		limit = len(r.events)
	}
	out := make([]Event, limit)
	copy(out, r.events[len(r.events)-limit:])
	return out
}
