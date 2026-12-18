-- 0002_studio_schema.sql — 스튜디오(studio) 스키마. Supabase SQL Editor 에서 한 번 실행한다.
-- 마이데이(day) 스키마는 지우지 않는다 (P-0006: 데이터 보존). 필요 없어지면 따로 DROP SCHEMA day CASCADE.
-- 브라우저 키(anon/authenticated)로는 접근을 막고 Go 백엔드(postgres 역할)만 접근한다.
BEGIN;

CREATE SCHEMA IF NOT EXISTS studio;
REVOKE ALL ON SCHEMA studio FROM anon, authenticated;

-- OAuth 시작 ~ 콜백 사이의 state (CSRF 방지). 10분 지나면 쓸 수 없다
CREATE TABLE IF NOT EXISTS studio.oauth_states (
    state      text PRIMARY KEY,
    user_id    uuid NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    provider   text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- 사용자가 연결한 채널 계정. 토큰은 서버의 TOKEN_ENC_KEY 로 암호화한 값만 둔다
CREATE TABLE IF NOT EXISTS studio.connections (
    id                uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           uuid NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    provider          text NOT NULL CHECK (provider IN ('youtube', 'instagram')),
    external_id       text NOT NULL,
    name              text NOT NULL DEFAULT '',
    thumbnail         text NOT NULL DEFAULT '',
    access_token_enc  text NOT NULL,
    refresh_token_enc text NOT NULL DEFAULT '',
    token_expires_at  timestamptz,
    scopes            text NOT NULL DEFAULT '',
    status            text NOT NULL DEFAULT 'ok' CHECK (status IN ('ok', 'reauth', 'error')),
    monetized         boolean NOT NULL DEFAULT false,
    last_synced_at    timestamptz,
    last_error        text NOT NULL DEFAULT '',
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, provider, external_id)
);

-- 일별 지표 (연결 · 날짜 · 지표 이름당 1행)
CREATE TABLE IF NOT EXISTS studio.daily_metrics (
    connection_id uuid NOT NULL REFERENCES studio.connections(id) ON DELETE CASCADE,
    date          date NOT NULL,
    metric        text NOT NULL,
    value         double precision NOT NULL,
    PRIMARY KEY (connection_id, date, metric)
);

-- 영상 · 게시물별 지표 (마지막 수집 스냅숏만 둔다)
CREATE TABLE IF NOT EXISTS studio.content_metrics (
    connection_id uuid NOT NULL REFERENCES studio.connections(id) ON DELETE CASCADE,
    content_id    text NOT NULL,
    title         text NOT NULL DEFAULT '',
    url           text NOT NULL DEFAULT '',
    published_at  timestamptz,
    snapshot_date date NOT NULL,
    metrics       jsonb NOT NULL DEFAULT '{}',
    PRIMARY KEY (connection_id, content_id)
);

-- YouTube 파트너 조건 · Instagram 팔로워 스냅숏 (날짜별)
CREATE TABLE IF NOT EXISTS studio.channel_goals (
    connection_id    uuid NOT NULL REFERENCES studio.connections(id) ON DELETE CASCADE,
    snapshot_date    date NOT NULL,
    subscribers      double precision,
    watch_hours_12m  double precision,
    shorts_views_90d double precision,
    followers        double precision,
    PRIMARY KEY (connection_id, snapshot_date)
);

-- 앱인토스 미니앱. 수집 키는 sha256 해시만 둔다
CREATE TABLE IF NOT EXISTS studio.toss_apps (
    id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         uuid NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    name            text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 40),
    ingest_key_hash text NOT NULL UNIQUE,
    key_hint        text NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    rotated_at      timestamptz
);

-- 미니앱 원본 이벤트 (90일 보관, 매일 집계 후 오래된 것 삭제)
CREATE TABLE IF NOT EXISTS studio.toss_events (
    app_id  uuid NOT NULL REFERENCES studio.toss_apps(id) ON DELETE CASCADE,
    ts      timestamptz NOT NULL,
    name    text NOT NULL,
    anon_id text NOT NULL,
    amount  double precision NOT NULL DEFAULT 0,
    props   jsonb
);
CREATE INDEX IF NOT EXISTS toss_events_app_ts ON studio.toss_events (app_id, ts);

-- 미니앱 일별 집계 (원본을 지운 뒤에도 남는 기록)
CREATE TABLE IF NOT EXISTS studio.toss_daily (
    app_id uuid NOT NULL REFERENCES studio.toss_apps(id) ON DELETE CASCADE,
    date   date NOT NULL,
    name   text NOT NULL,
    events bigint NOT NULL,
    users  bigint NOT NULL,
    amount double precision NOT NULL DEFAULT 0,
    PRIMARY KEY (app_id, date, name)
);

REVOKE ALL ON ALL TABLES IN SCHEMA studio FROM anon, authenticated;

COMMIT;
