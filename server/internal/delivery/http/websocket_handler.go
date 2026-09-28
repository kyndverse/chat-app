package http

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	ws "github.com/kyndverse/chat-api/internal/gateway/websocket"
	"github.com/kyndverse/chat-api/internal/model"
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
}

func NewWebSocketHandler(
	hub *ws.Hub,
	messageUsecase *usecase.MessageUsecase,
	authUsecase *usecase.AuthUsecase,
) *WebSocketHandler {
	return &WebSocketHandler{
		hub:            hub,
		messageUsecase: messageUsecase,
		authUsecase:    authUsecase,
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

	roomName := r.URL.Query().Get("room")

	if roomName == "" {
		http.Error(w, "room is required", http.StatusBadRequest)
		return
	}

	roomID, err := h.messageUsecase.EnsureRoom(r.Context(), roomName)
	if err != nil {
		log.Println("failed to ensure room:", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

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
		roomName,
		roomID,
		h.messageUsecase,
	)

	h.hub.Register(client)

	go client.WritePump()

	client.ReadPump()
}
