package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rasz60/daypad/backend/internal/domain"
)

type FriendRepository struct{ pool *pgxpool.Pool }

func NewFriendRepository(pool *pgxpool.Pool) *FriendRepository { return &FriendRepository{pool: pool} }

var _ domain.FriendRepository = (*FriendRepository)(nil)

// Request 는 친구 신청을 보낸다. 상대가 이미 나에게 신청해 둔 상태면 바로 친구가 된다.
func (r *FriendRepository) Request(ctx context.Context, from, to string) error {
	tag, err := r.pool.Exec(ctx, `
		UPDATE day.friendships SET status = 'accepted'
		 WHERE requester_id = $2 AND addressee_id = $1 AND status = 'pending'`, from, to)
	if err != nil {
		return translate("friend repository: request", err)
	}
	if tag.RowsAffected() > 0 {
		return nil
	}
	_, err = r.pool.Exec(ctx, `INSERT INTO day.friendships (requester_id, addressee_id) VALUES ($1, $2)`, from, to)
	if err != nil {
		return translate("friend repository: request", err)
	}
	return nil
}

func (r *FriendRepository) Accept(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE day.friendships SET status = 'accepted'
		WHERE id = $1 AND addressee_id = $2 AND status = 'pending'`, id, userID)
	if err != nil {
		return translate("friend repository: accept", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("friend repository: accept", errNoRows)
	}
	return nil
}

func (r *FriendRepository) Remove(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM day.friendships WHERE id = $1 AND (requester_id = $2 OR addressee_id = $2)`, id, userID)
	if err != nil {
		return translate("friend repository: remove", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("friend repository: remove", errNoRows)
	}
	return nil
}

func (r *FriendRepository) List(ctx context.Context, userID string) ([]domain.Friend, error) {
	const q = `
		SELECT f.id, p.id, coalesce(p.email, ''), p.display_name, p.created_at, f.status,
		       f.requester_id = $1,
		       CASE WHEN f.requester_id = $1 THEN f.requester_shares_calendar ELSE f.addressee_shares_calendar END,
		       CASE WHEN f.requester_id = $1 THEN f.addressee_shares_calendar ELSE f.requester_shares_calendar END
		  FROM day.friendships f
		  JOIN day.profiles p ON p.id = CASE WHEN f.requester_id = $1 THEN f.addressee_id ELSE f.requester_id END
		 WHERE f.requester_id = $1 OR f.addressee_id = $1
		 ORDER BY f.status, p.display_name`
	rows, err := r.pool.Query(ctx, q, userID)
	if err != nil {
		return nil, translate("friend repository: list", err)
	}
	defer rows.Close()
	out := []domain.Friend{}
	for rows.Next() {
		var f domain.Friend
		var status string
		var iAmRequester bool
		if err := rows.Scan(&f.ID, &f.User.ID, &f.User.Email, &f.User.DisplayName, &f.User.CreatedAt, &status, &iAmRequester, &f.ShareMine, &f.ShareTheirs); err != nil {
			return nil, translate("friend repository: scan", err)
		}
		switch {
		case status == "accepted":
			f.State = "accepted"
		case iAmRequester:
			f.State = "outgoing"
			f.User.Email = ""
		default:
			f.State = "incoming"
			f.User.Email = ""
		}
		out = append(out, f)
	}
	return out, translate("friend repository: rows", rows.Err())
}

func (r *FriendRepository) SetShareCalendar(ctx context.Context, userID, id string, share bool) error {
	const q = `
		UPDATE day.friendships
		   SET requester_shares_calendar = CASE WHEN requester_id = $2 THEN $3 ELSE requester_shares_calendar END,
		       addressee_shares_calendar = CASE WHEN addressee_id = $2 THEN $3 ELSE addressee_shares_calendar END
		 WHERE id = $1 AND status = 'accepted' AND (requester_id = $2 OR addressee_id = $2)`
	tag, err := r.pool.Exec(ctx, q, id, userID, share)
	if err != nil {
		return translate("friend repository: share calendar", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("friend repository: share calendar", errNoRows)
	}
	return nil
}

func (r *FriendRepository) AreFriends(ctx context.Context, a, b string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM day.friendships WHERE status = 'accepted'
		AND ((requester_id = $1 AND addressee_id = $2) OR (requester_id = $2 AND addressee_id = $1)))`, a, b).Scan(&ok)
	return ok, translate("friend repository: are friends", err)
}
