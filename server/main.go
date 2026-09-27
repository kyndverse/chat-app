package main

import (
	"context"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/kyndverse/chat-api/internal/config"
	"github.com/kyndverse/chat-api/internal/handler"
	"github.com/kyndverse/chat-api/internal/middleware"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/kyndverse/chat-api/internal/service"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")

		return origin == "http://localhost:5173"
	},
}

func websocketHandler(
	hub *Hub,
	messageRepo *repository.MessageRepository,
	authService *service.AuthService,
	w http.ResponseWriter,
	r *http.Request,
) {
	roomName := r.URL.Query().Get("room")

	if roomName == "" {
		http.Error(
			w,
			"room is required",
			http.StatusBadRequest,
		)
		return
	}

	// Authenticate BEFORE WebSocket upgrade.
	cookie, err := r.Cookie(
		model.SessionCookieName,
	)

	user, err := authService.AuthenticateSession(
		r.Context(),
		cookie.Value,
	)

	if err != nil {
		http.Error(
			w,
			"unauthorized",
			http.StatusUnauthorized,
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
		username:    user.Username,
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
	userRepo := repository.NewUserRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	authService := service.NewAuthService(userRepo, sessionRepo)

	messageHandler := handler.NewMessageHandler(messageRepo)
	authHandler := handler.NewAuthHandler(authService)

	hub := NewHub()

	go hub.Run()

	mux := http.NewServeMux()

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocketHandler(
			hub,
			messageRepo,
			authService,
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

	mux.HandleFunc(
		"POST /api/auth/login",
		authHandler.Login,
	)

	mux.Handle(
		"GET /api/auth/me",
		middleware.AuthMiddleware(
			authService,
			http.HandlerFunc(authHandler.Me),
		),
	)

	log.Println("server running on :8080")

	if err := http.ListenAndServe(":8080", middleware.CORSMiddleware(mux)); err != nil {
		log.Fatal(err)
	}
}
