package route

import (
	"net/http"

	httpdelivery "github.com/kyndverse/chat-api/internal/delivery/http"
	"github.com/kyndverse/chat-api/internal/delivery/http/middleware"
	"github.com/kyndverse/chat-api/internal/usecase"
)

func NewRouter(
	authController *httpdelivery.AuthController,
	messageController *httpdelivery.MessageController,
	webSocketHandler *httpdelivery.WebSocketHandler,
	authUsecase *usecase.AuthUsecase,
	roomContoller *httpdelivery.RoomController,
) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/ws", webSocketHandler.HandleWebSocket)

	mux.Handle(
		"GET /api/rooms/{roomID}/messages",
		middleware.AuthMiddleware(
			authUsecase,
			http.HandlerFunc(
				messageController.ListMessages,
			),
		),
	)

	mux.HandleFunc(
		"POST /api/auth/register",
		authController.Register,
	)

	mux.HandleFunc(
		"POST /api/auth/login",
		authController.Login,
	)

	mux.Handle(
		"GET /api/auth/me",
		middleware.AuthMiddleware(
			authUsecase,
			http.HandlerFunc(authController.Me),
		),
	)

	mux.HandleFunc(
		"POST /api/auth/logout",
		authController.Logout,
	)

	mux.Handle(
		"GET /api/rooms",
		middleware.AuthMiddleware(
			authUsecase,
			http.HandlerFunc(
				roomContoller.List,
			),
		),
	)

	mux.Handle(
		"POST /api/rooms",
		middleware.AuthMiddleware(
			authUsecase,
			middleware.AdminMiddleware(
				http.HandlerFunc(
					roomContoller.Create,
				),
			),
		),
	)

	mux.Handle(
		"POST /api/rooms/{roomID}/members",
		middleware.AuthMiddleware(
			authUsecase,
			http.HandlerFunc(
				roomContoller.AddMember,
			),
		),
	)

	mux.Handle(
		"GET /api/rooms/{roomID}/members",
		middleware.AuthMiddleware(
			authUsecase,
			http.HandlerFunc(
				roomContoller.ListMembers,
			),
		),
	)

	mux.Handle(
		"POST /api/rooms/{roomID}/leave",
		middleware.AuthMiddleware(
			authUsecase,
			http.HandlerFunc(roomContoller.Leave),
		),
	)

	mux.Handle(
		"DELETE /api/rooms/{roomID}/members/{userID}",
		middleware.AuthMiddleware(
			authUsecase,
			http.HandlerFunc(
				roomContoller.RemoveMember,
			),
		),
	)

	return middleware.CORSMiddleware(mux)
}
