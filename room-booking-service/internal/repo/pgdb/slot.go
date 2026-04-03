package pgdb

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"
)

type SlotRepo struct {
	pool *pgxpool.Pool
}

func NewSlotRepo(pool *pgxpool.Pool) *SlotRepo {
	return &SlotRepo{pool: pool}
}

func (r *SlotRepo) BulkCreate(ctx context.Context, slots []entity.Slot) error {
	if len(slots) == 0 {
		return nil
	}

	const query = `
		insert into slots (id, room_id, start_at, end_at)
		values ($1, $2, $3, $4)
		on conflict (room_id, start_at, end_at) do nothing
	`

	batch := &pgx.Batch{}
	for _, slot := range slots {
		batch.Queue(query, slot.ID, slot.RoomID, slot.StartAt, slot.EndAt)
	}

	results := r.pool.SendBatch(ctx, batch)
	defer results.Close()

	for range slots {
		if _, err := results.Exec(); err != nil {
			return fmt.Errorf("bulk create slots: %w", err)
		}
	}

	return nil
}

func (r *SlotRepo) GetByID(ctx context.Context, id string) (entity.Slot, error) {
	const query = `
		select id, room_id, start_at, end_at
		from slots
		where id = $1
	`

	var slot entity.Slot
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&slot.ID,
		&slot.RoomID,
		&slot.StartAt,
		&slot.EndAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Slot{}, repo.ErrNotFound
		}
		return entity.Slot{}, fmt.Errorf("get slot by id: %w", err)
	}

	return slot, nil
}

func (r *SlotRepo) ListAvailableByRoomAndDate(ctx context.Context, roomID string, date time.Time) ([]entity.Slot, error) {
	dayStart := time.Date(date.UTC().Year(), date.UTC().Month(), date.UTC().Day(), 0, 0, 0, 0, time.UTC)
	dayEnd := dayStart.Add(24 * time.Hour)

	const query = `
		select s.id, s.room_id, s.start_at, s.end_at
		from slots s
		left join bookings b
		  on b.slot_id = s.id
		 and b.status = 'active'
		where s.room_id = $1
		  and s.start_at >= $2
		  and s.start_at < $3
		  and b.slot_id is null
		order by s.start_at asc
	`

	rows, err := r.pool.Query(ctx, query, roomID, dayStart, dayEnd)
	if err != nil {
		return nil, fmt.Errorf("list available slots by room and date: %w", err)
	}
	defer rows.Close()

	slots := make([]entity.Slot, 0)
	for rows.Next() {
		var slot entity.Slot
		if err := rows.Scan(&slot.ID, &slot.RoomID, &slot.StartAt, &slot.EndAt); err != nil {
			return nil, fmt.Errorf("scan slot: %w", err)
		}
		slots = append(slots, slot)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate slots: %w", err)
	}

	return slots, nil
}
