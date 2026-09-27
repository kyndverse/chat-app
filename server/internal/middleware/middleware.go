package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/service"
)

func CORSMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")

			if origin == "http://localhost:5173" {
				w.Header().Set(
					"Access-Control-Allow-Origin",
					origin,
				)

				w.Header().Set(
					"Access-Control-Allow-Credentials",
					"true",
				)

				w.Header().Set(
					"Vary",
					"Origin",
				)
			}

			w.Header().Set(
				"Access-Control-Allow-Methods",
				"GET, POST, OPTIONS",
			)

			w.Header().Set(
				"Access-Control-Allow-Headers",
				"Content-Type",
			)

			if r.Method == http.MethodOptions {
				w.WriteHeader(
					http.StatusNoContent,
				)

				return
			}

			next.ServeHTTP(w, r)
		},
	)
}

func AuthMiddleware(
	authService *service.AuthService,
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(
				model.SessionCookieName,
			)

			if err != nil {
				writeJSON(
					w,
					http.StatusUnauthorized,
					map[string]any{
						"error": "unauthorized",
					},
				)

				return
			}

			user, err := authService.AuthenticateSession(
				r.Context(),
				cookie.Value,
			)

			if err != nil {
				writeJSON(
					w,
					http.StatusUnauthorized,
					map[string]any{
						"error": "unauthorized",
					},
				)

				return
			}

			ctx := auth.WithAuthenticatedUser(
				r.Context(),
				user,
			)

			next.ServeHTTP(
				w,
				r.WithContext(ctx),
			)
		},
	)
}

func writeJSON(
	w http.ResponseWriter,
	status int,
	data any,
) {
	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}
