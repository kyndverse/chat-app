package http

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/usecase"
	"github.com/sirupsen/logrus"
)

type MessageController struct {
	Log            *logrus.Logger
	MessageUseCase *usecase.MessageUseCase
}

func NewMessageController(logger *logrus.Logger, messageUseCase *usecase.MessageUseCase) *MessageController {
	return &MessageController{
		Log:            logger,
		MessageUseCase: messageUseCase,
	}
}

func (m *MessageController) Search(ctx fiber.Ctx) error {
	roomID, err := strconv.ParseInt(ctx.Params("roomID"), 10, 64)
	if err != nil {
		m.Log.WithError(err).Warn("error parsing params")
		return fiber.ErrBadRequest
	}

	request := &model.SearchMessageRequest{
		Limit:  fiber.Query(ctx, "limit", 20),
		RoomID: roomID,
	}

	messages, err := m.MessageUseCase.Search(ctx.Context(), request)
	if err != nil {
		return err
	}

	response := &model.WebResponse[[]model.StoredMessage]{
		Data: messages,
	}

	return ctx.Status(http.StatusOK).JSON(response)
}
