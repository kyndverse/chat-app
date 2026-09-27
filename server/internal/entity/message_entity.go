package entity

import "time"

type StoredMessage struct {
	ID             int64
	RoomID         int64
	SenderUsername string
	Content        string
	CreatedAt      time.Time
}
