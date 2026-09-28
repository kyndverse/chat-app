package http

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/kyndverse/chat-api/internal/model"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		return
	}
}

func setSessionCookie(
	w http.ResponseWriter,
	token string,
	expiresAt time.Time,
) {
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     model.SessionCookieName,
			Value:    token,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
			Expires:  expiresAt,
			MaxAge: int(
				time.Until(expiresAt).Seconds(),
			),
		},
	)
}

func clearSessionCookie(
	w http.ResponseWriter,
) {
	http.SetCookie(
		w,
		&http.Cookie{
			Name:     model.SessionCookieName,
			Value:    "",
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,

			MaxAge: -1,

			Expires: time.Unix(
				1,
				0,
			),
		},
	)
}