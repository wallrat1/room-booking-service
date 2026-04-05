package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/mocks"

	"go.uber.org/mock/gomock"
)

func TestRoomService_CreateRoom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   CreateRoomInput
		setup   func(*mocks.MockRoomRepo)
		wantErr error
	}{
		{name: "forbidden", input: CreateRoomInput{Name: "Room", ActorRole: entity.UserRoleUser}, wantErr: ErrForbidden},
		{name: "empty name", input: CreateRoomInput{Name: "   ", ActorRole: entity.UserRoleAdmin}, wantErr: ErrInvalidRequest},
		{
			name:  "repo error",
			input: CreateRoomInput{Name: "Room A", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo) {
				roomRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(entity.Room{})).Return(entity.Room{}, errors.New("insert failed"))
			},
			wantErr: errors.New("insert failed"),
		},
		{
			name:  "success trims name",
			input: CreateRoomInput{Name: "  Room A  ", ActorRole: entity.UserRoleAdmin},
			setup: func(roomRepo *mocks.MockRoomRepo) {
				roomRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(entity.Room{})).DoAndReturn(func(_ context.Context, room entity.Room) (entity.Room, error) {
					if room.Name != "Room A" {
						t.Fatalf("expected trimmed name, got %q", room.Name)
					}
					if room.ID == "" {
						t.Fatal("expected generated id")
					}
					return room, nil
				})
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
			if tt.setup != nil {
				tt.setup(roomRepo)
			}

			svc := NewRoomService(roomRepo)
			_, err := svc.CreateRoom(context.Background(), tt.input)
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

func TestRoomService_ListRooms(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	now := time.Now().UTC()
	rooms := []entity.Room{{ID: "1", Name: "A", CreatedAt: &now}}

	roomRepo := mocks.NewMockRoomRepo(ctrl)
	roomRepo.EXPECT().List(gomock.Any()).Return(rooms, nil)

	svc := NewRoomService(roomRepo)
	got, err := svc.ListRooms(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !reflect.DeepEqual(got, rooms) {
		t.Fatalf("expected %v, got %v", rooms, got)
	}
}
