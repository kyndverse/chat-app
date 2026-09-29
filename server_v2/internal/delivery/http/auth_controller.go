package http

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/usecase"
	"github.com/sirupsen/logrus"
)

type AuthController struct {
	Log         *logrus.Logger
	AuthUseCase *usecase.AuthUseCase
}

func NewAuthController(logger *logrus.Logger, authUseCase *usecase.AuthUseCase) *AuthController {
	return &AuthController{
		Log:         logger,
		AuthUseCase: authUseCase,
	}
}

func (a *AuthController) Register(c fiber.Ctx) error {
	request := new(model.RegisterUserRequest)
	if err := c.Bind().Body(request); err != nil {
		a.Log.WithError(err).Warn("error parsing request body")
		return err
	}

	user, err := a.AuthUseCase.Register(c.Context(), request)
	if err != nil {
		return err
	}

	response := model.WebResponse[*model.UserResponse]{
		Data: user,
	}

	return c.Status(http.StatusCreated).JSON(response)
}

func (a *AuthController) Login(c fiber.Ctx) error {
	request := new(model.LoginRequest)
	if err := c.Bind().Body(request); err != nil {
		a.Log.WithError(err).Warn("error parsing request body")
		return err
	}

	user, token, err := a.AuthUseCase.Login(c.Context(), request)
	if err != nil {
		return err
	}

	c.Cookie(&fiber.Cookie{
		Name:     "session_id",
		Value:    token,
		Path:     "/",
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		MaxAge:   86400,
	})

	response := model.WebResponse[*model.UserResponse]{
		Data: user,
	}

	return c.Status(http.StatusCreated).JSON(response)
}

func (a *AuthController) Logout(c fiber.Ctx) error {
	token := c.Cookies("session_id")

	if err := a.AuthUseCase.Logout(c.Context(), token); err != nil {
		return fiber.ErrUnauthorized
	}

	c.Cookie(&fiber.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		HTTPOnly: true,
		Secure:   false,
		SameSite: "Lax",
		Expires:  time.Unix(0, 0),
		MaxAge:   -1,
	})

	response := model.WebResponse[*model.UserResponse]{
		Message: "Log out successfully!",
	}

	return c.Status(http.StatusOK).JSON(response)
}

func (a *AuthController) Me(c fiber.Ctx) error {
	token := c.Cookies("session_id")

	user, err := a.AuthUseCase.AuthenticateSession(c.Context(), token)
	if err != nil {
		return fiber.ErrUnauthorized
	}

	response := model.WebResponse[*model.UserResponse]{
		Data: user,
	}

	return c.Status(http.StatusOK).JSON(response)
}
