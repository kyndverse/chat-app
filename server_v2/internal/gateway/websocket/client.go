package websocket

import (
	"context"
	"log"
	"strings"

	ws "github.com/gofiber/contrib/v3/websocket"
	"github.com/kyndverse/chat-api/internal/model"
)

type MessageUsecase interface {
	CreateMessage(
		ctx context.Context,
		request *model.CreateMessageRequest,
	) (*model.StoredMessage, error)

	TypingStart(roomID int64, username string)

	TypingStop(roomID int64, username string)
}

type Client struct {
	Hub            *Hub
	Conn           *ws.Conn
	Send           chan []byte
	UserID         int64
	Username       string
	RoomID         int64
	RoomName       string
	MessageUsecase MessageUsecase
}

func NewClient(
	hub *Hub,
	conn *ws.Conn,
	userID int64,
	username string,
	roomID int64,
	roomName string,
	messageUsecase MessageUsecase,
) *Client {
	return &Client{
		Hub:            hub,
		Conn:           conn,
		Send:           make(chan []byte, 256),
		UserID:         userID,
		Username:       username,
		RoomID:         roomID,
		RoomName:       roomName,
		MessageUsecase: messageUsecase,
	}
}

func (c *Client) ReadPump() {
	defer func() {
		c.Hub.unregister <- c

		if err := c.Conn.Close(); err != nil {
			log.Println(
				"websocket close error:",
				err,
			)
		}
	}()

	for {
		var incoming model.IncomingMessage

		if err := c.Conn.ReadJSON(&incoming); err != nil {
			log.Println(
				"websocket read error:",
				err,
			)

			return
		}

		switch incoming.Type {
		case "message":
			content := strings.TrimSpace(incoming.Content)

			if content == "" {
				continue
			}

			_, err := c.MessageUsecase.CreateMessage(
				context.Background(),
				&model.CreateMessageRequest{
					RoomID:  c.RoomID,
					UserID:  c.UserID,
					Content: content,
				},
			)

			if err != nil {
				// log.Println("create websocket message error:", err)
			}

		case "typing_start":
			c.MessageUsecase.TypingStart(
				c.RoomID,
				c.Username,
			)

		case "typing_stop":
			c.MessageUsecase.TypingStop(
				c.RoomID,
				c.Username,
			)
		}
	}
}

func (c *Client) WritePump() {
	defer func() {
		if err := c.Conn.Close(); err != nil {
			log.Println(
				"websocket close error:",
				err,
			)
		}
	}()

	for message := range c.Send {
		if err := c.Conn.WriteMessage(
			ws.TextMessage,
			message,
		); err != nil {
			log.Println(
				"websocket write error:",
				err,
			)

			return
		}
	}
}
