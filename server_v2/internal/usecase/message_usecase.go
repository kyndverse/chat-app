package usecase

import (
	"context"
	"encoding/json"

	"github.com/go-playground/validator/v10"
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type Broadcast func(roomID int64, payload []byte)

type MessageUseCase struct {
	DB          *gorm.DB
	Log         *logrus.Logger
	MessageRepo *repository.MessageRepository
	UserRepo    *repository.UserRepository
	Validate    *validator.Validate
	Broadcast   Broadcast
}

func NewMessageUseCase(db *gorm.DB, Log *logrus.Logger, messageRepository *repository.MessageRepository, userRepository *repository.UserRepository, validate *validator.Validate, broadcast Broadcast) *MessageUseCase {
	return &MessageUseCase{
		DB:          db,
		Log:         Log,
		MessageRepo: messageRepository,
		UserRepo:    userRepository,
		Validate:    validate,
		Broadcast:   broadcast,
	}
}

func (m *MessageUseCase) CreateMessage(ctx context.Context, request *model.CreateMessageRequest) (*model.StoredMessage, error) {
	tx := m.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := m.Validate.Struct(request); err != nil {
		m.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	message := &entity.Message{
		SenderUserID: request.UserID,
		RoomID:       request.RoomID,
		Content:      request.Content,
	}

	if err := m.MessageRepo.Create(tx, message); err != nil {
		m.Log.WithError(err).Error("error creating message")
		return nil, err
	}

	user := new(entity.User)
	if err := m.UserRepo.FindById(tx, user, request.UserID); err != nil {
		m.Log.WithError(err).Error("error finding user by id")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		m.Log.WithError(err).Error("error creating message")
		return nil, err
	}

	response := &model.StoredMessage{
		ID:             message.ID,
		RoomID:         message.RoomID,
		SenderUserID:   message.SenderUserID,
		Content:        message.Content,
		SenderUsername: user.Username,
		CreatedAt:      message.CreatedAt,
	}

	outgoing := &model.OutgoingMessage{
		Type:      "message",
		ID:        response.ID,
		Username:  response.SenderUsername,
		Content:   response.Content,
		CreatedAt: response.CreatedAt,
	}

	payload, err := json.Marshal(outgoing)
	if err != nil {
		m.Log.WithError(err).Error("error marshaling websocket message")

		return nil, err
	}

	m.Broadcast(response.RoomID, payload)

	return response, nil
}

func (m *MessageUseCase) Search(ctx context.Context, request *model.SearchMessageRequest) ([]model.StoredMessage, error) {
	tx := m.DB.WithContext(ctx).Begin()
	defer tx.Rollback()

	if err := m.Validate.Struct(request); err != nil {
		m.Log.WithError(err).Warn("error validating request body")
		return nil, err
	}

	messages, err := m.MessageRepo.Search(tx, request)
	if err != nil {
		m.Log.WithError(err).Error("error searching message")
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		m.Log.WithError(err).Error("error searching message")
		return nil, err
	}
	return messages, nil
}

func (m *MessageUseCase) TypingStart(roomID int64, username string) {
	message := model.OutgoingMessage{
		Type:     "typing_start",
		Username: username,
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return
	}

	m.Broadcast(roomID, payload)
}

func (m *MessageUseCase) TypingStop(roomID int64, username string) {
	message := model.OutgoingMessage{
		Type:     "typing_stop",
		Username: username,
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return
	}

	m.Broadcast(roomID, payload)
}
