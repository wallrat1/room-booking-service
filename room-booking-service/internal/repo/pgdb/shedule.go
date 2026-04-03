package pgdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"
)

type ScheduleRepo struct {
	pool *pgxpool.Pool
}

func NewScheduleRepo(pool *pgxpool.Pool) *ScheduleRepo {
	return &ScheduleRepo{pool: pool}
}

func (r *ScheduleRepo) Create(ctx context.Context, schedule entity.Schedule) (entity.Schedule, error) {
	const query = `
		insert into schedules (id, room_id, days_of_week, start_time, end_time)
		values ($1, $2, $3, $4, $5)
		returning created_at
	`

	err := r.pool.QueryRow(
		ctx,
		query,
		schedule.ID,
		schedule.RoomID,
		schedule.DaysOfWeek,
		schedule.StartTime,
		schedule.EndTime,
	).Scan(&schedule.CreatedAt)
	if err != nil {
		return entity.Schedule{}, fmt.Errorf("create schedule: %w", err)
	}

	return schedule, nil
}

func (r *ScheduleRepo) GetByRoomID(ctx context.Context, roomID string) (entity.Schedule, error) {
	const query = `
		select
			id,
			room_id,
			days_of_week,
			to_char(start_time, 'HH24:MI') as start_time,
			to_char(end_time, 'HH24:MI') as end_time,
			created_at
		from schedules
		where room_id = $1
	`

	var schedule entity.Schedule
	err := r.pool.QueryRow(ctx, query, roomID).Scan(
		&schedule.ID,
		&schedule.RoomID,
		&schedule.DaysOfWeek,
		&schedule.StartTime,
		&schedule.EndTime,
		&schedule.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.Schedule{}, repo.ErrNotFound
		}
		return entity.Schedule{}, fmt.Errorf("get schedule by room id: %w", err)
	}

	return schedule, nil
}

func (r *ScheduleRepo) ExistsByRoomID(ctx context.Context, roomID string) (bool, error) {
	const query = `select exists(select 1 from schedules where room_id = $1)`

	var exists bool
	if err := r.pool.QueryRow(ctx, query, roomID).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists schedule by room id: %w", err)
	}

	return exists, nil
}
