package usecase

import (
	"context"
	"encoding/json"
	"log"

	"github.com/kyndverse/chat-api/internal/model"
	"github.com/kyndverse/chat-api/internal/repository"
)

type MessageUsecase struct {
	roomRepo    *repository.RoomRepository
	messageRepo *repository.MessageRepository
	broadcast   func(roomName string, payload []byte)
}

func NewMessageUsecase(
	roomRepo *repository.RoomRepository,
	messageRepo *repository.MessageRepository,
	broadcast func(roomName string, payload []byte),
) *MessageUsecase {
	return &MessageUsecase{
		roomRepo:    roomRepo,
		messageRepo: messageRepo,
		broadcast:   broadcast,
	}
}

func (u *MessageUsecase) EnsureRoom(ctx context.Context, roomName string) (int64, error) {
	return u.roomRepo.EnsureRoom(ctx, roomName)
}

func (u *MessageUsecase) CreateMessage(roomName string, roomID int64, username string, content string) {
	storedMsg, err := u.messageRepo.CreateMessage(context.Background(), roomID, username, content)
	if err != nil {
		log.Println("failed to save message:", err)
		return
	}

	message := model.OutgoingMessage{
		Type:      "message",
		ID:        storedMsg.ID,
		Username:  storedMsg.SenderUsername,
		Content:   storedMsg.Content,
		CreatedAt: storedMsg.CreatedAt,
	}

	payload, err := json.Marshal(message)
	if err != nil {
		log.Println("failed to marshal message:", err)
		return
	}

	u.broadcast(roomName, payload)
}

func (u *MessageUsecase) TypingStart(roomName string, username string) {
	message := model.OutgoingMessage{
		Type:     "typing_start",
		Username: username,
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return
	}

	u.broadcast(roomName, payload)
}

func (u *MessageUsecase) TypingStop(roomName string, username string) {
	message := model.OutgoingMessage{
		Type:     "typing_stop",
		Username: username,
	}

	payload, err := json.Marshal(message)
	if err != nil {
		return
	}

	u.broadcast(roomName, payload)
}

func (u *MessageUsecase) ListMessages(ctx context.Context, roomName string, limit int) ([]model.StoredMessage, error) {
	entities, err := u.messageRepo.ListMessages(ctx, roomName, limit)
	if err != nil {
		return nil, err
	}

	messages := make([]model.StoredMessage, len(entities))
	for i, e := range entities {
		messages[i] = model.StoredMessage{
			ID:             e.ID,
			SenderUsername: e.SenderUsername,
			Content:        e.Content,
			CreatedAt:      e.CreatedAt,
		}
	}
	return messages, nil
}
