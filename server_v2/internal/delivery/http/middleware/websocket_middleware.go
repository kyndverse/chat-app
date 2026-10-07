package middleware

import (
	"strconv"

	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/usecase"
)

type WebSocketMiddleware struct {
	webSocketUseCase *usecase.WebSocketUseCase
}

func NewWebSocketMiddleware(
	webSocketUseCase *usecase.WebSocketUseCase,
) *WebSocketMiddleware {
	return &WebSocketMiddleware{
		webSocketUseCase: webSocketUseCase,
	}
}

func (w *WebSocketMiddleware) Authorize(c fiber.Ctx) error {
	if !websocket.IsWebSocketUpgrade(c) {
		return fiber.ErrUpgradeRequired
	}

	roomID, err := strconv.ParseInt(c.Query("room_id"), 10, 64)
	if err != nil || roomID <= 0 {
		return fiber.NewError(
			fiber.StatusBadRequest,
			"invalid room id",
		)
	}

	userID := auth.GetUserID(c)

	access, err := w.webSocketUseCase.Authorize(
		c.Context(),
		userID,
		roomID,
	)
	if err != nil {
		return err
	}

	c.Locals("user_id", access.UserID)
	c.Locals("username", access.Username)

	c.Locals("room_id", access.RoomID)
	c.Locals("room_name", access.RoomName)

	return c.Next()
}
