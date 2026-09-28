package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidUsername    = errors.New("invalid username")
	ErrInvalidPassword    = errors.New("invalid password")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUsernameTaken      = repository.ErrUsernameTaken
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]+$`)

type AuthUsecase struct {
	userRepo    *repository.UserRepository
	sessionRepo *repository.SessionRepository
}

func NewAuthUsecase(userRepo *repository.UserRepository, sessionRepo *repository.SessionRepository) *AuthUsecase {
	return &AuthUsecase{userRepo: userRepo, sessionRepo: sessionRepo}
}

func (u *AuthUsecase) Register(ctx context.Context, request model.RegisterRequest) (*model.UserResponse, error) {
	username := strings.ToLower(strings.TrimSpace(request.Username))
	password := request.Password

	if len(username) < 3 || len(username) > 32 {
		return nil, ErrInvalidUsername
	}
	if !usernamePattern.MatchString(username) {
		return nil, ErrInvalidUsername
	}
	if len(password) < 8 || len(password) > 72 {
		return nil, ErrInvalidPassword
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := u.userRepo.Create(ctx, username, string(passwordHash))
	if err != nil {
		return nil, err
	}

	return &model.UserResponse{ID: user.ID, Username: user.Username, CreatedAt: user.CreatedAt}, nil
}

func (u *AuthUsecase) Login(ctx context.Context, request model.LoginRequest) (*model.LoginResult, error) {
	username := strings.ToLower(strings.TrimSpace(request.Username))

	user, err := u.userRepo.FindByUsername(ctx, username)
	if errors.Is(err, repository.ErrUserNotFound) {
		return nil, ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(request.Password))
	if err != nil {
		return nil, ErrInvalidCredentials
	}

	token, tokenHash, err := generateSessionToken()
	if err != nil {
		return nil, err
	}

	expiresAt := time.Now().Add(model.SessionDuration)
	_, err = u.sessionRepo.Create(ctx, user.ID, tokenHash, expiresAt)
	if err != nil {
		return nil, err
	}

	return &model.LoginResult{
		User:         model.UserResponse{ID: user.ID, Username: user.Username, CreatedAt: user.CreatedAt},
		SessionToken: token,
		ExpiresAt:    expiresAt,
	}, nil
}

func (u *AuthUsecase) AuthenticateSession(ctx context.Context, token string) (*model.UserResponse, error) {
	if token == "" {
		return nil, repository.ErrInvalidSession
	}
	hash := sha256.Sum256([]byte(token))
	user, err := u.sessionRepo.FindUserByTokenHash(ctx, hash[:])
	if err != nil {
		return nil, err
	}

	user2, err := u.userRepo.FindByUsername(ctx, user.Username)
	if err != nil {
		return nil, err
	}

	return &model.UserResponse{ID: user.ID, Username: user.Username, Role: user2.Role, CreatedAt: user.CreatedAt}, nil
}

func (u *AuthUsecase) Logout(ctx context.Context, token string) error {
	if token == "" {
		return nil
	}

	hash := sha256.Sum256(
		[]byte(token),
	)

	if err := u.sessionRepo.DeleteByTokenHash(
		ctx,
		hash[:],
	); err != nil {
		return err
	}

	return nil
}

func generateSessionToken() (string, []byte, error) {
	randomBytes := make([]byte, 32)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", nil, fmt.Errorf("generate random token: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(randomBytes)
	hash := sha256.Sum256([]byte(token))
	return token, hash[:], nil
}
