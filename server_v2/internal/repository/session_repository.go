package repository

import (
	"context"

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

func (s *SessionRepository) FindBySessionID(ctx context.Context, sessionID string) (*entity.Session, error) {
	var session entity.Session

	if err := s.DB.Where("token_hash = ?", sessionID).First(&session).Error; err != nil {
		return nil, err
	}

	return &session, nil
}
