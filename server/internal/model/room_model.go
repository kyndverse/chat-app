package model

import "time"

type RoomType string
type RoomMemberRole string

const (
	RoomTypeDefault RoomType = "default"
	RoomTypeGroup   RoomType = "group"
)

const (
	RoomMemberOwner RoomMemberRole = "owner"
	RoomMemberAdmin RoomMemberRole = "admin"
	RoomMemberUser  RoomMemberRole = "member"
)

type Room struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	Type      RoomType  `json:"type"`
	CreatedBy *int64    `json:"created_by,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type RoomListItem struct {
	ID         int64           `json:"id"`
	Name       string          `json:"name"`
	Slug       string          `json:"slug"`
	Type       RoomType        `json:"type"`
	CreatedBy  *int64          `json:"created_by,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	MemberRole *RoomMemberRole `json:"member_role,omitempty"`
}

type RoomMember struct {
	RoomID   int64          `json:"room_id"`
	UserID   int64          `json:"user_id"`
	Role     RoomMemberRole `json:"role"`
	JoinedAt time.Time      `json:"joined_at"`
}

type RoomMemberResponse struct {
	RoomID   int64          `json:"room_id"`
	UserID   int64          `json:"user_id"`
	Username string         `json:"username"`
	Role     RoomMemberRole `json:"role"`
	JoinedAt time.Time      `json:"joined_at"`
}

type CreateRoomRequest struct {
	Name string `json:"name"`
}

type AddRoomMemberRequest struct {
	Username string `json:"username"`
}
