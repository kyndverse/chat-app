package middleware

import (
	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/repository"
)

type AuthMiddleware struct {
	sessionRepository *repository.SessionRepository
}

func NewAuthMiddleware(sessionRepository *repository.SessionRepository) *AuthMiddleware {
	return &AuthMiddleware{
		sessionRepository: sessionRepository,
	}
}

func (m *AuthMiddleware) Authenticate(c fiber.Ctx) error {
	sessionID := c.Cookies("session_id")

	if sessionID == "" {
		return fiber.ErrUnauthorized
	}

	session, err := m.sessionRepository.FindBySessionID(c.Context(), sessionID)
	if err != nil {
		return fiber.ErrUnauthorized
	}

	auth.SetUserID(c, session.UserID)
	auth.SetSession(c, session)

	return c.Next()
}
