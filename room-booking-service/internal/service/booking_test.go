package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/mocks"
	"room-booking-service/internal/repo"

	"go.uber.org/mock/gomock"
)

func TestBookingService_CreateBooking(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   CreateBookingInput
		setup   func(*mocks.MockBookingRepo, *mocks.MockSlotRepo)
		wantErr error
	}{
		{name: "forbidden", input: CreateBookingInput{ActorRole: entity.UserRoleAdmin}, wantErr: ErrForbidden},
		{name: "invalid request", input: CreateBookingInput{ActorRole: entity.UserRoleUser}, wantErr: ErrInvalidRequest},
		{
			name:  "slot not found",
			input: CreateBookingInput{SlotID: "slot1", ActorUserID: "user1", ActorRole: entity.UserRoleUser},
			setup: func(bookingRepo *mocks.MockBookingRepo, slotRepo *mocks.MockSlotRepo) {
				slotRepo.EXPECT().GetByID(gomock.Any(), "slot1").Return(entity.Slot{}, repo.ErrNotFound)
			},
			wantErr: ErrSlotNotFound,
		},
		{
			name:  "slot repo error",
			input: CreateBookingInput{SlotID: "slot1", ActorUserID: "user1", ActorRole: entity.UserRoleUser},
			setup: func(bookingRepo *mocks.MockBookingRepo, slotRepo *mocks.MockSlotRepo) {
				slotRepo.EXPECT().GetByID(gomock.Any(), "slot1").Return(entity.Slot{}, errors.New("db down"))
			},
			wantErr: errors.New("db down"),
		},
		{
			name:  "past slot",
			input: CreateBookingInput{SlotID: "slot1", ActorUserID: "user1", ActorRole: entity.UserRoleUser},
			setup: func(bookingRepo *mocks.MockBookingRepo, slotRepo *mocks.MockSlotRepo) {
				slotRepo.EXPECT().GetByID(gomock.Any(), "slot1").Return(entity.Slot{ID: "slot1", StartAt: time.Now().UTC().Add(-time.Hour)}, nil)
			},
			wantErr: ErrInvalidRequest,
		},
		{
			name:  "booking conflict",
			input: CreateBookingInput{SlotID: "slot1", ActorUserID: "user1", ActorRole: entity.UserRoleUser},
			setup: func(bookingRepo *mocks.MockBookingRepo, slotRepo *mocks.MockSlotRepo) {
				slotRepo.EXPECT().GetByID(gomock.Any(), "slot1").Return(entity.Slot{ID: "slot1", StartAt: time.Now().UTC().Add(time.Hour)}, nil)
				bookingRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(entity.Booking{})).Return(entity.Booking{}, repo.ErrConflict)
			},
			wantErr: ErrSlotAlreadyTaken,
		},
		{
			name:  "success",
			input: CreateBookingInput{SlotID: "slot1", ActorUserID: "user1", ActorRole: entity.UserRoleUser},
			setup: func(bookingRepo *mocks.MockBookingRepo, slotRepo *mocks.MockSlotRepo) {
				slotRepo.EXPECT().GetByID(gomock.Any(), "slot1").Return(entity.Slot{ID: "slot1", StartAt: time.Now().UTC().Add(time.Hour)}, nil)
				bookingRepo.EXPECT().Create(gomock.Any(), gomock.AssignableToTypeOf(entity.Booking{})).DoAndReturn(func(_ context.Context, b entity.Booking) (entity.Booking, error) {
					if b.SlotID != "slot1" || b.UserID != "user1" || b.Status != entity.BookingStatusActive {
						t.Fatalf("unexpected booking: %+v", b)
					}
					return b, nil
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

			bookingRepo := mocks.NewMockBookingRepo(ctrl)
			slotRepo := mocks.NewMockSlotRepo(ctrl)
			if tt.setup != nil {
				tt.setup(bookingRepo, slotRepo)
			}

			svc := NewBookingService(bookingRepo, slotRepo, nil)
			_, err := svc.CreateBooking(context.Background(), tt.input)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) && (err == nil || err.Error() != tt.wantErr.Error()) {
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

func TestBookingService_ListBookings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		page     int
		pageSize int
		role     entity.UserRole
		setup    func(*mocks.MockBookingRepo)
		want     []entity.Booking
		wantTotal int
		wantErr  error
	}{
		{name: "forbidden", role: entity.UserRoleUser, wantErr: ErrForbidden},
		{name: "invalid page size", role: entity.UserRoleAdmin, pageSize: 101, wantErr: ErrInvalidRequest},
		{
			name:     "success with defaults",
			role:     entity.UserRoleAdmin,
			page:     0,
			pageSize: 0,
			setup: func(bookingRepo *mocks.MockBookingRepo) {
				bookingRepo.EXPECT().ListAll(gomock.Any(), 1, 20).Return([]entity.Booking{{ID: "b1"}}, 1, nil)
			},
			want: []entity.Booking{{ID: "b1"}},
			wantTotal: 1,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			bookingRepo := mocks.NewMockBookingRepo(ctrl)
			if tt.setup != nil {
				tt.setup(bookingRepo)
			}

			svc := NewBookingService(bookingRepo, mocks.NewMockSlotRepo(ctrl), nil)
			got, total, err := svc.ListBookings(context.Background(), tt.page, tt.pageSize, tt.role)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if total != tt.wantTotal || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("expected (%v,%d), got (%v,%d)", tt.want, tt.wantTotal, got, total)
			}
		})
	}
}

func TestBookingService_ListMyBookings(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	bookingRepo := mocks.NewMockBookingRepo(ctrl)
	bookingRepo.EXPECT().ListMyFuture(gomock.Any(), "user1", gomock.AssignableToTypeOf(time.Time{})).Return([]entity.Booking{{ID: "b1"}}, nil)

	svc := NewBookingService(bookingRepo, mocks.NewMockSlotRepo(ctrl), nil)
	got, err := svc.ListMyBookings(context.Background(), "user1", entity.UserRoleUser)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].ID != "b1" {
		t.Fatalf("unexpected bookings: %v", got)
	}

	_, err = svc.ListMyBookings(context.Background(), "user1", entity.UserRoleAdmin)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestBookingService_CancelBooking(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		role    entity.UserRole
		bookingID string
		actorID string
		setup   func(*mocks.MockBookingRepo)
		wantErr error
		want    entity.Booking
	}{
		{name: "forbidden", role: entity.UserRoleAdmin, bookingID: "b1", actorID: "u1", wantErr: ErrForbidden},
		{
			name: "not found",
			role: entity.UserRoleUser, bookingID: "b1", actorID: "u1",
			setup: func(bookingRepo *mocks.MockBookingRepo) {
				bookingRepo.EXPECT().GetByID(gomock.Any(), "b1").Return(entity.Booking{}, repo.ErrNotFound)
			},
			wantErr: ErrBookingNotFound,
		},
		{
			name: "foreign booking",
			role: entity.UserRoleUser, bookingID: "b1", actorID: "u1",
			setup: func(bookingRepo *mocks.MockBookingRepo) {
				bookingRepo.EXPECT().GetByID(gomock.Any(), "b1").Return(entity.Booking{ID: "b1", UserID: "u2", Status: entity.BookingStatusActive}, nil)
			},
			wantErr: ErrForbidden,
		},
		{
			name: "already cancelled",
			role: entity.UserRoleUser, bookingID: "b1", actorID: "u1",
			setup: func(bookingRepo *mocks.MockBookingRepo) {
				bookingRepo.EXPECT().GetByID(gomock.Any(), "b1").Return(entity.Booking{ID: "b1", UserID: "u1", Status: entity.BookingStatusCancelled}, nil)
			},
			want: entity.Booking{ID: "b1", UserID: "u1", Status: entity.BookingStatusCancelled},
		},
		{
			name: "cancel success",
			role: entity.UserRoleUser, bookingID: "b1", actorID: "u1",
			setup: func(bookingRepo *mocks.MockBookingRepo) {
				bookingRepo.EXPECT().GetByID(gomock.Any(), "b1").Return(entity.Booking{ID: "b1", UserID: "u1", Status: entity.BookingStatusActive}, nil)
				bookingRepo.EXPECT().Cancel(gomock.Any(), "b1", gomock.AssignableToTypeOf(time.Time{})).Return(entity.Booking{ID: "b1", UserID: "u1", Status: entity.BookingStatusCancelled}, nil)
			},
			want: entity.Booking{ID: "b1", UserID: "u1", Status: entity.BookingStatusCancelled},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			bookingRepo := mocks.NewMockBookingRepo(ctrl)
			if tt.setup != nil {
				tt.setup(bookingRepo)
			}

			svc := NewBookingService(bookingRepo, mocks.NewMockSlotRepo(ctrl), nil)
			got, err := svc.CancelBooking(context.Background(), tt.bookingID, tt.actorID, tt.role)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("expected %v, got %v", tt.want, got)
			}
		})
	}
}
