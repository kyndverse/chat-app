package repository

import (
	"context"
	"time"

	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type SessionRepository struct {
	DB  *gorm.DB // Bisa ganti redis nanti
	Log *logrus.Logger
}

func NewSessionRepository(logger *logrus.Logger, db *gorm.DB) *SessionRepository {
	return &SessionRepository{
		Log: logger,
		DB:  db,
	}
}

func (r *SessionRepository) FindUserByTokenHash(ctx context.Context, tokenHash []byte) (*entity.User, error) {
	user := new(entity.User)
	err := r.DB.WithContext(ctx).
		Model(&entity.User{}).
		Joins("JOIN sessions s ON s.user_id = users.id").
		Where("s.token_hash = ? AND s.expires_at > NOW()", tokenHash).
		Take(user).Error

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *SessionRepository) FindByTokenHash(ctx context.Context, tokenHash []byte) (*entity.Session, error) {
	session := new(entity.Session)
	if err := r.DB.WithContext(ctx).Where("token_hash = ?", tokenHash).Take(session).Error; err != nil {
		return nil, err
	}

	return session, nil
}

func (s *SessionRepository) Create(ctx context.Context, session *entity.Session, sessionDuration time.Duration) error {
	return s.DB.WithContext(ctx).Create(session).Error
}

func (s *SessionRepository) DeleteByTokenHash(ctx context.Context, tokenHash []byte) error {
	return s.DB.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&entity.Session{}).Error
}
