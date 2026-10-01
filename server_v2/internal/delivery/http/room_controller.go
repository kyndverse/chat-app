package http

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/usecase"
	"github.com/sirupsen/logrus"
)

type RoomController struct {
	Log         *logrus.Logger
	RoomUseCase *usecase.RoomUseCase
}

func NewRoomController(logger *logrus.Logger, roomUseCase *usecase.RoomUseCase) *RoomController {
	return &RoomController{
		Log:         logger,
		RoomUseCase: roomUseCase,
	}
}

func (r *RoomController) CreateGroup(ctx fiber.Ctx) error {
	request := new(model.CreateGroupRequest)
	if err := ctx.Bind().Body(request); err != nil {
		r.Log.WithError(err).Warn("error parsing request body")
		return err
	}

	currentUserID := auth.GetUserID(ctx)
	request.CreatorID = currentUserID

	group, err := r.RoomUseCase.CreateGroup(ctx.Context(), request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.CreateGroupResponse]{
		Data: group,
	}

	return ctx.Status(http.StatusCreated).JSON(response)
}

func (r *RoomController) ListForUser(ctx fiber.Ctx) error {
	userID := auth.GetUserID(ctx)

	list, err := r.RoomUseCase.ListForUser(ctx.Context(), userID)
	if err != nil {
		return err
	}

	response := model.WebResponse[[]model.RoomListItem]{
		Data: list,
	}

	return ctx.Status(http.StatusOK).JSON(response)
}
