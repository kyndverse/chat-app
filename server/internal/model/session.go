package model

import "time"

const (
	SessionCookieName = "session_id"
	SessionDuration   = 7 * 24 * time.Hour
)

type Session struct {
	ID        int64
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}
