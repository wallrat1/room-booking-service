package service

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"room-booking-service/internal/entity"
)

const slotDuration = 30 * time.Minute

func buildSlotsForRange(roomID string, schedule entity.Schedule, fromDate time.Time, toDate time.Time) ([]entity.Slot, error) {
	startTOD, err := parseHHMM(schedule.StartTime)
	if err != nil {
		return nil, err
	}

	endTOD, err := parseHHMM(schedule.EndTime)
	if err != nil {
		return nil, err
	}

	if endTOD <= startTOD {
		return nil, ErrInvalidRequest
	}

	if endTOD-startTOD < slotDuration {
		return nil, ErrInvalidRequest
	}

	allowedDays := make(map[int]struct{}, len(schedule.DaysOfWeek))
	for _, day := range schedule.DaysOfWeek {
		allowedDays[day] = struct{}{}
	}

	from := time.Date(fromDate.UTC().Year(), fromDate.UTC().Month(), fromDate.UTC().Day(), 0, 0, 0, 0, time.UTC)
	to := time.Date(toDate.UTC().Year(), toDate.UTC().Month(), toDate.UTC().Day(), 0, 0, 0, 0, time.UTC)

	slots := make([]entity.Slot, 0)

	for day := from; !day.After(to); day = day.AddDate(0, 0, 1) {
		if _, ok := allowedDays[weekdayISO(day)]; !ok {
			continue
		}

		dayStart := day.Add(startTOD)
		dayEnd := day.Add(endTOD)

		for current := dayStart; !current.Add(slotDuration).After(dayEnd); current = current.Add(slotDuration) {
			slots = append(slots, entity.Slot{
				ID:      uuid.NewString(),
				RoomID:  roomID,
				StartAt: current,
				EndAt:   current.Add(slotDuration),
			})
		}
	}

	return slots, nil
}

func parseHHMM(value string) (time.Duration, error) {
	t, err := time.Parse("15:04", value)
	if err != nil {
		return 0, fmt.Errorf("parse hh:mm: %w", err)
	}

	hour, min, _ := t.Clock()
	return time.Duration(hour)*time.Hour + time.Duration(min)*time.Minute, nil
}

func weekdayISO(t time.Time) int {
	switch t.Weekday() {
	case time.Monday:
		return 1
	case time.Tuesday:
		return 2
	case time.Wednesday:
		return 3
	case time.Thursday:
		return 4
	case time.Friday:
		return 5
	case time.Saturday:
		return 6
	default:
		return 7
	}
}
