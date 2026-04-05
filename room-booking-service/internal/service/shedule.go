package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"
)

type scheduleService struct {
	roomRepo     repo.RoomRepo
	scheduleRepo repo.ScheduleRepo
	slotRepo     repo.SlotRepo
}

func NewScheduleService(
	roomRepo repo.RoomRepo,
	scheduleRepo repo.ScheduleRepo,
	slotRepo repo.SlotRepo,
) ScheduleService {
	return &scheduleService{
		roomRepo:     roomRepo,
		scheduleRepo: scheduleRepo,
		slotRepo:     slotRepo,
	}
}

func (s *scheduleService) CreateSchedule(ctx context.Context, input CreateScheduleInput) (entity.Schedule, error) {
	if input.ActorRole != entity.UserRoleAdmin {
		return entity.Schedule{}, ErrForbidden
	}

	if input.RoomID == "" {
		return entity.Schedule{}, ErrInvalidRequest
	}

	days, err := normalizeDays(input.DaysOfWeek)
	if err != nil {
		return entity.Schedule{}, err
	}

	if _, err := parseHHMM(input.StartTime); err != nil {
		return entity.Schedule{}, ErrInvalidRequest
	}
	if _, err := parseHHMM(input.EndTime); err != nil {
		return entity.Schedule{}, ErrInvalidRequest
	}

	roomExists, err := s.roomRepo.ExistsByID(ctx, input.RoomID)
	if err != nil {
		return entity.Schedule{}, err
	}
	if !roomExists {
		return entity.Schedule{}, ErrRoomNotFound
	}

	exists, err := s.scheduleRepo.ExistsByRoomID(ctx, input.RoomID)
	if err != nil {
		return entity.Schedule{}, err
	}
	if exists {
		return entity.Schedule{}, ErrScheduleExists
	}

	schedule := entity.Schedule{
		ID:         uuid.NewString(),
		RoomID:     input.RoomID,
		DaysOfWeek: days,
		StartTime:  input.StartTime,
		EndTime:    input.EndTime,
	}

	schedule, err = s.scheduleRepo.Create(ctx, schedule)
	if err != nil {
		return entity.Schedule{}, err
	}

	today := time.Now().UTC()
	from := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 0, 13)
	slots, err := buildSlotsForRange(input.RoomID, schedule, from, to)
	if err != nil {
		return entity.Schedule{}, err
	}

	if err := s.slotRepo.BulkCreate(ctx, slots); err != nil {
		return entity.Schedule{}, err
	}
	if err = s.roomRepo.UpdateLastDate(ctx, input.RoomID, to); err != nil {
		return entity.Schedule{}, err
	}

	return schedule, nil
}

func normalizeDays(days []int) ([]int, error) {
	if len(days) == 0 {
		return nil, ErrInvalidRequest
	}

	seen := make(map[int]struct{}, len(days))
	result := make([]int, 0, len(days))

	for _, day := range days {
		if day < 1 || day > 7 {
			return nil, ErrInvalidRequest
		}
		if _, ok := seen[day]; ok {
			continue
		}
		seen[day] = struct{}{}
		result = append(result, day)
	}

	if len(result) == 0 {
		return nil, ErrInvalidRequest
	}

	return result, nil
}

func isRepoNotFound(err error) bool {
	return errors.Is(err, repo.ErrNotFound)
}
