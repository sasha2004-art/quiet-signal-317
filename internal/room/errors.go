package room

import "errors"

var (
	ErrRoomNotFound = errors.New("room not found")
	ErrNotMember    = errors.New("not a member")
	ErrNotHost      = errors.New("not a host")
	ErrRoomFull     = errors.New("room is full")
	ErrStaleVersion = errors.New("stale version")
	ErrNotAllReady  = errors.New("not all participants are ready")
	ErrNotConnected = errors.New("participant is not connected")
	ErrInvalidName  = errors.New("invalid name")
	ErrEmptyCommand = errors.New("empty command id")
	ErrNoGame       = errors.New("game is not selected")
	ErrUserBusy     = errors.New("пользователь уже находится в игре в другой комнате")
	ErrTooManyRooms = errors.New("too many persistent rooms")
	// ErrParticipantConnected — нельзя освободить место участника, который в сети.
	ErrParticipantConnected = errors.New("participant is connected")
	// ErrCannotKickSelf — хост не может кикнуть самого себя.
	ErrCannotKickSelf = errors.New("cannot kick the host")
)
