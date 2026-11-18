package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rasz60/daypad/backend/internal/domain"
)

// UserRepository 는 day.profiles (auth.users 와 1:1) 를 다룬다.
type UserRepository struct{ pool *pgxpool.Pool }

func NewUserRepository(pool *pgxpool.Pool) *UserRepository { return &UserRepository{pool: pool} }

var _ domain.UserRepository = (*UserRepository)(nil)

func (r *UserRepository) Ensure(ctx context.Context, id, email, displayName string) error {
	const q = `
		INSERT INTO day.profiles (id, email, display_name)
		VALUES ($1, nullif($2, ''), $3)
		ON CONFLICT (id) DO UPDATE
		   SET email = coalesce(excluded.email, day.profiles.email)
		 WHERE day.profiles.email IS DISTINCT FROM coalesce(excluded.email, day.profiles.email)`
	_, err := r.pool.Exec(ctx, q, id, email, displayName)
	return translate("user repository: ensure", err)
}

func (r *UserRepository) UpdateName(ctx context.Context, id, displayName string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE day.profiles SET display_name = $2, updated_at = now() WHERE id = $1`, id, displayName)
	if err != nil {
		return translate("user repository: update name", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("user repository: update name", errNoRows)
	}
	return nil
}

const userCols = `id, coalesce(email, ''), display_name, created_at`

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx, `SELECT `+userCols+` FROM day.profiles WHERE id = $1`, id).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.CreatedAt)
	if err != nil {
		return nil, translate("user repository: find by id", err)
	}
	return &u, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := r.pool.QueryRow(ctx, `SELECT `+userCols+` FROM day.profiles WHERE lower(email) = lower($1)`, email).
		Scan(&u.ID, &u.Email, &u.DisplayName, &u.CreatedAt)
	if err != nil {
		return nil, translate("user repository: find by email", err)
	}
	return &u, nil
}
