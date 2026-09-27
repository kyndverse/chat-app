package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/kyndverse/chat-api/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(
	authService *service.AuthService,
) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

func (h *AuthHandler) Register(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request model.RegisterRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid request body",
			},
		)

		return
	}

	user, err := h.authService.Register(
		r.Context(),
		request,
	)

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidUsername):
			writeJSON(
				w,
				http.StatusBadRequest,
				map[string]any{
					"error": "username must be 3-32 characters and contain only lowercase letters, numbers, or underscores",
				},
			)

		case errors.Is(err, service.ErrInvalidPassword):
			writeJSON(
				w,
				http.StatusBadRequest,
				map[string]any{
					"error": "password must be between 8 and 72 characters",
				},
			)

		case errors.Is(err, repository.ErrUsernameTaken):
			writeJSON(
				w,
				http.StatusConflict,
				map[string]any{
					"error": "username already taken",
				},
			)

		default:
			log.Println("register error:", err)

			writeJSON(
				w,
				http.StatusInternalServerError,
				map[string]any{
					"error": "internal server error",
				},
			)
		}

		return
	}

	writeJSON(
		w,
		http.StatusCreated,
		map[string]any{
			"data": user,
		},
	)
}

func (h *AuthHandler) Login(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request model.LoginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(
			w,
			http.StatusBadRequest,
			map[string]any{
				"error": "invalid request body",
			},
		)

		return
	}

	result, err := h.authService.Login(
		r.Context(),
		request,
	)

	if err != nil {
		if errors.Is(err, service.ErrInvalidCredentials) {
			writeJSON(
				w,
				http.StatusUnauthorized,
				map[string]any{
					"error": "invalid username or password",
				},
			)

			return
		}

		log.Println("login error:", err)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]any{
				"error": "internal server error",
			},
		)

		return
	}

	http.SetCookie(
		w,
		&http.Cookie{
			Name:     model.SessionCookieName,
			Value:    result.SessionToken,
			Path:     "/",
			HttpOnly: true,

			// Development localhost only.
			Secure: false,

			SameSite: http.SameSiteLaxMode,

			Expires: result.ExpiresAt,
			MaxAge: int(
				time.Until(result.ExpiresAt).Seconds(),
			),
		},
	)

	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"data": result.User,
		},
	)
}

func (h *AuthHandler) Me(
	w http.ResponseWriter,
	r *http.Request,
) {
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

	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"data": user,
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
