package httpapi

import (
	"net/http"

	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

func (a *API) changeGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID          string `json:"gameId"`
		ExpectedVersion int64  `json:"expectedVersion"`
		CommandID       string `json:"commandId"`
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
	if _, exists := a.catalog.Get(req.GameID); !exists {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Неизвестная игра", nil, nil)
		return
	}
	res, err := rm.ChangeGame(pid, req.CommandID, req.GameID, req.ExpectedVersion)
	if err != nil {
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"seq": res.Seq, "version": res.Version})
}

func (a *API) setReady(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Ready     bool   `json:"ready"`
		CommandID string `json:"commandId"`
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
	res, err := rm.SetReady(pid, req.CommandID, req.Ready)
	if err != nil {
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"seq": res.Seq, "version": res.Version})
}

func (a *API) launchGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ExpectedVersion int64  `json:"expectedVersion"`
		CommandID       string `json:"commandId"`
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
	state := rm.Snapshot()
	if state.GameID == nil {
		a.writeRoomError(w, r, rm, pid, room.ErrNoGame)
		return
	}
	game, exists := a.catalog.Get(*state.GameID)
	if !exists {
		a.writeRoomError(w, r, rm, pid, room.ErrNoGame)
		return
	}
	res, err := rm.LaunchGame(pid, req.CommandID, req.ExpectedVersion, game.LaunchURL)
	if err != nil {
		a.writeRoomError(w, r, rm, pid, err)
		return
	}
	launch, ok := res.Data.(room.Launch)
	if !ok {
		writeAPIError(w, http.StatusInternalServerError, "internal", "internal server error", nil, nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"seq":      res.Seq,
		"version":  res.Version,
		"launchId": launch.LaunchID,
		"gameUrl":  launch.GameURL,
	})
}
