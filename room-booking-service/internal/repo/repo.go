package repo

import (
	"context"
	"time"

	"room-booking-service/internal/entity"
)

type UserRepo interface {
	Create(ctx context.Context, user entity.User) (entity.User, error)
	GetByEmail(ctx context.Context, email string) (entity.User, error)
	GetByID(ctx context.Context, id string) (entity.User, error)
}

type RoomRepo interface {
	Create(ctx context.Context, room entity.Room) (entity.Room, error)
	List(ctx context.Context) ([]entity.Room, error)
	GetByID(ctx context.Context, id string) (entity.Room, error)
	ExistsByID(ctx context.Context, id string) (bool, error)
	UpdateLastDate(ctx context.Context, id string, lastDate time.Time) error
}

type ScheduleRepo interface {
	Create(ctx context.Context, schedule entity.Schedule) (entity.Schedule, error)
	GetByRoomID(ctx context.Context, roomID string) (entity.Schedule, error)
	ExistsByRoomID(ctx context.Context, roomID string) (bool, error)
}

type SlotRepo interface {
	BulkCreate(ctx context.Context, slots []entity.Slot) error
	GetByID(ctx context.Context, id string) (entity.Slot, error)
	ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]entity.Slot, error)
}

type BookingRepo interface {
	Create(ctx context.Context, booking entity.Booking) (entity.Booking, error)
	UpdateLink(ctx context.Context, id string, link string) error
	GetByID(ctx context.Context, id string) (entity.Booking, error)
	ListAll(ctx context.Context, page int, pageSize int) ([]entity.Booking, int, error)
	ListMyFuture(ctx context.Context, userID string, now time.Time) ([]entity.Booking, error)
	Cancel(ctx context.Context, bookingID string, cancelledAt time.Time) (entity.Booking, error)
}
