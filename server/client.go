package main

import (
	"encoding/json"
	"log"

	"github.com/gorilla/websocket"
)

type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte

	username string
	roomID   string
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
			if incoming.Content == "" {
				continue
			}

			message := OutgoingMessage{
				Type:     "message",
				Username: c.username,
				Content:  incoming.Content,
			}

			payload, err := json.Marshal(message)
			if err != nil {
				continue
			}

			c.hub.broadcast <- BroadcastMessage{
				RoomID:  c.roomID,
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
				RoomID:  c.roomID,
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
				RoomID:  c.roomID,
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
