package config

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/delivery/http"
	"github.com/kyndverse/chat-api/internal/delivery/http/middleware"
	"github.com/kyndverse/chat-api/internal/delivery/http/route"
	"github.com/kyndverse/chat-api/internal/gateway/websocket"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/kyndverse/chat-api/internal/usecase"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

type BootstrapConfig struct {
	DB       *gorm.DB
	App      *fiber.App
	Log      *logrus.Logger
	Validate *validator.Validate
	Config   *viper.Viper
}

func Bootstrap(config *BootstrapConfig) {
	hub := websocket.NewHub()
	go hub.Run()

	// Setup repository
	userRepository := repository.NewUserRepository(config.Log)
	sessionRepository := repository.NewSessionRepository(config.Log, config.DB)
	messageRepository := repository.NewMessageRepository(config.Log)
	roomRepository := repository.NewRoomRepository(config.Log)
	roomMemberRepository := repository.NewRoomMemberRepository(config.Log)

	// Setup usecase
	authUseCase := usecase.NewAuthUseCase(config.DB, config.Log, userRepository, sessionRepository, config.Validate)
	messageUseCase := usecase.NewMessageUseCase(config.DB, config.Log, messageRepository, userRepository, config.Validate, hub.Broadcast)
	roomUseCase := usecase.NewRoomUseCase(config.DB, config.Log, roomRepository, roomMemberRepository, config.Validate)
	roomMemberUseCase := usecase.NewRoomMemberUseCase(config.DB, config.Log, roomRepository, roomMemberRepository, userRepository, config.Validate, hub)
	webSocketUseCase := usecase.NewWebSocketUseCase(config.DB, config.Log, roomRepository, roomMemberRepository, userRepository)

	// Setup controller
	authController := http.NewAuthController(config.Log, authUseCase)
	messageController := http.NewMessageController(config.Log, messageUseCase)
	roomController := http.NewRoomController(config.Log, roomUseCase)
	roomMemberController := http.NewRoomMemberController(config.Log, roomMemberUseCase)

	// Websocket
	websocketHandler := http.NewWebSocketHandler(hub, messageUseCase)

	// setup middleware
	authMiddleware := middleware.NewAuthMiddleware(sessionRepository)
	websocketMiddleware := middleware.NewWebSocketMiddleware(webSocketUseCase)

	routeConfig := route.RouteConfig{
		App:                  config.App,
		AuthMiddleware:       authMiddleware,
		WebSocketMiddleware:  websocketMiddleware,
		AuthController:       authController,
		MessageController:    messageController,
		RoomController:       roomController,
		RoomMemberController: roomMemberController,
		WebSocketHandler:     websocketHandler,
	}

	routeConfig.Setup()
}
