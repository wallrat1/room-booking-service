package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/mocks"

	"go.uber.org/mock/gomock"
)

func TestScheduleService_CreateSchedule(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   CreateScheduleInput
		setup   func(*mocks.MockRoomRepo, *mocks.MockScheduleRepo, *mocks.MockSlotRepo)
		wantErr error
	}{
		{name: "forbidden", input: CreateScheduleInput{RoomID: "room1", ActorRole: entity.UserRoleUser}, wantErr: ErrForbidden},
		{name: "empty room id", input: CreateScheduleInput{ActorRole: entity.UserRoleAdmin}, wantErr: ErrInvalidRequest},
		{name: "invalid days", input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{0}, StartTime: "09:00", EndTime: "18:00", ActorRole: entity.UserRoleAdmin}, wantErr: ErrInvalidRequest},
		{name: "invalid start time", input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "bad", EndTime: "18:00", ActorRole: entity.UserRoleAdmin}, wantErr: ErrInvalidRequest},
		{name: "invalid end time", input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "bad", ActorRole: entity.UserRoleAdmin}, wantErr: ErrInvalidRequest},
		{
			name:  "room exists repo error",
			input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "18:00", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(false, errors.New("db down"))
			},
			wantErr: errors.New("db down"),
		},
		{
			name:  "room not found",
			input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "18:00", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(false, nil)
			},
			wantErr: ErrRoomNotFound,
		},
		{
			name:  "schedule exists error",
			input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "18:00", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().ExistsByRoomID(gomock.Any(), "room1").Return(false, errors.New("db down"))
			},
			wantErr: errors.New("db down"),
		},
		{
			name:  "schedule already exists",
			input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "18:00", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().ExistsByRoomID(gomock.Any(), "room1").Return(true, nil)
			},
			wantErr: ErrScheduleExists,
		},
		{
			name:  "create schedule error",
			input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "18:00", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().ExistsByRoomID(gomock.Any(), "room1").Return(false, nil)
				scheduleRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(entity.Schedule{})).Return(entity.Schedule{}, errors.New("insert failed"))
			},
			wantErr: errors.New("insert failed"),
		},
		{
			name:  "bulk create slots error",
			input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "18:00", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().ExistsByRoomID(gomock.Any(), "room1").Return(false, nil)
				scheduleRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(entity.Schedule{})).DoAndReturn(func(_ context.Context, s entity.Schedule) (entity.Schedule, error) {
					return s, nil
				})
				slotRepo.EXPECT().BulkCreate(gomock.Any(), gomock.Any()).Return(errors.New("bulk failed"))
			},
			wantErr: errors.New("bulk failed"),
		},
		{
			name:  "update last date error",
			input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1}, StartTime: "09:00", EndTime: "18:00", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().ExistsByRoomID(gomock.Any(), "room1").Return(false, nil)
				scheduleRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(entity.Schedule{})).DoAndReturn(func(_ context.Context, s entity.Schedule) (entity.Schedule, error) {
					return s, nil
				})
				slotRepo.EXPECT().BulkCreate(gomock.Any(), gomock.Any()).Return(nil)
				roomRepo.EXPECT().UpdateLastDate(gomock.Any(), "room1", gomock.AssignableToTypeOf(time.Time{})).Return(errors.New("update failed"))
			},
			wantErr: errors.New("update failed"),
		},
		{
			name:  "success",
			input: CreateScheduleInput{RoomID: "room1", DaysOfWeek: []int{1, 1, 2}, StartTime: "09:00", EndTime: "10:00", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo, scheduleRepo *mocks.MockScheduleRepo, slotRepo *mocks.MockSlotRepo) {
				roomRepo.EXPECT().ExistsByID(gomock.Any(), "room1").Return(true, nil)
				scheduleRepo.EXPECT().ExistsByRoomID(gomock.Any(), "room1").Return(false, nil)
				scheduleRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(entity.Schedule{})).DoAndReturn(func(_ context.Context, s entity.Schedule) (entity.Schedule, error) {
					if len(s.DaysOfWeek) != 2 {
						t.Fatalf("expected deduplicated days, got %v", s.DaysOfWeek)
					}
					return s, nil
				})
				slotRepo.EXPECT().BulkCreate(gomock.Any(), gomock.Any()).DoAndReturn(func(_ context.Context, slots []entity.Slot) error {
					if len(slots) == 0 {
						t.Fatal("expected generated slots")
					}
					return nil
				})
				roomRepo.EXPECT().UpdateLastDate(gomock.Any(), "room1", gomock.AssignableToTypeOf(time.Time{})).Return(nil)
			},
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

			svc := NewScheduleService(roomRepo, scheduleRepo, slotRepo)
			_, err := svc.CreateSchedule(context.Background(), tt.input)
			if tt.wantErr != nil {
				if err == nil || err.Error() != tt.wantErr.Error() {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
