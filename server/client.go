package main

import (
	"context"
	"encoding/json"
	"log"
	"strings"

	"github.com/gorilla/websocket"
	"github.com/kyndverse/chat-api/internal/repository"
)

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte

	username string

	roomName string
	roomID   int64

	messageRepo *repository.MessageRepository
}

func (c *Client) ReadPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	for {
		var incoming IncomingMessage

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

			storedMessage, err := c.messageRepo.CreateMessage(
				context.Background(),
				c.roomID,
				c.username,
				content,
			)

			if err != nil {
				log.Println("failed to save message:", err)
				continue
			}

			message := OutgoingMessage{
				Type:      "message",
				ID:        storedMessage.ID,
				Username:  storedMessage.SenderUsername,
				Content:   storedMessage.Content,
				CreatedAt: storedMessage.CreatedAt,
			}

			payload, err := json.Marshal(message)
			if err != nil {
				log.Println("failed to marshal message:", err)
				continue
			}

			c.hub.broadcast <- BroadcastMessage{
				RoomID:  c.roomName,
				Message: payload,
			}

		case "typing_start":
			message := OutgoingMessage{
				Type:     "typing_start",
				Username: c.username,
			}

			payload, err := json.Marshal(message)
			if err != nil {
				continue
			}

			c.hub.broadcast <- BroadcastMessage{
				RoomID:  c.roomName,
				Message: payload,
			}

		case "typing_stop":
			message := OutgoingMessage{
				Type:     "typing_stop",
				Username: c.username,
			}

			payload, err := json.Marshal(message)
			if err != nil {
				continue
			}

			c.hub.broadcast <- BroadcastMessage{
				RoomID:  c.roomName,
				Message: payload,
			}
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
