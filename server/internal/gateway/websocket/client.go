package websocket

import (
	"log"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/kyndverse/chat-api/internal/model"
)

type MessageUsecase interface {
	CreateMessage(roomName string, roomID int64, userID int64, content string)
	TypingStart(roomName string, username string)
	TypingStop(roomName string, username string)
}

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte

	userID int64
	username string

	roomName string
	roomID   int64

	messageUsecase MessageUsecase
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		var incoming model.IncomingMessage

		err := c.conn.ReadJSON(&incoming)
		if err != nil {
			log.Println("read error:", err)
			break
		}

		switch incoming.Type {
		case "message":
			content := strings.TrimSpace(incoming.Content)

			if content == "" {
				continue
			}

			c.messageUsecase.CreateMessage(c.roomName, c.roomID, c.userID, content)

		case "typing_start":
			c.messageUsecase.TypingStart(c.roomName, c.username)

		case "typing_stop":
			c.messageUsecase.TypingStop(c.roomName, c.username)
		}
	}
}

func (c *Client) WritePump() {
	defer c.conn.Close()

	for message := range c.send {
		err := c.conn.WriteMessage(
			websocket.TextMessage,
			message,
		)

		if err != nil {
			log.Println("write error:", err)
			break
		}
	}
}
