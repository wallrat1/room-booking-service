package pgdb

import (
	"context"
	"errors"
	"fmt"
	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepo struct {
	pool *pgxpool.Pool
}

func NewBookingRepo(pool *pgxpool.Pool) *BookingRepo {
	return &BookingRepo{
		pool: pool,
	}
}

func (r *BookingRepo) Create(ctx context.Context, booking entity.Booking) (entity.Booking, error) {
	const query = `
		insert into bookings (id, slot_id, user_id, status, conference_link)
		values ($1, $2, $3, $4, $5)
		returning created_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		booking.ID,
		booking.SlotID,
		booking.UserID,
		booking.Status,
		booking.ConferenceLink,
	).Scan(&booking.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return entity.Booking{}, repo.ErrConflict
		}
		return entity.Booking{}, fmt.Errorf("create booking: %w", err)
	}

	return booking, nil
}

func (r *BookingRepo) GetByID(ctx context.Context, id string) (entity.Booking, error) {
	const query = `
		select id, slot_id, user_id, status, conference_link, created_at, cancelled_at
		from bookings
		where id = $1
	`

	var booking entity.Booking
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
		&booking.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Booking{}, repo.ErrNotFound
		}
		return entity.Booking{}, fmt.Errorf("get booking by id: %w", err)
	}

	return booking, nil
}

func (r *BookingRepo) ListAll(ctx context.Context, page int, pageSize int) ([]entity.Booking, int, error) {
	offset := (page - 1) * pageSize

	const query = `
		select id, slot_id, user_id, status, conference_link, created_at, cancelled_at
		from bookings
		order by created_at desc, id desc
		limit $1 offset $2
	`

	rows, err := r.pool.Query(ctx, query, pageSize, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list all bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]entity.Booking, 0)
	for rows.Next() {
		var booking entity.Booking
		if err := rows.Scan(
			&booking.ID,
			&booking.SlotID,
			&booking.UserID,
			&booking.Status,
			&booking.ConferenceLink,
			&booking.CreatedAt,
			&booking.CancelledAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan booking: %w", err)
		}
		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate bookings: %w", err)
	}

	const countQuery = `select count(*) from bookings`

	var total int
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count bookings: %w", err)
	}

	return bookings, total, nil
}

func (r *BookingRepo) ListMyFuture(ctx context.Context, userID string, now time.Time) ([]entity.Booking, error) {
	const query = `
		select b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at, b.cancelled_at
		from bookings b
		join slots s on s.id = b.slot_id
		where b.user_id = $1
		  and s.start_at >= $2
		order by s.start_at asc, b.created_at asc
	`

	rows, err := r.pool.Query(ctx, query, userID, now.UTC())
	if err != nil {
		return nil, fmt.Errorf("list my future bookings: %w", err)
	}
	defer rows.Close()

	bookings := make([]entity.Booking, 0)
	for rows.Next() {
		var booking entity.Booking
		if err := rows.Scan(
			&booking.ID,
			&booking.SlotID,
			&booking.UserID,
			&booking.Status,
			&booking.ConferenceLink,
			&booking.CreatedAt,
			&booking.CancelledAt,
		); err != nil {
			return nil, fmt.Errorf("scan my booking: %w", err)
		}
		bookings = append(bookings, booking)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate my bookings: %w", err)
	}

	return bookings, nil
}

func (r *BookingRepo) Cancel(ctx context.Context, bookingID string, cancelledAt time.Time) (entity.Booking, error) {
	const query = `
		update bookings
		set status = 'cancelled',
		    cancelled_at = $2
		where id = $1
		returning id, slot_id, user_id, status, conference_link, created_at, cancelled_at
	`

	var booking entity.Booking
	err := r.pool.QueryRow(ctx, query, bookingID, cancelledAt.UTC()).Scan(
		&booking.ID,
		&booking.SlotID,
		&booking.UserID,
		&booking.Status,
		&booking.ConferenceLink,
		&booking.CreatedAt,
		&booking.CancelledAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Booking{}, repo.ErrNotFound
		}
		return entity.Booking{}, fmt.Errorf("cancel booking: %w", err)
	}

	return booking, nil
}

func (r *BookingRepo) UpdateLink(ctx context.Context, id string, link string) error {
	const query = `
		update bookings
		set conference_link = $2
		where id=$1
	`
	_, err := r.pool.Exec(ctx, query, id, link)
	return err

}
