package http

import (
	"net/http"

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
