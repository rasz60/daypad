# 마이데이

ae:p 포털(`https://ae2p.duckdns.org`)의 **개인 다이어리** 앱입니다. 하루하루 일기를 쓰고, 캘린더로 일정을 관리하고, 친구와 일정을 나눕니다.
웹은 포털 아래 `/day/` 에서 돌아갑니다. 낮에는 맑은 숲, 밤(다크 모드)에는 별이 뜬 숲으로 보이는 도트 모닥불 캠프 테마입니다.

## 기능

- **오늘**: 오늘의 일과(일정)를 체크하고, 모닥불 일지(한 줄 일기)를 남깁니다. 도착한 초대와 1년 전 오늘도 보여 줍니다.
- **캘린더**: 월 지도에서 날짜를 눌러 일정을 붙입니다. 일지를 쓴 날은 모닥불, 일정이 있는 날은 텐트로 표시됩니다.
- **일기**: 하루에 한 편. 제목 · 본문 · 기분(불꽃 크기)으로 남기고, 최근 1년 목록에서 눌러 고치거나 지웁니다. 일기는 나만 볼 수 있습니다.
- **공유**: 이메일로 친구를 신청하고 수락하면 친구가 됩니다. 일정을 한 건씩 친구에게 초대하거나, 친구별로 내 캘린더를 공개할 수 있습니다. 받은 초대에는 참석 · 불참으로 답합니다.
- **나**: 친구에게 보이는 이름을 바꾸고 로그아웃합니다.

## 포털 안에서의 구조

```
https://ae2p.duckdns.org/day/*      Caddy ─── app/dist            Expo 웹 빌드 (baseUrl /day, SPA)
https://ae2p.duckdns.org/api/day/*  Caddy ─── 127.0.0.1:8093      Go API (pm2: day-api)
                                                │
                  공용 Supabase ─ auth.users ───┤ 로그인 토큰 검증 (JWKS 공개키)
                               └─ day.*  ───────┘ 풀러로 직접 SQL (postgres 역할)
```

- 로그인은 포털이 합니다. 웹은 포털과 같은 도메인이라 포털의 Supabase 세션을 그대로 쓰고, 없으면 `/login?next=/day/` 로 보냅니다.
- Go 백엔드는 Supabase access token 을 검증만 합니다. 처음 들어온 사용자는 `day.profiles` 행을 자동으로 만듭니다.
- DB 는 공용 Supabase 의 `day` 스키마입니다. 브라우저 키로는 읽을 수 없고 백엔드만 접근합니다.

## 기술

| 레이어 | 선택 |
|---|---|
| Frontend | Expo SDK 54 (React Native + React Native Web) + TypeScript, expo-router, react-native-svg(도트 그림) |
| Backend | Go + 표준 `net/http`, pgx/v5 raw SQL |
| Auth | Supabase Auth (ae:p 포털). 백엔드는 JWKS 로 JWT 검증 |
| DB | 공용 Supabase Postgres `day` 스키마 ([backend/migrations](backend/migrations)) |

## 개발

```bash
cp .env.example .env          # SUPABASE_URL, DATABASE_URL(풀러)
cp app/.env.example app/.env  # EXPO_PUBLIC_SUPABASE_*, EXPO_PUBLIC_API_BASE_URL=http://localhost:8093

# DB: Supabase SQL Editor 에서 backend/migrations/0001_day_schema.sql 을 한 번 실행

# 터미널 1 — 백엔드 (환경변수는 셸에 export 한 뒤)
cd backend && go run ./cmd/api

# 터미널 2 — 앱
cd app && npm install && npm run web
```

테스트: `cd backend && go vet ./... && go test ./...` · `cd app && npm run typecheck`

## 배포

`main` 에 push 하면 GitHub Actions 가 검사 → 빌드(Go amd64·arm64 + Expo 웹) → Oracle 서버로 전송 → pm2(`day-api`) 교체를 합니다.
필요한 Secrets · Variables 는 [.github/workflows/deploy.yml](.github/workflows/deploy.yml) 머리말을 따릅니다.
서버 최초 설정(저장소 clone · `.env` · `pm2 start` · authorized_keys `command=`)은 운동기록과 같은 방식입니다.
