package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"github.com/kyndverse/chat-api/internal/repository"
)

type MessageHandler struct {
	messageRepo *repository.MessageRepository
}

func NewMessageHandler(
	messageRepo *repository.MessageRepository,
) *MessageHandler {
	return &MessageHandler{
		messageRepo: messageRepo,
	}
}

func (h *MessageHandler) ListMessages(
	w http.ResponseWriter,
	r *http.Request,
) {
	roomName := r.PathValue("room")

	if roomName == "" {
		http.Error(
			w,
			"room is required",
			http.StatusBadRequest,
		)
		return
	}

	limit := 50

	if rawLimit := r.URL.Query().Get("limit"); rawLimit != "" {
		parsedLimit, err := strconv.Atoi(rawLimit)

		if err != nil || parsedLimit < 1 {
			http.Error(
				w,
				"invalid limit",
				http.StatusBadRequest,
			)
			return
		}

		if parsedLimit > 100 {
			parsedLimit = 100
		}

		limit = parsedLimit
	}

	messages, err := h.messageRepo.ListMessages(
		r.Context(),
		roomName,
		limit,
	)

	if err != nil {
		log.Println("failed to list messages:", err)

		http.Error(
			w,
			"internal server error",
			http.StatusInternalServerError,
		)

		return
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(messages); err != nil {
		log.Println("failed to encode messages:", err)
	}
}
