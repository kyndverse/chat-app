package model

import "time"

type CreateMessageRequest struct {
	RoomID  int64  `validate:"required" json:"room_id"`
	UserID  int64  `validate:"required" json:"user_id"`
	Content string `validate:"required" json:"content"`
}

type SearchMessageRequest struct {
	RoomID int64 `validate:"required,gt=0" json:"room_id"`
	Limit  int   `validate:"required,min=1,max=100" json:"limit"`
}

type IncomingMessage struct {
	Type    string `json:"type"`
	Content string `json:"content"`
}

type OutgoingMessage struct {
	Type      string    `json:"type"`
	ID        int64     `json:"id,omitempty"`
	Username  string    `json:"username"`
	Content   string    `json:"content,omitempty"`
	Users     []string  `json:"users,omitempty"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type StoredMessage struct {
	ID             int64     `json:"id"`
	RoomID         int64     `json:"-"`
	SenderUserID   int64     `json:"-"`
	SenderUsername string    `json:"username"`
	Content        string    `json:"content"`
	CreatedAt      time.Time `json:"created_at"`
}
