package usecase

import (
	"context"
	"crypto/sha256"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/kyndverse/chat-api/internal/auth"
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

	user := &entity.User{
		Username: request.Username,
	}
	err := a.UserRepo.FindByUsername(tx, user)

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

	if err := a.UserRepo.Create(tx, user); err != nil {
		a.Log.WithError(err).Error("error creating user")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		a.Log.WithError(err).Error("error creating user")
		return nil, err
	}

	return &model.UserResponse{
		ID:       user.ID,
		Username: user.Username,
	}, nil
}

func (a *AuthUseCase) Login(ctx context.Context, request *model.LoginRequest) (*model.UserResponse, string, error) {
	tx := a.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := a.Validate.Struct(request); err != nil {
		a.Log.WithError(err).Warn("error validating request body")
		return nil, "", err
	}

	user := &entity.User{
		Username: request.Username,
	}
	if err := a.UserRepo.FindByUsername(tx, user); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			a.Log.WithError(err).Warn("username not found")
			return nil, "", domain.NewError(domain.ErrorUnauthorized, "username or password wrong")
		}
		a.Log.WithError(err).Error("error finding user by username")
		return nil, "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password)); err != nil {
		a.Log.WithError(err).Error("error comparing password")
		return nil, "", domain.NewError(domain.ErrInvalidCredential, "username or password wrong")
	}

	token, tokenHash, err := auth.GenerateSessionToken()
	if err != nil {
		a.Log.WithError(err).Error("error generate token")
		return nil, "", err
	}

	const sessionDuration = 24 * time.Hour
	now := time.Now()

	session := &entity.Session{
		UserID:    user.ID,
		TokenHash: tokenHash,
		CreatedAt: now,
		ExpiresAt: now.Add(sessionDuration),
	}

	if err := a.sessionRepo.Create(ctx, session, sessionDuration); err != nil {
		a.Log.WithError(err).Error("error creating session")
		return nil, "", err
	}

	response := &model.UserResponse{
		ID:       user.ID,
		Username: user.Username,
	}

	return response, token, nil
}

func (a *AuthUseCase) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	hash := sha256.Sum256([]byte(token))

	if err := a.sessionRepo.DeleteByTokenHash(ctx, hash[:]); err != nil {
		a.Log.WithError(err).Error("error delete session")
		return err
	}

	return nil
}

func (a *AuthUseCase) AuthenticateSession(ctx context.Context, token string) (*model.UserResponse, error) {
	if token == "" {
		return nil, nil
	}

	hash := sha256.Sum256([]byte(token))
	user, err := a.sessionRepo.FindUserByTokenHash(ctx, hash[:])
	if err != nil {
		a.Log.WithError(err).Error("error find user by token hash")
		return nil, err
	}

	response := &model.UserResponse{
		ID:       user.ID,
		Username: user.Username,
		Role:     string(user.Role),
	}

	return response, nil
}
