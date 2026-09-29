package route

import (
	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/delivery/http"
	"github.com/kyndverse/chat-api/internal/delivery/http/middleware"
)

type RouteConfig struct {
	App            *fiber.App
	AuthController *http.AuthController
	AuthMiddleware *middleware.AuthMiddleware
}

func (c *RouteConfig) Setup() {
	c.SetupGuestRoute()
	c.SetupAuthRoute()
}

func (c *RouteConfig) SetupGuestRoute() {
	c.App.Post("api/auth/register", c.AuthController.Register)
}

func (c *RouteConfig) SetupAuthRoute() {
	c.App.Use(c.AuthMiddleware.Authenticate)
}
