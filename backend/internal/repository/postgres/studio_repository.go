package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rasz60/daypad/backend/internal/domain"
)

// StudioRepository 는 studio 스키마를 다룬다. 사용자 데이터 조회는 모두 user_id 조건을 건다.
type StudioRepository struct{ pool *pgxpool.Pool }

func NewStudioRepository(pool *pgxpool.Pool) *StudioRepository { return &StudioRepository{pool: pool} }

var _ domain.StudioRepository = (*StudioRepository)(nil)

// ── OAuth state ──

func (r *StudioRepository) SaveState(ctx context.Context, state, userID, provider string) error {
	_, err := r.pool.Exec(ctx, `
		WITH gc AS (DELETE FROM studio.oauth_states WHERE created_at < now() - interval '1 hour')
		INSERT INTO studio.oauth_states (state, user_id, provider) VALUES ($1, $2, $3)`, state, userID, provider)
	return translate("studio: save state", err)
}

func (r *StudioRepository) TakeState(ctx context.Context, state, provider string, maxAge time.Duration) (string, error) {
	var userID string
	err := r.pool.QueryRow(ctx, `
		DELETE FROM studio.oauth_states
		 WHERE state = $1 AND provider = $2 AND created_at > now() - make_interval(secs => $3)
		RETURNING user_id::text`, state, provider, maxAge.Seconds()).Scan(&userID)
	return userID, translate("studio: take state", err)
}

// ── 연결 ──

const connCols = `id::text, user_id::text, provider, external_id, name, thumbnail, status, monetized, last_synced_at, last_error, created_at`

func scanConn(row pgx.Row) (*domain.Connection, error) {
	var c domain.Connection
	err := row.Scan(&c.ID, &c.UserID, &c.Provider, &c.ExternalID, &c.Name, &c.Thumbnail, &c.Status, &c.Monetized, &c.LastSyncedAt, &c.LastError, &c.CreatedAt)
	return &c, err
}

func (r *StudioRepository) UpsertConnection(ctx context.Context, c *domain.Connection, access, refresh string, expiry time.Time, scopes string) (*domain.Connection, error) {
	var exp *time.Time
	if !expiry.IsZero() {
		exp = &expiry
	}
	row := r.pool.QueryRow(ctx, `
		INSERT INTO studio.connections (user_id, provider, external_id, name, thumbnail, access_token_enc, refresh_token_enc, token_expires_at, scopes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (user_id, provider, external_id) DO UPDATE SET
		    name = excluded.name, thumbnail = excluded.thumbnail,
		    access_token_enc = excluded.access_token_enc,
		    refresh_token_enc = CASE WHEN excluded.refresh_token_enc = '' THEN studio.connections.refresh_token_enc ELSE excluded.refresh_token_enc END,
		    token_expires_at = excluded.token_expires_at, scopes = excluded.scopes,
		    status = 'ok', last_error = '', updated_at = now()
		RETURNING `+connCols, c.UserID, c.Provider, c.ExternalID, c.Name, c.Thumbnail, access, refresh, exp, scopes)
	out, err := scanConn(row)
	if err != nil {
		return nil, translate("studio: upsert connection", err)
	}
	return out, nil
}

func (r *StudioRepository) listConns(ctx context.Context, q string, args ...any) ([]domain.Connection, error) {
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, translate("studio: list connections", err)
	}
	defer rows.Close()
	var out []domain.Connection
	for rows.Next() {
		c, err := scanConn(rows)
		if err != nil {
			return nil, translate("studio: scan connection", err)
		}
		out = append(out, *c)
	}
	return out, translate("studio: list connections", rows.Err())
}

func (r *StudioRepository) ListConnections(ctx context.Context, userID string) ([]domain.Connection, error) {
	return r.listConns(ctx, `SELECT `+connCols+` FROM studio.connections WHERE user_id = $1 ORDER BY provider, created_at`, userID)
}

func (r *StudioRepository) AllConnections(ctx context.Context) ([]domain.Connection, error) {
	return r.listConns(ctx, `SELECT `+connCols+` FROM studio.connections WHERE status <> 'reauth' ORDER BY created_at`)
}

func (r *StudioRepository) GetConnection(ctx context.Context, userID, id string) (*domain.Connection, error) {
	c, err := scanConn(r.pool.QueryRow(ctx, `SELECT `+connCols+` FROM studio.connections WHERE id = $1 AND user_id = $2`, id, userID))
	if err != nil {
		return nil, translate("studio: get connection", err)
	}
	return c, nil
}

func (r *StudioRepository) LoadToken(ctx context.Context, id string) (string, string, time.Time, string, error) {
	var access, refresh, scopes string
	var exp *time.Time
	err := r.pool.QueryRow(ctx, `SELECT access_token_enc, refresh_token_enc, token_expires_at, scopes FROM studio.connections WHERE id = $1`, id).
		Scan(&access, &refresh, &exp, &scopes)
	var e time.Time
	if exp != nil {
		e = *exp
	}
	return access, refresh, e, scopes, translate("studio: load token", err)
}

func (r *StudioRepository) SaveToken(ctx context.Context, id, access, refresh string, expiry time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE studio.connections SET access_token_enc = $2,
		       refresh_token_enc = CASE WHEN $3 = '' THEN refresh_token_enc ELSE $3 END,
		       token_expires_at = $4, updated_at = now()
		 WHERE id = $1`, id, access, refresh, expiry)
	return translate("studio: save token", err)
}

func (r *StudioRepository) MarkSynced(ctx context.Context, id, status, lastError string, monetized bool, at time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE studio.connections SET status = $2, last_error = $3, monetized = $4,
		       last_synced_at = CASE WHEN $2 = 'ok' THEN $5 ELSE last_synced_at END, updated_at = now()
		 WHERE id = $1`, id, status, lastError, monetized, at)
	return translate("studio: mark synced", err)
}

func (r *StudioRepository) DeleteConnection(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM studio.connections WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		return translate("studio: delete connection", err)
	}
	if tag.RowsAffected() == 0 {
		return translate("studio: delete connection", errNoRows)
	}
	return nil
}

// ── 지표 ──

func (r *StudioRepository) UpsertDaily(ctx context.Context, connectionID string, rows []domain.DailyMetric) error {
	if len(rows) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, m := range rows {
		batch.Queue(`
			INSERT INTO studio.daily_metrics (connection_id, date, metric, value) VALUES ($1, $2::date, $3, $4)
			ON CONFLICT (connection_id, date, metric) DO UPDATE SET value = excluded.value`, connectionID, m.Date, m.Metric, m.Value)
	}
	return translate("studio: upsert daily", r.pool.SendBatch(ctx, batch).Close())
}

func (r *StudioRepository) Daily(ctx context.Context, connectionID, from, to string) ([]domain.DailyMetric, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT to_char(date, 'YYYY-MM-DD'), metric, value FROM studio.daily_metrics
		 WHERE connection_id = $1 AND date BETWEEN $2::date AND $3::date ORDER BY date, metric`, connectionID, from, to)
	if err != nil {
		return nil, translate("studio: daily", err)
	}
	defer rows.Close()
	var out []domain.DailyMetric
	for rows.Next() {
		var m domain.DailyMetric
		if err := rows.Scan(&m.Date, &m.Metric, &m.Value); err != nil {
			return nil, translate("studio: daily scan", err)
		}
		out = append(out, m)
	}
	return out, translate("studio: daily", rows.Err())
}

func (r *StudioRepository) LatestDailyDate(ctx context.Context, connectionID string) (string, error) {
	var d *string
	err := r.pool.QueryRow(ctx, `SELECT to_char(max(date), 'YYYY-MM-DD') FROM studio.daily_metrics WHERE connection_id = $1`, connectionID).Scan(&d)
	if err != nil || d == nil {
		return "", translate("studio: latest daily", err)
	}
	return *d, nil
}

func (r *StudioRepository) ReplaceContents(ctx context.Context, connectionID, snapshotDate string, rows []domain.Content) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM studio.content_metrics WHERE connection_id = $1`, connectionID); err != nil {
			return translate("studio: clear contents", err)
		}
		for _, c := range rows {
			m, _ := json.Marshal(c.Metrics)
			if _, err := tx.Exec(ctx, `
				INSERT INTO studio.content_metrics (connection_id, content_id, title, url, published_at, snapshot_date, metrics)
				VALUES ($1, $2, $3, $4, $5, $6::date, $7)
				ON CONFLICT (connection_id, content_id) DO NOTHING`,
				connectionID, c.ContentID, c.Title, c.URL, c.PublishedAt, snapshotDate, m); err != nil {
				return translate("studio: insert content", err)
			}
		}
		return nil
	})
}

func (r *StudioRepository) Contents(ctx context.Context, connectionID string) ([]domain.Content, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT content_id, title, url, published_at, metrics FROM studio.content_metrics
		 WHERE connection_id = $1 ORDER BY (metrics->>'views')::double precision DESC NULLS LAST, published_at DESC`, connectionID)
	if err != nil {
		return nil, translate("studio: contents", err)
	}
	defer rows.Close()
	var out []domain.Content
	for rows.Next() {
		var c domain.Content
		var m []byte
		if err := rows.Scan(&c.ContentID, &c.Title, &c.URL, &c.PublishedAt, &m); err != nil {
			return nil, translate("studio: contents scan", err)
		}
		_ = json.Unmarshal(m, &c.Metrics)
		out = append(out, c)
	}
	return out, translate("studio: contents", rows.Err())
}

func (r *StudioRepository) SaveGoal(ctx context.Context, connectionID string, g *domain.Goal) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO studio.channel_goals (connection_id, snapshot_date, subscribers, watch_hours_12m, shorts_views_90d, followers)
		VALUES ($1, $2::date, $3, $4, $5, $6)
		ON CONFLICT (connection_id, snapshot_date) DO UPDATE SET
		    subscribers = excluded.subscribers, watch_hours_12m = excluded.watch_hours_12m,
		    shorts_views_90d = excluded.shorts_views_90d, followers = excluded.followers`,
		connectionID, g.SnapshotDate, g.Subscribers, g.WatchHours12m, g.ShortsViews90d, g.Followers)
	return translate("studio: save goal", err)
}

func (r *StudioRepository) LatestGoal(ctx context.Context, connectionID string) (*domain.Goal, error) {
	var g domain.Goal
	err := r.pool.QueryRow(ctx, `
		SELECT to_char(snapshot_date, 'YYYY-MM-DD'), subscribers, watch_hours_12m, shorts_views_90d, followers
		  FROM studio.channel_goals WHERE connection_id = $1 ORDER BY snapshot_date DESC LIMIT 1`, connectionID).
		Scan(&g.SnapshotDate, &g.Subscribers, &g.WatchHours12m, &g.ShortsViews90d, &g.Followers)
	if err != nil {
		return nil, translate("studio: latest goal", err)
	}
	return &g, nil
}

// ── 앱인토스 ──

const tossCols = `a.id::text, a.user_id::text, a.name, a.key_hint, a.created_at, a.rotated_at,
	(SELECT max(ts) FROM studio.toss_events e WHERE e.app_id = a.id)`

func scanToss(row pgx.Row) (*domain.TossApp, error) {
	var t domain.TossApp
	err := row.Scan(&t.ID, &t.UserID, &t.Name, &t.KeyHint, &t.CreatedAt, &t.RotatedAt, &t.LastEvent)
	return &t, err
}

func (r *StudioRepository) CreateTossApp(ctx context.Context, userID, name, keyHash, keyHint string) (*domain.TossApp, error) {
	var id string
	if err := r.pool.QueryRow(ctx, `INSERT INTO studio.toss_apps (user_id, name, ingest_key_hash, key_hint) VALUES ($1, $2, $3, $4) RETURNING id::text`,
		userID, name, keyHash, keyHint).Scan(&id); err != nil {
		return nil, translate("studio: create toss app", err)
	}
	return r.GetTossApp(ctx, userID, id)
}

func (r *StudioRepository) ListTossApps(ctx context.Context, userID string) ([]domain.TossApp, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+tossCols+` FROM studio.toss_apps a WHERE a.user_id = $1 ORDER BY a.created_at`, userID)
	if err != nil {
		return nil, translate("studio: list toss apps", err)
	}
	defer rows.Close()
	var out []domain.TossApp
	for rows.Next() {
		t, err := scanToss(rows)
		if err != nil {
			return nil, translate("studio: scan toss app", err)
		}
		out = append(out, *t)
	}
	return out, translate("studio: list toss apps", rows.Err())
}

func (r *StudioRepository) GetTossApp(ctx context.Context, userID, id string) (*domain.TossApp, error) {
	t, err := scanToss(r.pool.QueryRow(ctx, `SELECT `+tossCols+` FROM studio.toss_apps a WHERE a.id = $1 AND a.user_id = $2`, id, userID))
	if err != nil {
		return nil, translate("studio: get toss app", err)
	}
	return t, nil
}

func (r *StudioRepository) exec1(ctx context.Context, op, q string, args ...any) error {
	tag, err := r.pool.Exec(ctx, q, args...)
	if err != nil {
		return translate(op, err)
	}
	if tag.RowsAffected() == 0 {
		return translate(op, errNoRows)
	}
	return nil
}

func (r *StudioRepository) RenameTossApp(ctx context.Context, userID, id, name string) error {
	return r.exec1(ctx, "studio: rename toss app", `UPDATE studio.toss_apps SET name = $3 WHERE id = $1 AND user_id = $2`, id, userID, name)
}

func (r *StudioRepository) RotateTossKey(ctx context.Context, userID, id, keyHash, keyHint string) error {
	return r.exec1(ctx, "studio: rotate toss key",
		`UPDATE studio.toss_apps SET ingest_key_hash = $3, key_hint = $4, rotated_at = now() WHERE id = $1 AND user_id = $2`, id, userID, keyHash, keyHint)
}

func (r *StudioRepository) DeleteTossApp(ctx context.Context, userID, id string) error {
	return r.exec1(ctx, "studio: delete toss app", `DELETE FROM studio.toss_apps WHERE id = $1 AND user_id = $2`, id, userID)
}

func (r *StudioRepository) TossAppByKey(ctx context.Context, keyHash string) (string, error) {
	var id string
	err := r.pool.QueryRow(ctx, `SELECT id::text FROM studio.toss_apps WHERE ingest_key_hash = $1`, keyHash).Scan(&id)
	return id, translate("studio: toss app by key", err)
}

func (r *StudioRepository) InsertTossEvents(ctx context.Context, appID string, events []domain.TossEvent) error {
	rows := make([][]any, len(events))
	for i, e := range events {
		var props []byte
		if len(e.Props) > 0 {
			props, _ = json.Marshal(e.Props)
		}
		amount := 0.0
		if v, ok := e.Props["amount"].(float64); ok && e.Name == domain.EventPurchaseComplete {
			amount = v
		}
		rows[i] = []any{appID, time.UnixMilli(e.TS), e.Name, e.AnonID, amount, props}
	}
	_, err := r.pool.CopyFrom(ctx, pgx.Identifier{"studio", "toss_events"},
		[]string{"app_id", "ts", "name", "anon_id", "amount", "props"}, pgx.CopyFromRows(rows))
	return translate("studio: insert toss events", err)
}

// kstDay 는 이벤트 시각을 한국 날짜로 자른다.
const kstDay = `(ts AT TIME ZONE 'Asia/Seoul')::date`

func (r *StudioRepository) TossDaily(ctx context.Context, appID, from, to string) ([]domain.TossDay, error) {
	// 원본이 남아 있는 날은 원본에서, 지워진 날은 집계 테이블에서 읽는다
	rows, err := r.pool.Query(ctx, `
		WITH live AS (
		    SELECT `+kstDay+` AS date, name, count(*) AS events, count(DISTINCT anon_id) AS users, sum(amount) AS amount
		      FROM studio.toss_events
		     WHERE app_id = $1 AND `+kstDay+` BETWEEN $2::date AND $3::date
		     GROUP BY 1, 2)
		SELECT to_char(date, 'YYYY-MM-DD'), name, events, users, amount FROM live
		UNION ALL
		SELECT to_char(d.date, 'YYYY-MM-DD'), d.name, d.events, d.users, d.amount FROM studio.toss_daily d
		 WHERE d.app_id = $1 AND d.date BETWEEN $2::date AND $3::date
		   AND NOT EXISTS (SELECT 1 FROM live l WHERE l.date = d.date AND l.name = d.name)
		ORDER BY 1, 2`, appID, from, to)
	if err != nil {
		return nil, translate("studio: toss daily", err)
	}
	defer rows.Close()
	var out []domain.TossDay
	for rows.Next() {
		var d domain.TossDay
		if err := rows.Scan(&d.Date, &d.Name, &d.Events, &d.Users, &d.Amount); err != nil {
			return nil, translate("studio: toss daily scan", err)
		}
		out = append(out, d)
	}
	return out, translate("studio: toss daily", rows.Err())
}

func (r *StudioRepository) TossTotals(ctx context.Context, appID, from, to string) (*domain.TossTotals, error) {
	t := &domain.TossTotals{Events: map[string]int64{}}
	if err := r.pool.QueryRow(ctx, `
		SELECT count(DISTINCT anon_id), coalesce(sum(amount), 0) FROM studio.toss_events
		 WHERE app_id = $1 AND `+kstDay+` BETWEEN $2::date AND $3::date`, appID, from, to).Scan(&t.Users, &t.Amount); err != nil {
		return nil, translate("studio: toss totals", err)
	}
	rows, err := r.pool.Query(ctx, `
		SELECT name, count(*) FROM studio.toss_events
		 WHERE app_id = $1 AND `+kstDay+` BETWEEN $2::date AND $3::date GROUP BY name`, appID, from, to)
	if err != nil {
		return nil, translate("studio: toss totals", err)
	}
	defer rows.Close()
	for rows.Next() {
		var n string
		var c int64
		if err := rows.Scan(&n, &c); err != nil {
			return nil, translate("studio: toss totals scan", err)
		}
		t.Events[n] = c
	}
	return t, translate("studio: toss totals", rows.Err())
}

// RollupAndPruneToss 는 어제까지의 원본을 일별 집계로 옮기고, keepDays 보다 오래된 원본을 지운다.
func (r *StudioRepository) RollupAndPruneToss(ctx context.Context, keepDays int) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			INSERT INTO studio.toss_daily (app_id, date, name, events, users, amount)
			SELECT app_id, `+kstDay+`, name, count(*), count(DISTINCT anon_id), sum(amount)
			  FROM studio.toss_events
			 WHERE `+kstDay+` < (now() AT TIME ZONE 'Asia/Seoul')::date
			 GROUP BY 1, 2, 3
			ON CONFLICT (app_id, date, name) DO UPDATE SET events = excluded.events, users = excluded.users, amount = excluded.amount`); err != nil {
			return translate("studio: toss rollup", err)
		}
		_, err := tx.Exec(ctx, `DELETE FROM studio.toss_events WHERE ts < now() - make_interval(days => $1)`, keepDays)
		return translate("studio: toss prune", err)
	})
}
