package auth

import (
	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/domain/entity"
)

const (
	userIDKey  = "user_id"
	sessionKey = "session"
)

func SetUserID(c fiber.Ctx, userID int64) {
	c.Locals(userIDKey, userID)
}

func GetUserID(c fiber.Ctx) int64 {
	return c.Locals(userIDKey).(int64)
}

func SetSession(c fiber.Ctx, session *entity.Session) {
	c.Locals(sessionKey, session)
}

func GetSession(c fiber.Ctx) *entity.Session {
	return c.Locals(sessionKey).(*entity.Session)
}
