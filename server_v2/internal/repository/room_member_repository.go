package repository

import (
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type RoomMemberRepository struct {
	Repository[entity.RoomMember]
	Log *logrus.Logger
}

func NewRoomMemberRepository(logger *logrus.Logger) *RoomMemberRepository {
	return &RoomMemberRepository{
		Log: logger,
	}
}

func (m *RoomMemberRepository) FindMemberRole(db *gorm.DB, entity *entity.RoomMember) error {
	return db.Where("room_id = ? AND user_id = ?", entity.RoomID, entity.UserID).Take(entity).Select("Role").Error
}
