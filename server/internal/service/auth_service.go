package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidUsername = errors.New("invalid username")
	ErrInvalidPassword = errors.New("invalid password")
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]+$`)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(
	userRepo *repository.UserRepository,
) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	request model.RegisterRequest,
) (*model.UserResponse, error) {
	username := strings.ToLower(
		strings.TrimSpace(request.Username),
	)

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

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"hash password: %w",
			err,
		)
	}

	user, err := s.userRepo.Create(
		ctx,
		username,
		string(passwordHash),
	)

	if err != nil {
		return nil, err
	}

	return &model.UserResponse{
		ID:        user.ID,
		Username:  user.Username,
		CreatedAt: user.CreatedAt,
	}, nil
}