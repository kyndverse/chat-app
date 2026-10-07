package http

import (
	"net/http"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/usecase"
	"github.com/sirupsen/logrus"
)

type RoomMemberController struct {
	Log               *logrus.Logger
	RoomMemberUseCase *usecase.RoomMemberUseCase
}

func NewRoomMemberController(logger *logrus.Logger, roomMemberUseCase *usecase.RoomMemberUseCase) *RoomMemberController {
	return &RoomMemberController{
		Log:               logger,
		RoomMemberUseCase: roomMemberUseCase,
	}
}

func (r *RoomMemberController) AddMember(ctx fiber.Ctx) error {
	request := new(model.AddRoomMemberRequest)
	if err := ctx.Bind().Body(request); err != nil {
		r.Log.WithError(err).Warn("error parsing request body")
		return err
	}

	roomID, err := strconv.ParseInt(ctx.Params("roomID"), 10, 64)
	if err != nil {
		r.Log.WithError(err).Error("error parsing params")
		return err
	}

	request.RoomID = roomID

	result, err := r.RoomMemberUseCase.AddMember(ctx.Context(), request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.RoomMemberResponse]{
		Data: result,
	}

	return ctx.Status(http.StatusCreated).JSON(response)
}

func (r *RoomMemberController) ListMembers(ctx fiber.Ctx) error {
	roomID, err := strconv.ParseInt(ctx.Params("roomID"), 10, 64)
	if err != nil {
		r.Log.WithError(err).Error("error parsing params")
		return err
	}

	result, err := r.RoomMemberUseCase.ListMembers(ctx.Context(), roomID)
	if err != nil {
		return err
	}

	response := model.WebResponse[[]model.RoomMemberResponse]{
		Data: result,
	}

	return ctx.Status(http.StatusOK).JSON(response)
}

func (r *RoomMemberController) LeaveMember(ctx fiber.Ctx) error {
	roomID, err := strconv.ParseInt(ctx.Params("roomID"), 10, 64)
	if err != nil {
		r.Log.WithError(err).Error("error parsing params")
		return err
	}

	userId := auth.GetUserID(ctx)

	if err := r.RoomMemberUseCase.LeaveMember(ctx.Context(), roomID, userId); err != nil {
		return err
	}

	response := model.WebResponse[string]{
		Message: "Leave room successfully!",
	}

	return ctx.Status(http.StatusOK).JSON(response)
}

func (r *RoomMemberController) KickMember(ctx fiber.Ctx) error {
	roomID, err := strconv.ParseInt(ctx.Params("roomID"), 10, 64)
	if err != nil {
		r.Log.WithError(err).Error("error parsing params")
		return err
	}

	userID, err := strconv.ParseInt(ctx.Params("userID"), 10, 64)
	if err != nil {
		r.Log.WithError(err).Error("error parsing params")
		return err
	}

	if err := r.RoomMemberUseCase.LeaveMember(ctx.Context(), roomID, userID); err != nil {
		return err
	}

	response := model.WebResponse[bool]{
		Message: "Kick User successfully!",
	}

	return ctx.Status(http.StatusOK).JSON(response)
}
