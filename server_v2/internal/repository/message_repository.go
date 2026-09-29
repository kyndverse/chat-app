package repository

import (
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type MessageRepository struct {
	Repository[entity.Message]
	Log *logrus.Logger
}

func NewMessageRepository(logger *logrus.Logger) *MessageRepository {
	return &MessageRepository{
		Log: logger,
	}
}

func (m *MessageRepository) Search(db *gorm.DB, request *model.SearchMessageRequest) ([]model.StoredMessage, error) {
	var messages []model.StoredMessage

	err := db.
		Table("messages m").
		Select(`
			m.id,
			m.room_id,
			m.sender_user_id,
			u.username AS sender_username,
			m.content,
			m.created_at
		`).
		Joins("JOIN users u ON u.id = m.sender_user_id").
		Where("m.room_id = ?", request.RoomID).
		Order("m.created_at DESC").
		Limit(request.Limit).
		Scan(&messages).Error

	if err != nil {
		return nil, err
	}

	return messages, nil
}
