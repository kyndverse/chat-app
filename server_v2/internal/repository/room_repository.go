package repository

import (
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type RoomRepository struct {
	Repository[entity.Room]
	Log *logrus.Logger
}

func NewRoomRepository(logger *logrus.Logger) *RoomRepository {
	return &RoomRepository{
		Log: logger,
	}
}

func (r *RoomRepository) ListForUser(db *gorm.DB, userID int64, rooms *[]model.RoomListItem) error {
	return db.
		Table("rooms AS r").
		Select(`
			r.id,
			r.name,
			r.slug,
			r.type,
			r.created_by,
			r.created_at,
			rm.role AS member_role
		`).
		Joins(`
			LEFT JOIN room_members rm
				ON rm.room_id = r.id
				AND rm.user_id = ?
		`, userID).
		Where(
			"r.type = ? OR rm.user_id IS NOT NULL",
			"default",
		).
		Order(`
			CASE
				WHEN r.type = 'default' THEN 0
				ELSE 1
			END,
			r.name ASC
		`).
		Scan(rooms).
		Error
}
