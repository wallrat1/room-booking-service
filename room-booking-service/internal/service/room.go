package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"
)

type roomService struct {
	roomRepo repo.RoomRepo
}

func NewRoomService(roomRepo repo.RoomRepo) RoomService {
	return &roomService{
		roomRepo: roomRepo,
	}
}

func (s *roomService) CreateRoom(ctx context.Context, input CreateRoomInput) (entity.Room, error) {
	if input.ActorRole != entity.UserRoleAdmin {
		return entity.Room{}, ErrForbidden
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return entity.Room{}, ErrInvalidRequest
	}

	room := entity.Room{
		ID:                uuid.NewString(),
		Name:              name,
		Description:       input.Description,
		Capacity:          input.Capacity,
		LastDateGenerated: time.Now().UTC(),
	}

	return s.roomRepo.Create(ctx, room)
}

func (s *roomService) ListRooms(ctx context.Context) ([]entity.Room, error) {
	return s.roomRepo.List(ctx)
}
