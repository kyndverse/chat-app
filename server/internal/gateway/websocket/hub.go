package websocket

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
	"github.com/kyndverse/chat-api/internal/model"
)

type BroadcastMessage struct {
	RoomID  string
	Message []byte
}

type Hub struct {
	rooms      map[string]*Room
	register   chan *Client
	unregister chan *Client
	broadcast  chan BroadcastMessage
}

func NewHub() *Hub {
	return &Hub{
		rooms:      make(map[string]*Room),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		broadcast:  make(chan BroadcastMessage),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			room, exists := h.rooms[client.roomName]

			if !exists {
				room = NewRoom(client.roomName)
				h.rooms[client.roomName] = room
			}

			room.clients[client] = true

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
			room, exists := h.rooms[client.roomName]
			if !exists {
				continue
			}

			if _, ok := room.clients[client]; !ok {
				continue
			}

			delete(room.clients, client)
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
				delete(h.rooms, client.roomName)
				continue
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
			room, exists := h.rooms[broadcast.RoomID]
			if !exists {
				continue
			}

			for client := range room.clients {
				select {
				case client.send <- broadcast.Message:

				default:
					close(client.send)
					delete(room.clients, client)

					log.Println(
						"client removed because send buffer is full",
					)
				}
			}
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

func (h *Hub) Broadcast(roomID string, payload []byte) {
	h.broadcast <- BroadcastMessage{RoomID: roomID, Message: payload}
}

func (h *Hub) Register(client *Client) {
	h.register <- client
}

func getRoomUsers(room *Room) []string {
	users := make([]string, 0, len(room.clients))

	for client := range room.clients {
		users = append(users, client.username)
	}

	return users
}

func broadcastToRoom(room *Room, payload []byte) {
	for client := range room.clients {
		select {
		case client.send <- payload:
		default:
			close(client.send)
			delete(room.clients, client)
		}
	}
}
