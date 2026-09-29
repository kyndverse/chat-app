package websocket

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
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
			room, exists := h.rooms[client.roomID]

			if !exists {
				room = NewLiveRoom(
					client.roomID,
					client.roomName,
				)

				h.rooms[client.roomID] = room
			}

			room.clients[client] = true

			log.Printf(
				"%s joined room=%s(%d) total=%d\n",
				client.username,
				client.roomName,
				client.roomID,
				len(room.clients),
			)

			joinedMessage := model.OutgoingMessage{
				Type:     "user_joined",
				Username: client.username,
			}

			payload, err := json.Marshal(joinedMessage)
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

		case client := <-h.unregister:
			room, exists := h.rooms[client.roomID]

			if !exists {
				continue
			}

			if _, ok := room.clients[client]; !ok {
				continue
			}

			delete(
				room.clients,
				client,
			)

			close(client.send)

			leftMessage := model.OutgoingMessage{
				Type:     "user_left",
				Username: client.username,
			}

			payload, err := json.Marshal(leftMessage)
			if err == nil {
				broadcastToRoom(room, payload)
			}

			if len(room.clients) == 0 {
				delete(
					h.rooms,
					client.roomID,
				)
			}

			usersMessage := model.OutgoingMessage{
				Type:  "users",
				Users: getRoomUsers(room),
			}

			payload, err = json.Marshal(usersMessage)
			if err == nil {
				broadcastToRoom(room, payload)
			}

		case broadcast := <-h.broadcast:
			room, exists :=
				h.rooms[broadcast.RoomID]

			if !exists {
				continue
			}

			for client := range room.clients {
				select {
				case client.send <- broadcast.Message:

				default:
					close(client.send)

					delete(
						room.clients,
						client,
					)
				}
			}

		case request := <-h.kick:
			room, exists := h.rooms[request.RoomID]

			if !exists {
				continue
			}

			removed := false

			for client := range room.clients {
				if client.userID != request.UserID {
					continue
				}

				delete(
					room.clients,
					client,
				)

				close(client.send)

				removed = true
			}

			if !removed {
				continue
			}

			if len(room.clients) == 0 {
				delete(
					h.rooms,
					request.RoomID,
				)

				continue
			}

			usersMessage := model.OutgoingMessage{
				Type:  "user_left",
				Users: getRoomUsers(room),
			}

			payload, err := json.Marshal(usersMessage)
			if err == nil {
				broadcastToRoom(room, payload)
			}

			h.Broadcast(
				request.RoomID,
				payload,
			)
		}
	}
}

func (h *Hub) CreateClient(
	conn *websocket.Conn,
	send chan []byte,
	userID int64,
	username string,
	roomName string,
	roomID int64,
	messageUsecase MessageUsecase,
) *Client {
	return &Client{
		hub:            h,
		conn:           conn,
		send:           send,
		userID:         userID,
		username:       username,
		roomName:       roomName,
		roomID:         roomID,
		messageUsecase: messageUsecase,
	}
}

func (h *Hub) Broadcast(roomID int64, payload []byte) {
	h.broadcast <- BroadcastMessage{RoomID: roomID, Message: payload}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func getRoomUsers(room *LiveRoom) []string {
	users := make([]string, 0, len(room.clients))

	for client := range room.clients {
		users = append(users, client.username)
	}

	return users
}

func broadcastToRoom(room *LiveRoom, payload []byte) {
	for client := range room.clients {
		select {
		case client.send <- payload:
		default:
			close(client.send)
			delete(room.clients, client)
		}
	}
}

func (h *Hub) KickUser(
	roomID int64,
	userID int64,
) {
	h.kick <- KickRequest{
		RoomID: roomID,
		UserID: userID,
	}
}
