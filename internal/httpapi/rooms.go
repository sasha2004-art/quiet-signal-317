package httpapi

import (
	"errors"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/db"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

func (a *API) createRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name         string `json:"name"`
		IsPersistent bool   `json:"isPersistent"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Некорректное тело запроса", nil, nil)
		return
	}
	pid, err := a.ensurePID(w, r)
	if err != nil {
		a.writeRoomError(w, r, nil, "", err)
		return
	}
	if !a.allow(pid) {
		a.rateLimited(w)
		return
	}

	account, loggedIn := a.account(r)
	name := roomName(req.Name, account.Name, loggedIn)
	avatarURL := ""
	if loggedIn {
		avatarURL = account.AvatarURL
	}
	rm, err := a.mgr.CreateWithAvatar(pid, name, avatarURL, req.IsPersistent)
	if err != nil {
		a.writeRoomError(w, r, nil, pid, err)
		return
	}
	if loggedIn && account.Login != "" {
		rm.SetParticipantUsername(pid, account.Login)
	}
	if req.IsPersistent && a.store != nil {
		_ = a.store.SaveRoom(db.RoomRecord{
			Code:         rm.Code(),
			HostPID:      pid,
			Name:         name,
			GameID:       "",
			IsPersistent: true,
			CreatedAt:    time.Now(),
			LastActivity: time.Now(),
		})
	}
	writeJSON(w, http.StatusCreated, a.snapshot(r, rm.Snapshot(), pid))
}

func (a *API) joinRoom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Некорректное тело запроса", nil, nil)
		return
	}
	pid, err := a.ensurePID(w, r)
	if err != nil {
		a.writeRoomError(w, r, nil, "", err)
		return
	}
	if !a.allow(pid) {
		a.rateLimited(w)
		return
	}

	rm, err := a.mgr.Get(r.PathValue("code"))
	if err != nil {
		a.writeRoomError(w, r, nil, pid, err)
		return
	}
	account, loggedIn := a.account(r)
	name := roomName(req.Name, account.Name, loggedIn)
	avatarURL := ""
	if loggedIn {
		avatarURL = account.AvatarURL
	}
	state, err := rm.JoinWithAvatar(pid, name, avatarURL)
	if err != nil {
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	if loggedIn && account.Login != "" {
		rm.SetParticipantUsername(pid, account.Login)
		if a.store != nil {
			_ = a.store.AcceptInvitesForRoom(account.Login, rm.Code())
		}
	}
	writeJSON(w, http.StatusOK, a.snapshot(r, state, pid))
}

func (a *API) getRoom(w http.ResponseWriter, r *http.Request) {
	rm, err := a.mgr.Get(r.PathValue("code"))
	if err != nil {
		a.writeRoomError(w, r, nil, "", err)
		return
	}
	pid, _ := a.readPID(r)
	writeJSON(w, http.StatusOK, a.snapshot(r, rm.Snapshot(), pid))
}

func roomName(requested, accountName string, hasAccount bool) string {
	if strings.TrimSpace(requested) != "" {
		return requested
	}
	if hasAccount && strings.TrimSpace(accountName) != "" {
		return accountName
	}
	return requested
}

func (a *API) roomLog(w http.ResponseWriter, r *http.Request) {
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
	if !rm.HasParticipant(pid) {
		a.writeRoomError(w, r, rm, pid, room.ErrNotMember)
		return
	}
	limit := 100
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, convErr := strconv.Atoi(raw); convErr == nil && n > 0 {
			limit = n
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": rm.LastEvents(limit)})
}

func (a *API) leaveRoom(w http.ResponseWriter, r *http.Request) {
	pid, ok := a.readPID(r)
	if !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Нет идентификатора участника", nil, nil)
		return
	}
	if !a.allow(pid) {
		a.rateLimited(w)
		return
	}
	rm, err := a.mgr.Get(r.PathValue("code"))
	if err != nil {
		a.writeRoomError(w, r, nil, pid, err)
		return
	}
	empty, err := rm.Leave(pid)
	if err != nil {
		// Повторный leave идемпотентен: участника уже нет — это успех.
		if errors.Is(err, room.ErrNotMember) {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	if empty && !rm.IsPersistent() {
		a.mgr.Delete(rm.Code())
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) kickParticipant(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID string `json:"pid"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Некорректное тело запроса", nil, nil)
		return
	}
	pid, ok := a.readPID(r)
	if !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Нет идентификатора участника", nil, nil)
		return
	}
	if !a.allow(pid) {
		a.rateLimited(w)
		return
	}
	rm, err := a.mgr.Get(r.PathValue("code"))
	if err != nil {
		a.writeRoomError(w, r, nil, pid, err)
		return
	}
	if err := rm.Kick(pid, req.PID); err != nil {
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// transferHostHandler передаёт роль хоста участнику из тела запроса.
func (a *API) transferHostHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PID string `json:"pid"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Некорректное тело запроса", nil, nil)
		return
	}
	pid, ok := a.readPID(r)
	if !ok {
		writeAPIError(w, http.StatusUnauthorized, "unauthorized", "Нет идентификатора участника", nil, nil)
		return
	}
	if !a.allow(pid) {
		a.rateLimited(w)
		return
	}
	rm, err := a.mgr.Get(r.PathValue("code"))
	if err != nil {
		a.writeRoomError(w, r, nil, pid, err)
		return
	}
	if err := rm.TransferHost(pid, req.PID); err != nil {
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// myRoomsHandler отдаёт комнаты, в которых пользователь был участником.
// Читает room_states напрямую: отдельный индекс не нужен на масштабе демо.
func (a *API) myRoomsHandler(w http.ResponseWriter, r *http.Request) {
	pid, ok := a.readPID(r)
	if !ok || a.store == nil {
		writeJSON(w, http.StatusOK, map[string]any{"rooms": []myRoomDTO{}})
		return
	}
	records, err := a.store.LoadRoomStates()
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"rooms": []myRoomDTO{}})
		return
	}

	account, loggedIn := a.account(r)
	now := time.Now()
	ttl := a.mgr.TTL()
	rooms := make([]myRoomDTO, 0, 4)

	for _, rec := range records {
		state := rec.State
		if state.Code == "" {
			continue
		}
		updated := rec.UpdatedAt
		if updated.IsZero() {
			updated = state.CreatedAt
		}
		if !state.IsPersistent && now.Sub(updated) > ttl {
			continue
		}

		member := state.HostPID == pid
		if !member {
			for _, p := range state.Participants {
				if p.PID == pid || (loggedIn && p.Username != "" && strings.EqualFold(p.Username, account.Login)) {
					member = true
					break
				}
			}
		}
		if !member {
			continue
		}

		maxParticipants := state.MaxParticipants
		if maxParticipants <= 0 {
			maxParticipants = a.mgr.MaxParticipants()
		}
		dto := myRoomDTO{
			Code:            state.Code,
			Participants:    len(state.Participants),
			MaxParticipants: maxParticipants,
			IsPersistent:    state.IsPersistent,
			UpdatedAt:       updated.UTC().Format(time.RFC3339),
		}
		if state.GameID != nil {
			dto.GameID = *state.GameID
			if game, exists := a.catalog.Get(*state.GameID); exists {
				dto.GameTitle = game.Title
			}
		}
		rooms = append(rooms, dto)
	}

	sort.Slice(rooms, func(i, j int) bool {
		return rooms[i].UpdatedAt > rooms[j].UpdatedAt
	})
	if len(rooms) > 5 {
		rooms = rooms[:5]
	}
	writeJSON(w, http.StatusOK, map[string]any{"rooms": rooms})
}

func (a *API) catalogHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"games": a.catalog.Games()})
}

func (a *API) addGameHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		URLOrAppID string `json:"urlOrAppId"`
		Title      string `json:"title"`
		RoomCode   string `json:"roomCode"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Некорректное тело запроса", nil, nil)
		return
	}
	pid, err := a.ensurePID(w, r)
	if err != nil {
		writeAPIError(w, http.StatusInternalServerError, "internal", "internal server error", nil, nil)
		return
	}
	if !a.allow(pid) {
		a.rateLimited(w)
		return
	}
	g, err := a.catalog.AddFromYandexURL(req.URLOrAppID, req.Title)
	if err != nil {
		writeAPIError(w, http.StatusBadRequest, "bad_request", err.Error(), nil, nil)
		return
	}
	if req.RoomCode != "" {
		rm, err := a.mgr.Get(req.RoomCode)
		if err != nil {
			a.writeRoomError(w, r, nil, pid, err)
			return
		}
		if !rm.HasParticipant(pid) {
			a.writeRoomError(w, r, rm, pid, room.ErrNotMember)
			return
		}
		rm.BroadcastCatalogUpdated(pid, a.catalog.Games())
	}
	writeJSON(w, http.StatusCreated, g)
}

func (a *API) rateLimited(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "1")
	writeAPIError(w, http.StatusTooManyRequests, "rate_limited", "Слишком много команд", nil, nil)
}
