package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/mocks"
	"room-booking-service/internal/repo"

	"go.uber.org/mock/gomock"
)

func TestSlotService_ListAvailableSlots(t *testing.T) {
	t.Parallel()

	requestedDate := time.Date(2026, 4, 25, 0, 0, 0, 0, time.UTC)
	lastGenerated := time.Date(2026, 4, 20, 0, 0, 0, 0, time.UTC)
	extendedUntil := requestedDate.AddDate(0, 0, 13)
	generatedFrom := lastGenerated.AddDate(0, 0, 1)

	room := entity.Room{
		ID:                "room1",
		LastDateGenerated: lastGenerated,
	}

	schedule := entity.Schedule{
		ID:         "sch1",
		RoomID:     "room1",
		DaysOfWeek: []int{1, 2, 3, 4, 5},
		StartTime:  "09:00",
		EndTime:    "10:00",
	}

	expectedSlots := []entity.Slot{
		{
			ID:      "slot1",
			RoomID:  "room1",
			StartAt: requestedDate,
			EndAt:   requestedDate.Add(30 * time.Minute),
		},
	}

	tests := []struct {
		name    string
		setup   func(*mocks.MockRoomRepo, *mocks.MockScheduleRepo, *mocks.MockSlotRepo)
		want    []entity.Slot
		wantErr error
	}{
		{
			name: "room not found",
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(false, nil)
			},
			wantErr: ErrRoomNotFound,
		},
		{
			name: "exists error",
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(false, errors.New("db down"))
			},
			wantErr: errors.New("db down"),
		},
		{
			name: "no schedule returns empty",
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), "room1").Return(entity.Schedule{}, repo.ErrNotFound)
			},
			want: []entity.Slot{},
		},
		{
			name: "within generated window reads only",
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), "room1").Return(schedule, nil)
				roomRepo.EXPECT().GetByID(gomock.Any(), "room1").Return(entity.Room{
					ID:                "room1",
					LastDateGenerated: extendedUntil,
				}, nil)
				slotRepo.EXPECT().ListAvailableByRoomAndDate(gomock.Any(), "room1", requestedDate).Return(expectedSlots, nil)
			},
			want: expectedSlots,
		},
		{
			name: "outside generated window extends and reads",
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), "room1").Return(schedule, nil)
				roomRepo.EXPECT().GetByID(gomock.Any(), "room1").Return(room, nil)

				slotRepo.EXPECT().
					BulkCreate(gomock.Any(), gomock.AssignableToTypeOf([]entity.Slot{})).
					DoAndReturn(func(_ context.Context, slots []entity.Slot) error {
						if len(slots) == 0 {
							t.Fatal("expected generated slots")
						}
						if slots[0].StartAt.Before(generatedFrom) {
							t.Fatalf("unexpected generation start: %v", slots[0].StartAt)
						}
						return nil
					})

				roomRepo.EXPECT().UpdateLastDate(gomock.Any(), "room1", extendedUntil).Return(nil)

				// ВАЖНО: читаем все равно на исходную requestedDate, а не на extendedUntil.
				slotRepo.EXPECT().ListAvailableByRoomAndDate(gomock.Any(), "room1", requestedDate).Return(expectedSlots, nil)
			},
			want: expectedSlots,
		},
		{
			name: "bulk create error",
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), "room1").Return(schedule, nil)
				roomRepo.EXPECT().GetByID(gomock.Any(), "room1").Return(room, nil)
				slotRepo.EXPECT().BulkCreate(gomock.Any(), gomock.AssignableToTypeOf([]entity.Slot{})).Return(errors.New("insert failed"))
			},
			wantErr: errors.New("insert failed"),
		},
		{
			name: "update last date error",
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), "room1").Return(schedule, nil)
				roomRepo.EXPECT().GetByID(gomock.Any(), "room1").Return(room, nil)
				slotRepo.EXPECT().BulkCreate(gomock.Any(), gomock.AssignableToTypeOf([]entity.Slot{})).Return(nil)
				roomRepo.EXPECT().UpdateLastDate(gomock.Any(), "room1", extendedUntil).Return(errors.New("update failed"))
			},
			wantErr: errors.New("update failed"),
		},
		{
			name: "list error",
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().GetByRoomID(gomock.Any(), "room1").Return(schedule, nil)
				roomRepo.EXPECT().GetByID(gomock.Any(), "room1").Return(entity.Room{
					ID:                "room1",
					LastDateGenerated: extendedUntil,
				}, nil)
				slotRepo.EXPECT().ListAvailableByRoomAndDate(gomock.Any(), "room1", requestedDate).Return(nil, errors.New("select failed"))
			},
			wantErr: errors.New("select failed"),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			roomRepo := mocks.NewMockRoomRepo(ctrl)
			scheduleRepo := mocks.NewMockScheduleRepo(ctrl)
			slotRepo := mocks.NewMockSlotRepo(ctrl)

			if tt.setup != nil {
				tt.setup(roomRepo, scheduleRepo, slotRepo)
			}

			svc := NewSlotService(roomRepo, scheduleRepo, slotRepo)
			got, err := svc.ListAvailableSlots(context.Background(), "room1", requestedDate)

			if tt.wantErr != nil {
				if err == nil || err.Error() != tt.wantErr.Error() {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if len(got) != len(tt.want) {
				t.Fatalf("unexpected slots len: got %d want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i].ID != tt.want[i].ID {
					t.Fatalf("unexpected slot at %d: got %+v want %+v", i, got[i], tt.want[i])
				}
			}
		})
	}
}
