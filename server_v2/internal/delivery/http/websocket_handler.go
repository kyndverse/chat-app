package http

import (
	"log"

	ws "github.com/gofiber/contrib/v3/websocket"
	wsGateway "github.com/kyndverse/chat-api/internal/gateway/websocket"
)

type WebSocketHandler struct {
	hub            *wsGateway.Hub
	messageUsecase wsGateway.MessageUsecase
}

func NewWebSocketHandler(
	hub *wsGateway.Hub,
	messageUsecase wsGateway.MessageUsecase,
) *WebSocketHandler {
	return &WebSocketHandler{
		hub:            hub,
		messageUsecase: messageUsecase,
	}
}

func (h *WebSocketHandler) Handle(conn *ws.Conn) {
	userID, ok := conn.Locals("user_id").(int64)
	if !ok {
		log.Println("websocket: missing user_id")
		_ = conn.Close()
		return
	}

	username, ok := conn.Locals("username").(string)
	if !ok {
		log.Println("websocket: missing username")
		_ = conn.Close()
		return
	}

	roomID, ok := conn.Locals("room_id").(int64)
	if !ok {
		log.Println("websocket: missing room_id")
		_ = conn.Close()
		return
	}

	roomName, ok := conn.Locals("room_name").(string)
	if !ok {
		log.Println("websocket: missing room_name")
		_ = conn.Close()
		return
	}

	client := wsGateway.NewClient(
		h.hub,
		conn,
		userID,
		username,
		roomID,
		roomName,
		h.messageUsecase,
	)

	h.hub.Register(client)

	go client.WritePump()
	client.ReadPump()
}
