package model

import (
	"time"

	"github.com/kyndverse/chat-api/internal/domain/entity"
)

type CreateGroupRequest struct {
	Name      string `validate:"required" json:"name"`
	Slug      string `json:"-"`
	CreatorID int64  `json:"-"`
}

type CreateGroupResponse struct {
	ID        int64           `json:"id"`
	Name      string          `json:"name"`
	Slug      string          `json:"slug"`
	Type      entity.RoomType `json:"type,omitempty"`
	CreatedBy *int64          `json:"created_by,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

type RoomListItem struct {
	ID         int64                  `json:"id"`
	Name       string                 `json:"name"`
	Slug       string                 `json:"slug"`
	Type       entity.RoomType        `json:"type"`
	CreatedBy  *int64                 `json:"created_by,omitempty"`
	CreatedAt  time.Time              `json:"created_at"`
	MemberRole *entity.RoomMemberRole `json:"member_role,omitempty"`
}
