package service

import (
	"context"
	"time"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"
)

type slotService struct {
	roomRepo     repo.RoomRepo
	scheduleRepo repo.ScheduleRepo
	slotRepo     repo.SlotRepo
}

func NewSlotService(
	roomRepo repo.RoomRepo,
	scheduleRepo repo.ScheduleRepo,
	slotRepo repo.SlotRepo,
) SlotService {
	return &slotService{
		roomRepo:     roomRepo,
		scheduleRepo: scheduleRepo,
		slotRepo:     slotRepo,
	}
}

func (s *slotService) ListAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]entity.Slot, error) {
	roomExists, err := s.roomRepo.ExistsByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if !roomExists {
		return nil, ErrRoomNotFound
	}

	schedule, err := s.scheduleRepo.GetByRoomID(ctx, roomID)
	if err != nil {
		if isRepoNotFound(err) {
			return []entity.Slot{}, nil
		}
		return nil, err
	}
	room, err := s.roomRepo.GetByID(ctx, roomID)
	if err != nil {
		return nil, err
	}
	if date.After(room.LastDateGenerated) {
		date := date.AddDate(0, 0, 13)
		start := room.LastDateGenerated.AddDate(0, 0, 1)
		slots, err := buildSlotsForRange(roomID, schedule, start, date)
		if err != nil {
			return nil, err
		}

		if err := s.slotRepo.BulkCreate(ctx, slots); err != nil {
			return nil, err
		}
		if err := s.roomRepo.UpdateLastDate(ctx, roomID, date); err != nil {
			return nil, err
		}
	}

	return s.slotRepo.ListAvailableByRoomAndDate(ctx, roomID, date)
}
