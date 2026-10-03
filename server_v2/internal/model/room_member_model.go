package model

import (
	"time"

	"github.com/kyndverse/chat-api/internal/domain/entity"
)

type AddRoomMemberRequest struct {
	RoomID   int64  `json:"-"`
	Username string `validate:"required" json:"username"`
}

type RoomMemberResponse struct {
	RoomID   int64                 `json:"room_id"`
	UserID   int64                 `json:"user_id"`
	Username string                `json:"username"`
	Role     entity.RoomMemberRole `json:"role"`
	JoinedAt time.Time             `json:"joined_at"`
}
