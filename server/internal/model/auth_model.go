package model

import "time"

const (
	SessionCookieName = "session_id"
	SessionDuration   = 7 * 24 * time.Hour
)

type RegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserResponse struct {
	ID        int64     `json:"id"`
	Username  string    `json:"username"`
	Role      string    `json:"role,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type LoginResult struct {
	User         UserResponse
	SessionToken string
	ExpiresAt    time.Time
}
