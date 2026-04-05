package service

import (
	"context"
	"time"

	"room-booking-service/internal/entity"
)

type AuthService interface {
	DummyLogin(ctx context.Context, role string) (string, error)
	Login(ctx context.Context, input LoginInput) (string, error)
	Register(ctx context.Context, input RegisterInput) (entity.User, error)
}

type CreateRoomInput struct {
	Name        string
	Description *string
	Capacity    *int
	ActorRole   entity.UserRole
}

type RoomService interface {
	CreateRoom(ctx context.Context, input CreateRoomInput) (entity.Room, error)
	ListRooms(ctx context.Context) ([]entity.Room, error)
}

type CreateScheduleInput struct {
	RoomID     string
	DaysOfWeek []int
	StartTime  string
	EndTime    string
	ActorRole  entity.UserRole
}

type ScheduleService interface {
	CreateSchedule(ctx context.Context, input CreateScheduleInput) (entity.Schedule, error)
}

type SlotService interface {
	ListAvailableSlots(ctx context.Context, roomID string, date time.Time) ([]entity.Slot, error)
}
type LoginInput struct {
	Email   string
	Passwod string
}
type RegisterInput struct {
	Email   string
	Passwod string
	Role    string
}
type CreateBookingInput struct {
	SlotID               string
	ActorUserID          string
	ActorRole            entity.UserRole
	CreateConferenceLink bool
}

type BookingService interface {
	CreateBooking(ctx context.Context, input CreateBookingInput) (entity.Booking, error)
	ListBookings(ctx context.Context, page int, pageSize int, actorRole entity.UserRole) ([]entity.Booking, int, error)
	ListMyBookings(ctx context.Context, actorUserID string, actorRole entity.UserRole) ([]entity.Booking, error)
	CancelBooking(ctx context.Context, bookingID string, actorUserID string, actorRole entity.UserRole) (entity.Booking, error)
}
