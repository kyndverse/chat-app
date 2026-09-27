package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kyndverse/chat-api/internal/model"
)

var (
	ErrUsernameTaken = errors.New("username already taken")
	ErrUserNotFound  = errors.New("user not found")
)

type UserRepository struct {
	db *pgxpool.Pool
}

func NewUserRepository(db *pgxpool.Pool) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (r *UserRepository) Create(
	ctx context.Context,
	username string,
	passwordHash string,
) (*model.User, error) {
	const query = `
		INSERT INTO users (
			username,
			password_hash
		)
		VALUES ($1, $2)
		ON CONFLICT (username) DO NOTHING
		RETURNING
			id,
			username,
			password_hash,
			created_at
	`

	user := &model.User{}

	err := r.db.QueryRow(
		ctx,
		query,
		username,
		passwordHash,
	).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUsernameTaken
	}

	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (r *UserRepository) FindByUsername(
	ctx context.Context,
	username string,
) (*model.User, error) {
	const query = `
		SELECT
			id,
			username,
			password_hash,
			created_at
		FROM users
		WHERE username = $1
	`

	user := &model.User{}

	err := r.db.QueryRow(
		ctx,
		query,
		username,
	).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.CreatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"find user by username: %w",
			err,
		)
	}

	return user, nil
}