package usecase

import (
	"context"
	"errors"

	"github.com/go-playground/validator/v10"
	"github.com/kyndverse/chat-api/internal/domain"
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/kyndverse/chat-api/internal/gateway/websocket"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type RoomMemberUseCase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	RoomRepo       *repository.RoomRepository
	RoomMemberRepo *repository.RoomMemberRepository
	UserRepo       *repository.UserRepository
	Validate       *validator.Validate
	Hub            *websocket.Hub
}

func NewRoomMemberUseCase(db *gorm.DB, logger *logrus.Logger, roomRepository *repository.RoomRepository, roomMemberRepository *repository.RoomMemberRepository, userRepository *repository.UserRepository, validate *validator.Validate, hub *websocket.Hub,
) *RoomMemberUseCase {
	return &RoomMemberUseCase{
		DB:             db,
		Log:            logger,
		RoomRepo:       roomRepository,
		RoomMemberRepo: roomMemberRepository,
		UserRepo:       userRepository,
		Validate:       validate,
		Hub:            hub,
	}
}

func (m *RoomMemberUseCase) AddMember(ctx context.Context, request *model.AddRoomMemberRequest) (*model.RoomMemberResponse, error) {
	tx := m.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := m.Validate.Struct(request); err != nil {
		m.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	if err := m.RoomRepo.FindById(tx, &entity.Room{}, request.RoomID); err != nil {
		m.Log.WithError(err).Error("error finding room")
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return nil, domain.NewError(domain.ErrorNotFound, "room not found")
		}
		return nil, err
	}

	user := &entity.User{
		Username: request.Username,
	}
	if err := m.UserRepo.FindByUsername(tx, user); err != nil {
		m.Log.WithError(err).Error("error finding user")
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return nil, domain.NewError(domain.ErrorNotFound, "user not found")
		}
		return nil, err
	}

	roomMember := &entity.RoomMember{
		UserID: user.ID,
		RoomID: request.RoomID,
		Role:   entity.RoomMemberRoleMember,
	}
	if err := m.RoomMemberRepo.Create(tx, roomMember); err != nil {
		m.Log.WithError(err).Error("error creating room member")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		m.Log.WithError(err).Error("error creating room member")
		return nil, err
	}

	response := &model.RoomMemberResponse{
		RoomID:   roomMember.RoomID,
		UserID:   roomMember.UserID,
		Role:     roomMember.Role,
		Username: request.Username,
		JoinedAt: roomMember.JoinedAt,
	}

	return response, nil
}

func (m *RoomMemberUseCase) ListMembers(ctx context.Context, roomID int64) ([]model.RoomMemberResponse, error) {
	tx := m.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	members := make([]model.RoomMemberResponse, 0)
	if err := m.RoomMemberRepo.FindMembers(tx, roomID, &members); err != nil {
		m.Log.WithError(err).Error("error finding room members")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		m.Log.WithError(err).Error("error finding room members")
		return nil, err
	}

	return members, nil
}

func (m *RoomMemberUseCase) LeaveMember(ctx context.Context, roomID int64, userID int64) error {
	tx := m.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := m.RoomRepo.FindById(tx, &entity.Room{}, roomID); err != nil {
		m.Log.WithError(err).Error("error finding room")
		if errors.Is(gorm.ErrRecordNotFound, err) {
			return domain.NewError(domain.ErrorNotFound, "room not found")
		}
	}

	if err := m.RoomMemberRepo.RemoveMember(tx, roomID, userID); err != nil {
		m.Log.WithError(err).Error("error removing member")
		return err
	}

	m.Hub.KickUser(roomID, userID)

	if err := tx.Commit().Error; err != nil {
		m.Log.WithError(err).Error("error leave room")
		return err
	}

	return nil
}
