package pgdb

import (
	"context"
	"errors"
	"room-booking-service/internal/entity"
	"room-booking-service/internal/repo"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{
		pool: pool,
	}
}
func (r *UserRepo) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	var resp entity.User
	query := `
		select u.id, u.email, u.password_hash, u.role, u.created_at
		from users u 
		where u.email=$1
		`
	err := r.pool.QueryRow(ctx, query, email).Scan(&resp.ID, &resp.Email, &resp.Hpassword, &resp.Role, &resp.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, repo.ErrNotFound
		}
		return entity.User{}, err
	}
	return resp, nil
}

func (r *UserRepo) Create(ctx context.Context, user entity.User) (entity.User, error) {
	query := `
		insert into users (id, email, password_hash, role) 
		values ($1, $2, $3, $4) 
		returning created_at
		`
	err := r.pool.QueryRow(ctx, query, user.ID, user.Email, user.Hpassword, user.Role).Scan(&user.CreatedAt)
	if err != nil {
		return entity.User{}, err
	}
	return user, nil
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (entity.User, error) {
	var resp entity.User
	query := `
		select u.id, u.email, u.password_hash, u.role, u.created_at
		from users u 
		where u.id=$1
		`
	err := r.pool.QueryRow(ctx, query, id).Scan(&resp.ID, &resp.Email, &resp.Hpassword, &resp.Role, &resp.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, repo.ErrNotFound
		}
		return entity.User{}, err
	}
	return resp, nil
}
