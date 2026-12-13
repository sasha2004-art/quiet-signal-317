package httpapi

import (
	"net/http"
	"strconv"
	"strings"
)

func (a *API) createRoom(w http.ResponseWriter, r *http.Request) {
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

	account, loggedIn := a.account(r)
	name := roomName(req.Name, account.Name, loggedIn)
	avatarURL := ""
	if loggedIn {
		avatarURL = account.AvatarURL
	}
	rm, err := a.mgr.CreateWithAvatar(pid, name, avatarURL)
	if err != nil {
		a.writeRoomError(w, r, nil, pid, err)
		return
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
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	if empty {
		a.mgr.Delete(rm.Code())
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) catalogHandler(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"games": a.catalog.Games()})
}

func (a *API) rateLimited(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "1")
	writeAPIError(w, http.StatusTooManyRequests, "rate_limited", "Слишком много команд", nil, nil)
}
