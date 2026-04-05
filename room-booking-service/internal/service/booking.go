package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"
	"room-booking-service/pkg/mirotalk"
)

type bookingService struct {
	bookingRepo repo.BookingRepo
	slotRepo    repo.SlotRepo
	mtClient    *mirotalk.Client
}

func NewBookingService(
	bookingRepo repo.BookingRepo,
	slotRepo repo.SlotRepo,
	mtClient *mirotalk.Client,
) BookingService {
	return &bookingService{
		bookingRepo: bookingRepo,
		slotRepo:    slotRepo,
		mtClient:    mtClient,
	}
}

func (s *bookingService) CreateBooking(ctx context.Context, input CreateBookingInput) (entity.Booking, error) {
	if input.ActorRole != entity.UserRoleUser {
		return entity.Booking{}, ErrForbidden
	}

	if input.SlotID == "" || input.ActorUserID == "" {
		return entity.Booking{}, ErrInvalidRequest
	}

	slot, err := s.slotRepo.GetByID(ctx, input.SlotID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return entity.Booking{}, ErrSlotNotFound
		}
		return entity.Booking{}, err
	}

	now := time.Now().UTC()
	if slot.StartAt.Before(now) {
		return entity.Booking{}, ErrInvalidRequest
	}

	var conferenceLink *string
	needRetryLink := false
	if input.CreateConferenceLink {
		if s.mtClient != nil {
			link, err := s.mtClient.CreateMeeting()
			if err != nil {
				needRetryLink = true
			} else {
				conferenceLink = &link
			}
		}
	}

	booking := entity.Booking{
		ID:             uuid.NewString(),
		SlotID:         slot.ID,
		UserID:         input.ActorUserID,
		Status:         entity.BookingStatusActive,
		ConferenceLink: conferenceLink,
	}

	booking, err = s.bookingRepo.Create(ctx, booking)
	if err != nil {
		if errors.Is(err, repo.ErrConflict) {
			return entity.Booking{}, ErrSlotAlreadyTaken
		}
		return entity.Booking{}, err
	}

	if needRetryLink && s.mtClient != nil {
		go func() {
			for i := 0; i < 3; i++ {
				link, err := s.mtClient.CreateMeeting()
				if err == nil {
					_ = s.bookingRepo.UpdateLink(context.Background(), booking.ID, link)
					break
				}
				time.Sleep(time.Second * time.Duration(1<<i))
			}
		}()
	}

	return booking, nil
}

func (s *bookingService) ListBookings(ctx context.Context, page int, pageSize int, actorRole entity.UserRole) ([]entity.Booking, int, error) {
	if actorRole != entity.UserRoleAdmin {
		return nil, 0, ErrForbidden
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		return nil, 0, ErrInvalidRequest
	}

	return s.bookingRepo.ListAll(ctx, page, pageSize)
}

func (s *bookingService) ListMyBookings(ctx context.Context, actorUserID string, actorRole entity.UserRole) ([]entity.Booking, error) {
	if actorRole != entity.UserRoleUser {
		return nil, ErrForbidden
	}

	return s.bookingRepo.ListMyFuture(ctx, actorUserID, time.Now().UTC())
}

func (s *bookingService) CancelBooking(ctx context.Context, bookingID string, actorUserID string, actorRole entity.UserRole) (entity.Booking, error) {
	if actorRole != entity.UserRoleUser {
		return entity.Booking{}, ErrForbidden
	}

	booking, err := s.bookingRepo.GetByID(ctx, bookingID)
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return entity.Booking{}, ErrBookingNotFound
		}
		return entity.Booking{}, err
	}

	if booking.UserID != actorUserID {
		return entity.Booking{}, ErrForbidden
	}

	if booking.Status == entity.BookingStatusCancelled {
		return booking, nil
	}

	booking, err = s.bookingRepo.Cancel(ctx, bookingID, time.Now().UTC())
	if err != nil {
		if errors.Is(err, repo.ErrNotFound) {
			return entity.Booking{}, ErrBookingNotFound
		}
		return entity.Booking{}, err
	}

	return booking, nil
}
