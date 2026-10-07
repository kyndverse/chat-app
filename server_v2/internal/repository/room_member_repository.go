package repository

import (
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/kyndverse/chat-api/internal/model"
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

func (r *RoomMemberRepository) FindByRoomAndUser(
	db *gorm.DB,
	roomMember *entity.RoomMember,
	roomID int64,
	userID int64,
) error {
	return db.
		Where("room_id = ? AND user_id = ?", roomID, userID).
		First(roomMember).
		Error
}

func (r *RoomMemberRepository) FindMembers(db *gorm.DB, roomID int64, members *[]model.RoomMemberResponse) error {
	err := db.
		Table("room_members AS rm").
		Select(`
			rm.room_id,
			rm.user_id,
			u.username,
			rm.role,
			rm.joined_at
		`).
		Joins(`
			JOIN users u
				ON u.id = rm.user_id
		`).
		Where("rm.room_id = ?", roomID).
		Order(`
			CASE rm.role
				WHEN 'owner' THEN 0
				WHEN 'admin' THEN 1
				ELSE 2
			END
		`).
		Order("u.username ASC").
		Scan(members).
		Error
	if err != nil {
		r.Log.WithError(err).Error("error finding members")
	}

	return nil
}

func (r *RoomMemberRepository) RemoveMember(db *gorm.DB, roomID int64, userID int64) error {
	return db.Where("user_id = ? AND room_id = ?", userID, roomID).Delete(&entity.RoomMember{}).Error
}
