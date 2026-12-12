package httpapi

import (
	"github.com/sasha2004-art/quiet-signal-317/internal/catalog"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

type meDTO struct {
	PID string `json:"pid"`
}

type snapshotDTO struct {
	Room  room.State     `json:"room"`
	You   meDTO          `json:"you"`
	Games []catalog.Game `json:"games"`
	Seq   int64          `json:"seq"`
}

type snapshotEventDTO struct {
	Room  room.State     `json:"room"`
	You   meDTO          `json:"you"`
	Games []catalog.Game `json:"games"`
	Seq   int64          `json:"seq"`
	Reset bool           `json:"reset"`
}

type errorBody struct {
	Code     string       `json:"code"`
	Message  string       `json:"message"`
	Details  any          `json:"details,omitempty"`
	Snapshot *snapshotDTO `json:"snapshot,omitempty"`
}

type errorEnvelope struct {
	Error errorBody `json:"error"`
}

type registerReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

type loginReq struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type userDTO struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
	Status   string `json:"status,omitempty"`
}

type chatReq struct {
	Text string `json:"text"`
}

type chatMessageDTO struct {
	ID         string `json:"id"`
	PID        string `json:"pid"`
	SenderName string `json:"senderName"`
	Text       string `json:"text"`
	TS         string `json:"ts"`
}

type inviteReq struct {
	ToUsername string `json:"toUsername"`
}

type inviteDTO struct {
	InviteID   string `json:"inviteId"`
	RoomCode   string `json:"roomCode"`
	FromPID    string `json:"fromPid"`
	FromName   string `json:"fromName"`
	ToUsername string `json:"toUsername"`
	CreatedAt  string `json:"createdAt"`
}

