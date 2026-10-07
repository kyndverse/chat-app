package usecase

import (
	"context"
	"errors"

	"github.com/kyndverse/chat-api/internal/domain"
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type WebSocketUseCase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	RoomRepo       *repository.RoomRepository
	RoomMemberRepo *repository.RoomMemberRepository
	UserRepo       *repository.UserRepository
}

func NewWebSocketUseCase(
	db *gorm.DB,
	logger *logrus.Logger,
	roomRepository *repository.RoomRepository,
	roomMemberRepository *repository.RoomMemberRepository,
	userRepository *repository.UserRepository,
) *WebSocketUseCase {
	return &WebSocketUseCase{
		DB:             db,
		Log:            logger,
		RoomRepo:       roomRepository,
		RoomMemberRepo: roomMemberRepository,
		UserRepo:       userRepository,
	}
}

func (u *WebSocketUseCase) Authorize(
	ctx context.Context,
	userID int64,
	roomID int64,
) (*model.WebSocketAccess, error) {
	tx := u.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	room := new(entity.Room)

	if err := u.RoomRepo.FindById(tx, room, roomID); err != nil {
		u.Log.WithError(err).Warn("websocket room not found")

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.NewError(
				domain.ErrorNotFound,
				"room not found",
			)
		}

		return nil, err
	}

	if room.Type != entity.RoomTypeDefault {
		member := new(entity.RoomMember)

		if err := u.RoomMemberRepo.FindByRoomAndUser(tx, member, roomID, userID); err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, domain.NewError(
					domain.ErrorForbidden,
					"you do not have access to this room",
				)
			}

			u.Log.WithError(err).Error("error checking room membership")
			return nil, err
		}
	}

	user := new(entity.User)

	if err := u.UserRepo.FindById(tx, user, userID); err != nil {
		u.Log.WithError(err).Error("error finding websocket user")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		u.Log.WithError(err).Error("error authorizing websocket")
		return nil, err
	}

	return &model.WebSocketAccess{
		UserID:   user.ID,
		Username: user.Username,
		RoomID:   room.ID,
		RoomName: room.Name,
	}, nil
}
