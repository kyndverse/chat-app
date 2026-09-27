package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/kyndverse/chat-api/internal/config"
	"github.com/kyndverse/chat-api/internal/handler"
	"github.com/kyndverse/chat-api/internal/middleware"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/kyndverse/chat-api/internal/service"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func websocketHandler(
	hub *Hub,
	messageRepo *repository.MessageRepository,
	w http.ResponseWriter,
	r *http.Request,
) {
	roomName := r.URL.Query().Get("room")
	username := r.URL.Query().Get("username")

	if roomName == "" {
		http.Error(
			w,
			"room is required",
			http.StatusBadRequest,
		)
		return
	}

	if username == "" {
		http.Error(
			w,
			"username is required",
			http.StatusBadRequest,
		)
		return
	}

	roomID, err := messageRepo.EnsureRoom(
		r.Context(),
		roomName,
	)

	if err != nil {
		log.Println("failed to ensure room:", err)

		http.Error(
			w,
			"internal server error",
			http.StatusInternalServerError,
		)

		return
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("failed to upgrade connection:", err)
		return
	}

	client := &Client{
		hub:         hub,
		conn:        conn,
		send:        make(chan []byte, 256),
		username:    username,
		roomName:    roomName,
		roomID:      roomID,
		messageRepo: messageRepo,
	}

	hub.register <- client

	go client.WritePump()

	client.ReadPump()
}

func main() {
	ctx := context.Background()

	db, err := config.NewDatabase(ctx)
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}
	defer db.Close()

	messageRepo := repository.NewMessageRepository(db)
	messageHandler := handler.NewMessageHandler(messageRepo)

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo)
	authHandler := handler.NewAuthHandler(authService)

	hub := NewHub()

	go hub.Run()

	mux := http.NewServeMux()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocketHandler(
			hub,
			messageRepo,
			w,
			r,
		)
	},
	)

	mux.HandleFunc(
		"GET /api/rooms/{room}/messages",
		messageHandler.ListMessages,
	)

	mux.HandleFunc(
		"POST /api/auth/register",
		authHandler.Register,
	)

	log.Println("server running on :8080")

	if err := http.ListenAndServe(":8080", middleware.CORSMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
