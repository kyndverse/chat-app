package route

import (
	"github.com/gofiber/contrib/v3/websocket"
	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/delivery/http"
	"github.com/kyndverse/chat-api/internal/delivery/http/middleware"
)

type RouteConfig struct {
	App                  *fiber.App
	AuthController       *http.AuthController
	MessageController    *http.MessageController
	RoomController       *http.RoomController
	RoomMemberController *http.RoomMemberController
	WebSocketHandler     *http.WebSocketHandler
	AuthMiddleware       *middleware.AuthMiddleware
	WebSocketMiddleware  *middleware.WebSocketMiddleware
}

func (c *RouteConfig) Setup() {
	c.SetupGuestRoute()
	c.SetupAuthRoute()
}

func (c *RouteConfig) SetupGuestRoute() {
	c.App.Post("/api/auth/register", c.AuthController.Register)
	c.App.Post("/api/auth/login", c.AuthController.Login)
}

func (c *RouteConfig) SetupAuthRoute() {
	c.App.Use(c.AuthMiddleware.Authenticate)

	c.App.Get("/ws", c.WebSocketMiddleware.Authorize, websocket.New(c.WebSocketHandler.Handle))

	c.App.Post("/api/auth/logout", c.AuthController.Logout)
	c.App.Get("/api/auth/me", c.AuthController.Me)

	c.App.Post("/api/rooms", c.RoomController.CreateGroup)
	c.App.Get("/api/rooms", c.RoomController.ListForUser)
	c.App.Get("/api/rooms/:roomID/messages", c.MessageController.Search)
	c.App.Post("/api/rooms/:roomID/members", c.RoomMemberController.AddMember)
	c.App.Get("/api/rooms/:roomID/members", c.RoomMemberController.ListMembers)
	c.App.Post("/api/rooms/:roomID/leave", c.RoomMemberController.LeaveMember)
	c.App.Delete("/api/rooms/:roomID/members/:userID", c.RoomMemberController.KickMember)
}
