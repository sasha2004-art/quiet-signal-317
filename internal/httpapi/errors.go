package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

func writeAPIError(w http.ResponseWriter, status int, code, message string, details any, snapshot *snapshotDTO) {
	writeJSON(w, status, errorEnvelope{Error: errorBody{
		Code:     code,
		Message:  message,
		Details:  details,
		Snapshot: snapshot,
	}})
}

func (a *API) writeRoomError(w http.ResponseWriter, r *http.Request, rm *room.Room, pid string, err error) {
	var (
		status  = http.StatusInternalServerError
		code    = "internal"
		message = "internal server error"
	)

	switch {
	case errors.Is(err, room.ErrRoomNotFound):
		status, code, message = http.StatusNotFound, "room_not_found", "Комната не найдена"
	case errors.Is(err, room.ErrNotMember):
		status, code, message = http.StatusForbidden, "forbidden_not_member", "Вы не участник комнаты"
	case errors.Is(err, room.ErrNotHost):
		status, code, message = http.StatusForbidden, "forbidden_not_host", "Действие доступно только хосту"
	case errors.Is(err, room.ErrRoomFull):
		status, code, message = http.StatusConflict, "room_full", "В комнате нет свободных мест"
	case errors.Is(err, room.ErrStaleVersion):
		status, code, message = http.StatusConflict, "stale_version", "Версия комнаты устарела"
	case errors.Is(err, room.ErrNotAllReady):
		status, code, message = http.StatusConflict, "not_all_ready", "Не все участники готовы"
	case errors.Is(err, room.ErrNotConnected):
		status, code, message = http.StatusConflict, "not_connected", "Участник не в сети"
	case errors.Is(err, room.ErrInvalidName):
		status, code, message = http.StatusBadRequest, "bad_request", "Имя должно быть от 1 до 24 символов"
	case errors.Is(err, room.ErrEmptyCommand):
		status, code, message = http.StatusBadRequest, "bad_request", "commandId обязателен"
	case errors.Is(err, room.ErrNoGame):
		status, code, message = http.StatusConflict, "no_game", "Игра ещё не выбрана"
	case errors.Is(err, room.ErrTooManyRooms):
		status, code, message = http.StatusConflict, "too_many_rooms", "Слишком много постоянных комнат"
	case errors.Is(err, room.ErrParticipantConnected):
		status, code, message = http.StatusConflict, "participant_connected", "Участник ещё в сети"
	case errors.Is(err, room.ErrCannotKickSelf):
		status, code, message = http.StatusConflict, "cannot_kick_self", "Нельзя кикнуть самого себя"
	default:
		slog.Error("api.internal", "path", r.URL.Path, "err", err)
	}

	var snapshot *snapshotDTO
	if status == http.StatusConflict && (code == "stale_version" || code == "not_all_ready") && rm != nil {
		s := a.snapshot(r, rm.Snapshot(), pid)
		snapshot = &s
	}
	writeAPIError(w, status, code, message, nil, snapshot)
}
