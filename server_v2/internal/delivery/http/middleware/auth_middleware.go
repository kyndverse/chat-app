package middleware

import (
	"crypto/sha256"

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
	token := c.Cookies("session_id")

	if token == "" {
		return fiber.ErrUnauthorized
	}

	hash := sha256.Sum256([]byte(token))
	session, err := m.sessionRepository.FindByTokenHash(c.Context(), hash[:])
	if err != nil {
		return fiber.ErrUnauthorized
	}

	auth.SetUserID(c, session.UserID)
	auth.SetSession(c, session)

	return c.Next()
}
