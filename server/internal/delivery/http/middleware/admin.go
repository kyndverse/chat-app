package middleware

import (
	"net/http"

	"github.com/kyndverse/chat-api/internal/auth"
)

func AdminMiddleware(
	next http.Handler,
) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			user, ok := auth.GetAuthenticatedUser(
				r.Context(),
			)

			if !ok {
				writeJSON(
					w,
					http.StatusUnauthorized,
					map[string]any{
						"error": "unauthorized",
					},
				)

				return
			}

			if user.Role != "admin" {
				writeJSON(
					w,
					http.StatusForbidden,
					map[string]any{
						"error": "admin access required",
					},
				)

				return
			}

			next.ServeHTTP(w, r)
		},
	)
}
