package pgdb

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"room-booking-service/internal/entity"
)

type RoomRepo struct {
	pool *pgxpool.Pool
}

func NewRoomRepo(pool *pgxpool.Pool) *RoomRepo {
	return &RoomRepo{
		pool: pool,
	}
}

func (r *RoomRepo) Create(ctx context.Context, room entity.Room) (entity.Room, error) {
	const query = `
		insert into rooms (id, name, description, capacity, last_date_generated)
		values ($1, $2, $3, $4, $5)
		returning created_at
	`

	err := r.pool.QueryRow(ctx, query, room.ID, room.Name, room.Description, room.Capacity, room.LastDateGenerated).Scan(&room.CreatedAt)
	if err != nil {
		return entity.Room{}, fmt.Errorf("create room: %w", err)
	}

	return room, nil
}

func (r *RoomRepo) List(ctx context.Context) ([]entity.Room, error) {
	const query = `
		select id, name, description, capacity, last_date_generated, created_at
		from rooms
		order by created_at desc, id desc
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("list rooms: %w", err)
	}
	defer rows.Close()

	rooms := make([]entity.Room, 0)
	for rows.Next() {
		var room entity.Room
		if err := rows.Scan(&room.ID, &room.Name, &room.Description, &room.Capacity, &room.LastDateGenerated, &room.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan room: %w", err)
		}
		rooms = append(rooms, room)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate rooms: %w", err)
	}

	return rooms, nil
}

func (r *RoomRepo) GetByID(ctx context.Context, id string) (entity.Room, error) {
	const query = `
		select id, name, description, capacity, last_date_generated, created_at
		from rooms
		where id = $1
	`

	var room entity.Room
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&room.ID,
		&room.Name,
		&room.Description,
		&room.Capacity,
		&room.LastDateGenerated,
		&room.CreatedAt,
	)
	if err != nil {
		return entity.Room{}, fmt.Errorf("get room by id: %w", err)
	}

	return room, nil
}

func (r *RoomRepo) ExistsByID(ctx context.Context, id string) (bool, error) {
	const query = `select exists(select 1 from rooms where id = $1)`

	var exists bool
	if err := r.pool.QueryRow(ctx, query, id).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists room by id: %w", err)
	}

	return exists, nil
}

func (r *RoomRepo) UpdateLastDate(ctx context.Context, id string, lastDate time.Time) error {
	const query = `
		update rooms
		set last_date_generated = $2
		where id=$1 and $2>last_date_generated
	`
	_, err := r.pool.Exec(ctx, query, id, lastDate)
	return err

}
