package config

import (
	"log"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	httpdelivery "github.com/kyndverse/chat-api/internal/delivery/http"
	"github.com/kyndverse/chat-api/internal/delivery/http/route"
	"github.com/kyndverse/chat-api/internal/gateway/websocket"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/kyndverse/chat-api/internal/usecase"
)

type BootstrapConfig struct {
	DB *pgxpool.Pool
}

func Bootstrap(config *BootstrapConfig) {
	userRepo := repository.NewUserRepository(config.DB)
	sessionRepo := repository.NewSessionRepository(config.DB)
	roomRepo := repository.NewRoomRepository(config.DB)
	messageRepo := repository.NewMessageRepository(config.DB)

	hub := websocket.NewHub()
	go hub.Run()

	messageUsecase := usecase.NewMessageUsecase(roomRepo, messageRepo, hub.Broadcast)
	authUsecase := usecase.NewAuthUsecase(userRepo, sessionRepo)

	authController := httpdelivery.NewAuthController(authUsecase)
	messageController := httpdelivery.NewMessageController(messageUsecase, roomRepo)
	roomController := httpdelivery.NewRoomHandler(roomRepo, userRepo, hub)
	webSocketHandler := httpdelivery.NewWebSocketHandler(hub, messageUsecase, authUsecase, roomRepo)

	router := route.NewRouter(authController, messageController, webSocketHandler, authUsecase, roomController)

	log.Println("server running on :8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}
