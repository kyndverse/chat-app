package config

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/delivery/http"
	"github.com/kyndverse/chat-api/internal/delivery/http/middleware"
	"github.com/kyndverse/chat-api/internal/delivery/http/route"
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
	// Setup repository
	userRepository := repository.NewUserRepository(config.Log)
	sessionRepository := repository.NewSessionRepository(config.Log, config.DB)

	// Setup usecase
	authUseCase := usecase.NewAuthUseCase(config.DB, config.Log, userRepository, sessionRepository, config.Validate)

	// Setup controller
	authController := http.NewAuthController(config.Log, authUseCase)

	// setup middleware
	authMiddleware := middleware.NewAuthMiddleware(sessionRepository)

	routeConfig := route.RouteConfig{
		App:            config.App,
		AuthMiddleware: authMiddleware,
		AuthController: authController,
	}

	routeConfig.Setup()
}
