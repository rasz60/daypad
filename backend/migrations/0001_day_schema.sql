-- 0001_day_schema.sql — 마이데이(day) 스키마. Supabase SQL Editor 에서 한 번 실행한다.
-- 브라우저 키(anon/authenticated)로는 접근을 막고 Go 백엔드(postgres 역할)만 접근한다.
BEGIN;

CREATE SCHEMA IF NOT EXISTS day;
REVOKE ALL ON SCHEMA day FROM anon, authenticated;

CREATE TABLE IF NOT EXISTS day.profiles (
    id           uuid PRIMARY KEY REFERENCES auth.users(id) ON DELETE CASCADE,
    email        text,
    display_name text NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

-- 일기: 하루에 한 편 (날짜당 1건). 첫 버전은 나만 볼 수 있다
CREATE TABLE IF NOT EXISTS day.entries (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES day.profiles(id) ON DELETE CASCADE,
    entry_date date NOT NULL,
    title      text NOT NULL DEFAULT '',
    body       text NOT NULL DEFAULT '',
    mood       smallint NOT NULL DEFAULT 2 CHECK (mood BETWEEN 1 AND 3), -- 1 잔불, 2 보통, 3 활활
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (user_id, entry_date)
);

CREATE TABLE IF NOT EXISTS day.events (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid NOT NULL REFERENCES day.profiles(id) ON DELETE CASCADE,
    title      text NOT NULL,
    event_date date NOT NULL,
    start_time time,
    end_time   time,
    place      text NOT NULL DEFAULT '',
    note       text NOT NULL DEFAULT '',
    done       boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS events_user_date ON day.events (user_id, event_date);

-- 친구: 신청 → 수락. 한 쌍당 한 행 (신청한 사람 requester, 받은 사람 addressee)
CREATE TABLE IF NOT EXISTS day.friendships (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    requester_id uuid NOT NULL REFERENCES day.profiles(id) ON DELETE CASCADE,
    addressee_id uuid NOT NULL REFERENCES day.profiles(id) ON DELETE CASCADE,
    status       text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted')),
    -- 친구에게 내 일정 전체를 보여 줄지 (각자 자기 방향만 정한다)
    requester_shares_calendar boolean NOT NULL DEFAULT false,
    addressee_shares_calendar boolean NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (requester_id <> addressee_id),
    UNIQUE (requester_id, addressee_id)
);

-- 일정 공유(초대): 한 건씩 친구에게 보낸다
CREATE TABLE IF NOT EXISTS day.event_shares (
    event_id   uuid NOT NULL REFERENCES day.events(id) ON DELETE CASCADE,
    user_id    uuid NOT NULL REFERENCES day.profiles(id) ON DELETE CASCADE,
    status     text NOT NULL DEFAULT 'invited' CHECK (status IN ('invited', 'going', 'declined')),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, user_id)
);

ALTER TABLE day.profiles     ENABLE ROW LEVEL SECURITY;
ALTER TABLE day.entries      ENABLE ROW LEVEL SECURITY;
ALTER TABLE day.events       ENABLE ROW LEVEL SECURITY;
ALTER TABLE day.friendships  ENABLE ROW LEVEL SECURITY;
ALTER TABLE day.event_shares ENABLE ROW LEVEL SECURITY;
-- 정책을 만들지 않으므로 anon/authenticated 는 아무것도 못 읽는다. 백엔드는 postgres 역할이라 RLS 를 우회한다.

COMMIT;
