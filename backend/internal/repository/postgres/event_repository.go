package postgres

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rasz60/daypad/backend/internal/domain"
)

type EventRepository struct{ pool *pgxpool.Pool }

func NewEventRepository(pool *pgxpool.Pool) *EventRepository { return &EventRepository{pool: pool} }

var _ domain.EventRepository = (*EventRepository)(nil)

func (r *EventRepository) Create(ctx context.Context, userID string, e *domain.Event) error {
	const q = `
		INSERT INTO day.events (user_id, title, event_date, start_time, end_time, place, note)
		VALUES ($1, $2, $3::date, nullif($4, '')::time, nullif($5, '')::time, $6, $7)
		RETURNING id`
	err := r.pool.QueryRow(ctx, q, userID, e.Title, e.Date, e.Start, e.End, e.Place, e.Note).Scan(&e.ID)
	return translate("event repository: create", err)
}

func (r *EventRepository) Update(ctx context.Context, userID string, e *domain.Event) error {
	const q = `
		UPDATE day.events
		   SET title = $3, event_date = $4::date, start_time = nullif($5, '')::time, end_time = nullif($6, '')::time,
		       place = $7, note = $8, updated_at = now()
		 WHERE id = $1 AND user_id = $2`
	tag, err := r.pool.Exec(ctx, q, e.ID, userID, e.Title, e.Date, e.Start, e.End, e.Place, e.Note)
	if err != nil {
		return translate("event repository: update", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("event repository: update", errNoRows)
	}
	return nil
}

func (r *EventRepository) Delete(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM day.events WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return translate("event repository: delete", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("event repository: delete", errNoRows)
	}
	return nil
}

func (r *EventRepository) SetDone(ctx context.Context, userID, id string, done bool) error {
	tag, err := r.pool.Exec(ctx, `UPDATE day.events SET done = $3, updated_at = now() WHERE id = $1 AND user_id = $2`, id, userID, done)
	if err != nil {
		return translate("event repository: set done", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("event repository: set done", errNoRows)
	}
	return nil
}

const eventSelect = `
	SELECT e.id, e.user_id, p.display_name, e.title, e.event_date::text,
	       coalesce(to_char(e.start_time, 'HH24:MI'), ''), coalesce(to_char(e.end_time, 'HH24:MI'), ''),
	       e.place, e.note, e.done,
	       CASE WHEN e.user_id = $1 THEN 'mine' WHEN s.user_id IS NOT NULL THEN 'shared' ELSE 'friend' END,
	       coalesce(s.status, '')
	  FROM day.events e
	  JOIN day.profiles p ON p.id = e.user_id
	  LEFT JOIN day.event_shares s ON s.event_id = e.id AND s.user_id = $1`

func scanEvent(row interface{ Scan(...any) error }, e *domain.Event) error {
	return row.Scan(&e.ID, &e.OwnerID, &e.OwnerName, &e.Title, &e.Date, &e.Start, &e.End, &e.Place, &e.Note, &e.Done, &e.Source, &e.RSVP)
}

func (r *EventRepository) Range(ctx context.Context, userID, from, to string) ([]domain.Event, error) {
	rows, err := r.pool.Query(ctx, eventSelect+`
	 WHERE e.event_date BETWEEN $2::date AND $3::date
	   AND ( e.user_id = $1
	      OR (s.user_id IS NOT NULL AND s.status <> 'declined')
	      OR EXISTS (SELECT 1 FROM day.friendships f
	                  WHERE f.status = 'accepted'
	                    AND ((f.requester_id = e.user_id AND f.addressee_id = $1 AND f.requester_shares_calendar)
	                      OR (f.addressee_id = e.user_id AND f.requester_id = $1 AND f.addressee_shares_calendar))) )
	 ORDER BY e.event_date, e.start_time NULLS FIRST, e.created_at`, userID, from, to)
	if err != nil {
		return nil, translate("event repository: range", err)
	}
	defer rows.Close()
	out := []domain.Event{}
	idx := map[string]int{}
	for rows.Next() {
		var e domain.Event
		if err := scanEvent(rows, &e); err != nil {
			return nil, translate("event repository: scan", err)
		}
		idx[e.ID] = len(out)
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, translate("event repository: rows", err)
	}

	// 내 일정에 초대한 사람들
	grows, err := r.pool.Query(ctx, `
		SELECT s.event_id, s.user_id, p.display_name, s.status
		  FROM day.event_shares s
		  JOIN day.events e ON e.id = s.event_id
		  JOIN day.profiles p ON p.id = s.user_id
		 WHERE e.user_id = $1 AND e.event_date BETWEEN $2::date AND $3::date
		 ORDER BY s.created_at`, userID, from, to)
	if err != nil {
		return nil, translate("event repository: guests", err)
	}
	defer grows.Close()
	for grows.Next() {
		var eventID string
		var g domain.Guest
		if err := grows.Scan(&eventID, &g.UserID, &g.Name, &g.Status); err != nil {
			return nil, translate("event repository: scan guest", err)
		}
		if i, ok := idx[eventID]; ok {
			out[i].Guests = append(out[i].Guests, g)
		}
	}
	return out, translate("event repository: guest rows", grows.Err())
}

func (r *EventRepository) Invite(ctx context.Context, ownerID, eventID, friendID string) error {
	const q = `
		INSERT INTO day.event_shares (event_id, user_id)
		SELECT e.id, $3 FROM day.events e WHERE e.id = $2 AND e.user_id = $1
		ON CONFLICT (event_id, user_id) DO UPDATE SET status = day.event_shares.status`
	tag, err := r.pool.Exec(ctx, q, ownerID, eventID, friendID)
	if err != nil {
		return translate("event repository: invite", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("event repository: invite", errNoRows)
	}
	return nil
}

func (r *EventRepository) Uninvite(ctx context.Context, ownerID, eventID, friendID string) error {
	const q = `
		DELETE FROM day.event_shares s USING day.events e
		 WHERE s.event_id = e.id AND e.id = $2 AND e.user_id = $1 AND s.user_id = $3`
	tag, err := r.pool.Exec(ctx, q, ownerID, eventID, friendID)
	if err != nil {
		return translate("event repository: uninvite", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("event repository: uninvite", errNoRows)
	}
	return nil
}

func (r *EventRepository) Respond(ctx context.Context, userID, eventID, status string) error {
	tag, err := r.pool.Exec(ctx, `UPDATE day.event_shares SET status = $3 WHERE event_id = $2 AND user_id = $1`, userID, eventID, status)
	if err != nil {
		return translate("event repository: respond", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("event repository: respond", errNoRows)
	}
	return nil
}

func (r *EventRepository) Invitations(ctx context.Context, userID string) ([]domain.Event, error) {
	rows, err := r.pool.Query(ctx, eventSelect+`
	 WHERE s.user_id = $1 AND s.status = 'invited' AND e.event_date >= current_date - 1
	 ORDER BY e.event_date, e.start_time NULLS FIRST`, userID)
	if err != nil {
		return nil, translate("event repository: invitations", err)
	}
	defer rows.Close()
	out := []domain.Event{}
	for rows.Next() {
		var e domain.Event
		if err := scanEvent(rows, &e); err != nil {
			return nil, translate("event repository: scan", err)
		}
		out = append(out, e)
	}
	return out, translate("event repository: rows", rows.Err())
}
