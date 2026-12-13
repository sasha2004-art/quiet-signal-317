package httpapi

import (
	"github.com/sasha2004-art/quiet-signal-317/internal/catalog"
	"github.com/sasha2004-art/quiet-signal-317/internal/room"
)

type accountDTO struct {
	Login       string `json:"login"`
	DisplayName string `json:"displayName"`
	AvatarURL   string `json:"avatarUrl,omitempty"`
}

type meDTO struct {
	PID     string      `json:"pid"`
	Account *accountDTO `json:"account,omitempty"`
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

type userDTO struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Name      string `json:"name"`
	CreatedAt string `json:"createdAt,omitempty"`
	Status    string `json:"status,omitempty"`
}

type chatReq struct {
	Text string `json:"text"`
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

// myRoomDTO — комната, в которой пользователь был (для блока «Ваши комнаты»).
type myRoomDTO struct {
	Code            string `json:"code"`
	GameID          string `json:"gameId,omitempty"`
	GameTitle       string `json:"gameTitle,omitempty"`
	Participants    int    `json:"participants"`
	MaxParticipants int    `json:"maxParticipants"`
	IsPersistent    bool   `json:"isPersistent"`
	UpdatedAt       string `json:"updatedAt"`
}
