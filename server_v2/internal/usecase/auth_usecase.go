package usecase

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/kyndverse/chat-api/internal/domain"
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthUseCase struct {
	DB          *gorm.DB
	Log         *logrus.Logger
	UserRepo    *repository.UserRepository
	sessionRepo *repository.SessionRepository
	Validate    *validator.Validate
}

func NewAuthUseCase(db *gorm.DB, logger *logrus.Logger, userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository, validate *validator.Validate) *AuthUseCase {
	return &AuthUseCase{
		DB:          db,
		Log:         logger,
		UserRepo:    userRepo,
		sessionRepo: sessionRepo,
		Validate:    validate,
	}
}

func (a *AuthUseCase) Register(ctx context.Context, request *model.RegisterUserRequest) (*model.UserResponse, error) {
	tx := a.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := a.Validate.Struct(request); err != nil {
		a.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	var user entity.User
	err := a.UserRepo.FindByUsername(tx, &user, request.Username)

	if err == nil {
		a.Log.Warn("user with this username already exists")
		return nil, domain.NewError(domain.ErrorConflict, "username already used")
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		a.Log.WithError(err).Error("error finding user by username")
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		a.Log.WithError(err).Error("error hashing password")
		return nil, err
	}

	user.Username = request.Username
	user.PasswordHash = string(hashedPassword)
	user.Role = "user"

	if err := a.UserRepo.Create(tx, &user); err != nil {
		a.Log.WithError(err).Error("error creating user")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		a.Log.WithError(err).Error("error creating user")
		return nil, err
	}

	return &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		CreatedAt: user.CreatedAt,
	}, nil
}
