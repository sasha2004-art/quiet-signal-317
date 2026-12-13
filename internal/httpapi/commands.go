package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/sasha2004-art/quiet-signal-317/internal/db"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

func (a *API) writeCommandError(w http.ResponseWriter, r *http.Request, rm *room.Room, pid string, err error) {
	switch {
	case errors.Is(err, room.ErrNotMember),
		errors.Is(err, room.ErrNotConnected),
		errors.Is(err, room.ErrNoGame),
		errors.Is(err, room.ErrNotHost),
		errors.Is(err, room.ErrStaleVersion),
		errors.Is(err, room.ErrNotAllReady):
		a.writeRoomError(w, r, rm, pid, err)
	default:
		writeAPIError(w, http.StatusBadRequest, "bad_request", err.Error(), nil, nil)
	}
}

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

func (a *API) voteGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		GameID    string `json:"gameId"`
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
	if _, exists := a.catalog.Get(req.GameID); !exists {
		writeAPIError(w, http.StatusBadRequest, "bad_request", "Неизвестная игра", nil, nil)
		return
	}
	res, err := rm.Vote(pid, req.CommandID, req.GameID)
	if err != nil {
		a.writeCommandError(w, r, rm, pid, err)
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

func (a *API) sendChat(w http.ResponseWriter, r *http.Request) {
	var req chatReq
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
	res, err := rm.SendChatMessage(pid, req.Text)
	if err != nil {
		a.writeCommandError(w, r, rm, pid, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"seq": res.Seq, "version": res.Version})
}

func (a *API) setInGame(w http.ResponseWriter, r *http.Request) {
	var req struct {
		InGame bool `json:"inGame"`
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
	res, err := rm.SetInGame(pid, req.InGame)
	if err != nil {
		a.writeCommandError(w, r, rm, pid, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"seq": res.Seq, "version": res.Version})
}

func (a *API) updateGameTime(w http.ResponseWriter, r *http.Request) {
	var req struct {
		AddSeconds int64 `json:"addSeconds"`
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
	res, err := rm.UpdateGameTime(pid, req.AddSeconds)
	if err != nil {
		a.writeCommandError(w, r, rm, pid, err)
		return
	}
	if state := rm.Snapshot(); state.GameID != nil {
		for _, p := range state.Participants {
			if p.PID == pid && p.GameTimes != nil {
				if a.store != nil {
					_ = a.store.SaveUserGameTime(pid, *state.GameID, p.GameTimes[*state.GameID])
				}
			}
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"seq": res.Seq, "version": res.Version})
}

func (a *API) inviteUser(w http.ResponseWriter, r *http.Request) {
	var req inviteReq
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

	if a.mgr.IsUserBusyInOtherRoom(req.ToUsername, rm.Code()) {
		writeAPIError(w, http.StatusConflict, "user_busy", "Пользователь уже занят и играет в другой комнате", nil, nil)
		return
	}

	res, err := rm.InviteUser(pid, req.ToUsername)
	if err != nil {
		a.writeCommandError(w, r, rm, pid, err)
		return
	}
	inviteID, _ := res.Data.(string)
	if inviteID == "" {
		inviteID = fmt.Sprintf("inv_%d_%s", time.Now().UnixNano(), req.ToUsername)
	}

	pName := "Игрок"
	if state := rm.Snapshot(); true {
		for _, item := range state.Participants {
			if item.PID == pid {
				pName = item.Name
				break
			}
		}
	}

	inv := &db.Invite{
		ID:         inviteID,
		RoomCode:   rm.Code(),
		FromPID:    pid,
		FromName:   pName,
		ToUsername: req.ToUsername,
		Status:     "pending",
		CreatedAt:  time.Now(),
	}
	if a.store != nil {
		_ = a.store.SaveInvite(inv)
	}

	invJSON, _ := json.Marshal(map[string]any{
		"inviteId":   inv.ID,
		"roomCode":   inv.RoomCode,
		"fromPid":    inv.FromPID,
		"fromName":   inv.FromName,
		"toUsername": inv.ToUsername,
	})
	a.userHub.BroadcastInvite(req.ToUsername, string(invJSON))

	writeJSON(w, http.StatusOK, map[string]any{"seq": res.Seq, "version": res.Version})
}
