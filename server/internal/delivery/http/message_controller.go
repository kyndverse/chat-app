package http

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/kyndverse/chat-api/internal/usecase"
)

type MessageController struct {
	messageUsecase *usecase.MessageUsecase
	roomRepo       *repository.RoomRepository
}

func NewMessageController(messageUsecase *usecase.MessageUsecase, roomRepo *repository.RoomRepository) *MessageController {
	return &MessageController{messageUsecase: messageUsecase, roomRepo: roomRepo}
}

func (h *MessageController) ListMessages(
	w http.ResponseWriter,
	r *http.Request,
) {
	currentUser, ok := auth.GetAuthenticatedUser(
		r.Context(),
	)

	if !ok {
		writeJSON(
			w,
			http.StatusUnauthorized,
			map[string]any{
				"error": "unauthorized",
			},
		)

		return
	}

	roomID, err := strconv.ParseInt(
		r.PathValue("roomID"),
		10,
		64,
	)

	if err != nil || roomID <= 0 {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid room id",
			},
		)

		return
	}

	room, err := h.roomRepo.FindByID(
		r.Context(),
		roomID,
	)

	if errors.Is(err, repository.ErrRoomNotFound) {
		writeJSON(
			w,
			http.StatusNotFound,
			map[string]any{
				"error": "room not found",
			},
		)

		return
	}

	if err != nil {
		log.Println(
			"find room error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	allowed, err := h.roomRepo.UserCanAccess(
		r.Context(),
		room.ID,
		currentUser.ID,
	)

	if err != nil {
		log.Println(
			"check room access error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	if !allowed {
		writeJSON(
			w,
			http.StatusForbidden,
			map[string]any{
				"error": "you do not have access to this room",
			},
		)

		return
	}

	limit := 50

	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)

		if err != nil || parsedLimit < 1 {
			writeJSON(
				w,
				http.StatusBadRequest,
				map[string]any{
					"error": "invalid limit",
				},
			)

			return
		}

		if parsedLimit > 100 {
			parsedLimit = 100
		}

		limit = parsedLimit
	}

	messages, err := h.messageUsecase.ListMessages(
		r.Context(),
		roomID,
		limit,
	)

	if err != nil {
		log.Println(
			"list messages error:",
			err,
		)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		messages,
	)
}
