package repository

import (
	"github.com/kyndverse/chat-api/internal/domain/entity"
	"github.com/sirupsen/logrus"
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
