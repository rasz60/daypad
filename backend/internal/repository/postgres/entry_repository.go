package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rasz60/daypad/backend/internal/domain"
)

type EntryRepository struct{ pool *pgxpool.Pool }

func NewEntryRepository(pool *pgxpool.Pool) *EntryRepository { return &EntryRepository{pool: pool} }

var _ domain.EntryRepository = (*EntryRepository)(nil)

const entryCols = `id, entry_date::text, title, body, mood, updated_at`

func (r *EntryRepository) Save(ctx context.Context, userID string, e *domain.Entry) error {
	const q = `
		INSERT INTO day.entries (user_id, entry_date, title, body, mood)
		VALUES ($1, $2::date, $3, $4, $5)
		ON CONFLICT (user_id, entry_date) DO UPDATE
		   SET title = excluded.title, body = excluded.body, mood = excluded.mood, updated_at = now()
		RETURNING id, updated_at`
	err := r.pool.QueryRow(ctx, q, userID, e.Date, e.Title, e.Body, e.Mood).Scan(&e.ID, &e.UpdatedAt)
	return translate("entry repository: save", err)
}

func (r *EntryRepository) Get(ctx context.Context, userID, date string) (*domain.Entry, error) {
	var e domain.Entry
	err := r.pool.QueryRow(ctx, `SELECT `+entryCols+` FROM day.entries WHERE user_id = $1 AND entry_date = $2::date`, userID, date).
		Scan(&e.ID, &e.Date, &e.Title, &e.Body, &e.Mood, &e.UpdatedAt)
	if err != nil {
		return nil, translate("entry repository: get", err)
	}
	return &e, nil
}

func (r *EntryRepository) List(ctx context.Context, userID, from, to string) ([]domain.Entry, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+entryCols+` FROM day.entries
		WHERE user_id = $1 AND entry_date BETWEEN $2::date AND $3::date ORDER BY entry_date DESC`, userID, from, to)
	if err != nil {
		return nil, translate("entry repository: list", err)
	}
	defer rows.Close()
	out := []domain.Entry{}
	for rows.Next() {
		var e domain.Entry
		if err := rows.Scan(&e.ID, &e.Date, &e.Title, &e.Body, &e.Mood, &e.UpdatedAt); err != nil {
			return nil, translate("entry repository: scan", err)
		}
		out = append(out, e)
	}
	return out, translate("entry repository: rows", rows.Err())
}

func (r *EntryRepository) Delete(ctx context.Context, userID, date string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM day.entries WHERE user_id = $1 AND entry_date = $2::date`, userID, date)
	if err != nil {
		return translate("entry repository: delete", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("entry repository: delete", errNoRows)
	}
	return nil
}
