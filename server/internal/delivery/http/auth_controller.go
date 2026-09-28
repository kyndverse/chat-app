package http

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/kyndverse/chat-api/internal/auth"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/usecase"
)

type AuthController struct {
	authUsecase *usecase.AuthUsecase
}

func NewAuthController(authUsecase *usecase.AuthUsecase) *AuthController {
	return &AuthController{authUsecase: authUsecase}
}

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var request model.RegisterRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
		return
	}

	user, err := c.authUsecase.Register(r.Context(), request)
	if err != nil {
		switch {
		case errors.Is(err, usecase.ErrInvalidUsername):
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "username must be 3-32 characters and contain only lowercase letters, numbers, or underscores",
			})
		case errors.Is(err, usecase.ErrInvalidPassword):
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "password must be between 8 and 72 characters",
			})
		case errors.Is(err, usecase.ErrUsernameTaken):
			writeJSON(w, http.StatusConflict, map[string]any{"error": "username already taken"})
		default:
			log.Println("register error:", err)
			writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal server error"})
		}
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"data": user})
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var request model.LoginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid request body"})
		return
	}

	result, err := c.authUsecase.Login(r.Context(), request)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidCredentials) {
			writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "invalid username or password"})
			return
		}
		log.Println("login error:", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "internal server error"})
		return
	}

	setSessionCookie(
		w,
		result.SessionToken,
		result.ExpiresAt,
	)

	writeJSON(w, http.StatusOK, map[string]any{"data": result.User})
}

func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := auth.GetAuthenticatedUser(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": user})
}

func (c *AuthController) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(
		model.SessionCookieName,
	)
	/*
		Jika cookie sudah tidak ada,
		logout tetap dianggap sukses.
	*/
	if err == nil {
		if err := c.authUsecase.Logout(
			r.Context(),
			cookie.Value,
		); err != nil {
			log.Println(
				"logout error:",
				err,
			)

			writeJSON(
				w,
				http.StatusInternalServerError,
				map[string]any{
					"error": "failed to logout",
				},
			)

			return
		}
	}

	clearSessionCookie(w)

	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"message": "logged out successfully",
		},
	)
}
