package websocket

import (
	"encoding/json"

	"github.com/kyndverse/chat-api/internal/model"
)

type BroadcastMessage struct {
	RoomID  int64
	Message []byte
}

type KickRequest struct {
	RoomID int64
	UserID int64
}

type Hub struct {
	rooms      map[int64]*LiveRoom
	register   chan *Client
	unregister chan *Client
	broadcast  chan BroadcastMessage
	kick       chan KickRequest
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[int64]*LiveRoom),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan BroadcastMessage),
		kick:       make(chan KickRequest, 32),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.handleRegister(client)

		case client := <-h.unregister:
			h.handleUnregister(client)

		case message := <-h.broadcast:
			h.handleBroadcast(message)

		case request := <-h.kick:
			h.handleKick(request)
		}
	}
}

func (h *Hub) handleRegister(client *Client) {
	room, exists := h.rooms[client.RoomID]

	if !exists {
		room = NewLiveRoom(client.RoomID, client.RoomName)

		h.rooms[client.RoomID] = room
	}

	room.clients[client] = true

	// log.Printf(
	// 	"%s joined room=%s(%d) total=%d",
	// 	client.Username,
	// 	client.RoomName,
	// 	client.RoomID,
	// 	len(room.clients),
	// )

	h.broadcastEvent(room, model.OutgoingMessage{
		Type:     "user_joined",
		Username: client.Username,
	},
	)

	h.broadcastUsers(room)
}

func (h *Hub) handleUnregister(client *Client) {
	room, exists := h.rooms[client.RoomID]

	if !exists {
		return
	}

	if _, exists := room.clients[client]; !exists {
		return
	}

	delete(room.clients, client)
	close(client.Send)

	// log.Printf(
	// 	"%s left room=%s(%d) total=%d",
	// 	client.Username,
	// 	client.RoomName,
	// 	client.RoomID,
	// 	len(room.clients),
	// )

	if len(room.clients) == 0 {
		delete(h.rooms, client.RoomID)

		return
	}

	h.broadcastEvent(room, model.OutgoingMessage{
		Type:     "user_left",
		Username: client.Username,
	},
	)

	h.broadcastUsers(room)
}

func (h *Hub) handleBroadcast(message BroadcastMessage) {
	room, exists := h.rooms[message.RoomID]

	if !exists {
		return
	}

	broadcastToRoom(room, message.Message)
}

func (h *Hub) handleKick(request KickRequest) {
	room, exists := h.rooms[request.RoomID]

	if !exists {
		return
	}

	var username string
	removed := false

	for client := range room.clients {
		if client.UserID != request.UserID {
			continue
		}

		username = client.Username

		delete(room.clients, client)
		close(client.Send)

		removed = true
	}

	if !removed {
		return
	}

	if len(room.clients) == 0 {
		delete(h.rooms, request.RoomID)

		return
	}

	leftMessage := model.OutgoingMessage{
		Type:     "user_left",
		Username: username,
	}

	payload, err := json.Marshal(leftMessage)
	if err == nil {
		broadcastToRoom(room, payload)
	}

	usersMessage := model.OutgoingMessage{
		Type:  "users",
		Users: getRoomUsers(room),
	}

	payload, err = json.Marshal(usersMessage)

	if err == nil {
		broadcastToRoom(room, payload)
	}
}

func (h *Hub) Broadcast(roomID int64, payload []byte) {
	h.broadcast <- BroadcastMessage{RoomID: roomID, Message: payload}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func (h *Hub) KickUser(roomID int64, userID int64) {
	h.kick <- KickRequest{
		RoomID: roomID,
		UserID: userID,
	}
}

func (h *Hub) broadcastEvent(room *LiveRoom, event model.OutgoingMessage) {
	payload, err := json.Marshal(event)

	if err != nil {
		// log.Println(
		// 	"marshal websocket event:",
		// 	err,
		// )

		return
	}

	broadcastToRoom(room, payload)
}

func (h *Hub) broadcastUsers(room *LiveRoom) {
	h.broadcastEvent(
		room,
		model.OutgoingMessage{
			Type:  "users",
			Users: getRoomUsers(room),
		},
	)
}

func getRoomUsers(room *LiveRoom) []string {
	users := make([]string, 0, len(room.clients))

	for client := range room.clients {
		users = append(users, client.Username)
	}

	return users
}

func broadcastToRoom(room *LiveRoom, payload []byte) {
	for client := range room.clients {

		select {
		case client.Send <- payload:

		default:
			close(client.Send)

			delete(room.clients, client)
		}
	}
}
