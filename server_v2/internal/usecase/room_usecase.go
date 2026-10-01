package usecase

import (
	"context"

	"github.com/go-playground/validator/v10"
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/kyndverse/chat-api/internal/utils"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type RoomUseCase struct {
	DB             *gorm.DB
	Log            *logrus.Logger
	RoomRepo       *repository.RoomRepository
	RoomMemberRepo *repository.RoomMemberRepository
	Validate       *validator.Validate
}

func NewRoomUseCase(db *gorm.DB, logger *logrus.Logger, roomRepository *repository.RoomRepository, roomMemberRepository *repository.RoomMemberRepository, validate *validator.Validate,
) *RoomUseCase {
	return &RoomUseCase{
		DB:             db,
		Log:            logger,
		RoomRepo:       roomRepository,
		RoomMemberRepo: roomMemberRepository,
		Validate:       validate,
	}
}

func (r *RoomUseCase) CreateGroup(ctx context.Context, request *model.CreateGroupRequest) (*model.CreateGroupResponse, error) {
	tx := r.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := r.Validate.Struct(request); err != nil {
		r.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	slug := utils.GenerateSlug(request.Name)
	r.Log.Info("slug:", slug)

	room := &entity.Room{
		CreatedBy: &request.CreatorID,
		Name:      request.Name,
		Slug:      slug,
		Type:      entity.RoomTypeGroup,
	}

	if err := r.RoomRepo.Create(tx, room); err != nil {
		r.Log.WithError(err).Error("error creating room")
		return nil, err
	}

	roomMember := &entity.RoomMember{
		UserID: request.CreatorID,
		RoomID: room.ID,
		Role:   entity.RoomMemberRoleOwner,
	}

	if err := r.RoomMemberRepo.Create(tx, roomMember); err != nil {
		r.Log.WithError(err).Error("error creating room member")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		r.Log.WithError(err).Error("error creating group")
		return nil, err
	}

	response := &model.CreateGroupResponse{
		ID:        room.ID,
		Name:      room.Name,
		Slug:      room.Slug,
		CreatedAt: room.CreatedAt,
	}

	return response, nil
}

func (r *RoomUseCase) ListForUser(ctx context.Context, UserID int64) ([]model.RoomListItem, error) {
	tx := r.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	var rooms []model.RoomListItem
	if err := r.RoomRepo.ListForUser(tx, UserID, &rooms); err != nil {
		r.Log.WithError(err).Error("error find user room")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		r.Log.WithError(err).Error("error find user room")
		return nil, err
	}

	return rooms, nil
}
