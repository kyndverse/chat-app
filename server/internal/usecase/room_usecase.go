package usecase

import (
	"github.com/kyndverse/chat-api/internal/repository"
)

type RoomUsecase struct {
	roomRepo *repository.RoomRepository
}

func NewRoomUsecase(roomRepository *repository.RoomRepository) *RoomUsecase {
	return &RoomUsecase{
		roomRepo: roomRepository,
	}
}
