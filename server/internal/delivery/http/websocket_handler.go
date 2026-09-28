package http

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/websocket"
	ws "github.com/kyndverse/chat-api/internal/gateway/websocket"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/kyndverse/chat-api/internal/usecase"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		return origin == "http://localhost:5173"
	},
}

type WebSocketHandler struct {
	hub            *ws.Hub
	messageUsecase *usecase.MessageUsecase
	authUsecase    *usecase.AuthUsecase
	roomRepo       *repository.RoomRepository
}

func NewWebSocketHandler(
	hub *ws.Hub,
	messageUsecase *usecase.MessageUsecase,
	authUsecase *usecase.AuthUsecase,
	roomRepo *repository.RoomRepository,
) *WebSocketHandler {
	return &WebSocketHandler{
		hub:            hub,
		messageUsecase: messageUsecase,
		authUsecase:    authUsecase,
		roomRepo:       roomRepo,
	}
}

func (h *WebSocketHandler) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(model.SessionCookieName)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := h.authUsecase.AuthenticateSession(r.Context(), cookie.Value)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	roomID, err := strconv.ParseInt(
		r.URL.Query().Get("room_id"),
		10,
		64,
	)

	if err != nil || roomID <= 0 {
		http.Error(
			w,
			"invalid room id",
			http.StatusBadRequest,
		)

		return
	}

	/*
		|--------------------------------------------------------------------------
		| Find Room
		|--------------------------------------------------------------------------
	*/

	room, err := h.roomRepo.FindByID(
		r.Context(),
		roomID,
	)

	if errors.Is(err, repository.ErrRoomNotFound) {
		http.Error(
			w,
			"room not found",
			http.StatusNotFound,
		)

		return
	}

	if err != nil {
		log.Println(
			"find room error:",
			err,
		)

		http.Error(
			w,
			"internal server error",
			http.StatusInternalServerError,
		)

		return
	}

	/*
		|--------------------------------------------------------------------------
		| Authorization
		|--------------------------------------------------------------------------
	*/

	allowed, err := h.roomRepo.UserCanAccess(
		r.Context(),
		room.ID,
		user.ID,
	)

	if err != nil {
		log.Println(
			"check room access error:",
			err,
		)

		http.Error(
			w,
			"internal server error",
			http.StatusInternalServerError,
		)

		return
	}

	if !allowed {
		http.Error(
			w,
			"forbidden",
			http.StatusForbidden,
		)

		return
	}

	/*
		|--------------------------------------------------------------------------
		| Upgrade
		|--------------------------------------------------------------------------
	*/

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("failed to upgrade connection:", err)
		return
	}

	client := h.hub.CreateClient(
		conn,
		make(chan []byte, 256),
		user.ID,
		user.Username,
		room.Name,
		roomID,
		h.messageUsecase,
	)

	h.hub.Register(client)

	go client.WritePump()

	client.ReadPump()
}
