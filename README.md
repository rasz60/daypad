# 스튜디오

ae:p 포털(`https://ae2p.duckdns.org`)의 **채널 · 미니앱 수익 현황** 앱입니다. YouTube 채널, Instagram 계정, 앱인토스 미니앱의 숫자를 한 화면에 모아, 수익 창출에 중요한 지표를 중심으로 보여 줍니다.
웹은 포털 아래 `/studio/` 에서 돌아갑니다. 채널마다 모니터 한 대를 두는 '방송 조정실' 도트 테마이고, 낮 · 밤(다크 모드)을 따릅니다.

## 기능

- **한눈에**: 연결한 채널 · 미니앱마다 모니터 한 대씩 보여 줍니다. 7 · 28 · 90일 기간을 고르고, 지난 같은 기간과 비교합니다.
  - YouTube (파트너 가입 전): 광고 수익 조건(구독자 1,000명, 12개월 시청 4,000시간 또는 90일 Shorts 1,000만 회) 진행률과 지금 속도로 계산한 달성 예상
  - YouTube (파트너 가입 후): 예상 수익, RPM, CPM
  - Instagram: 참여율((좋아요 + 댓글 + 저장 + 공유) ÷ 도달), 팔로워 순증
  - 앱인토스: 광고 노출, 보상형 광고 완료, 결제 건수 · 금액, 고유 사용자
  - 아래에 일별 추이 차트와 최근 올린 콘텐츠 목록이 있습니다.
- **채널**: 채널별 일별 추이(지표 바꾸기, 표로 보기)와 영상 · 게시물별 성과를 봅니다.
- **앱인토스**: 미니앱별 일별 광고 노출, 많이 일어난 이벤트, 미니앱에 붙일 코드를 봅니다.
- **연결**: YouTube 채널 · Instagram 계정을 연결하거나 해제하고, 앱인토스 미니앱을 등록해 수집 키를 받습니다.

숫자는 매일 아침 자동으로 받아 오고, '지금 새로고침'으로 바로 받을 수도 있습니다. 공급자가 주지 않아 직접 계산한 값에는 '계산값', 추정한 값에는 '추정치'를 붙입니다.
앱인토스는 콘솔 통계 API가 없어서, 미니앱이 보낸 이벤트로 셉니다. 실제 정산 금액은 앱인토스 콘솔에서 확인합니다.

## 포털 안에서의 구조

```
https://ae2p.duckdns.org/studio/*      Caddy ─── app/dist            Expo 웹 빌드 (baseUrl /studio, SPA)
https://ae2p.duckdns.org/api/studio/*  Caddy ─── 127.0.0.1:8093      Go API (pm2: day-api)
                                                   │  ├─ YouTube Data · Analytics API (사용자별 OAuth)
                                                   │  ├─ Instagram API with Instagram Login (사용자별 OAuth)
                                                   │  └─ /ingest/{키} ◀── 앱인토스 미니앱 이벤트
                  공용 Supabase ─ auth.users ──────┤ 로그인 토큰 검증 (JWKS 공개키)
                               └─ studio.* ────────┘ 풀러로 직접 SQL (postgres 역할)
```

- 로그인은 포털이 합니다. 웹은 포털과 같은 도메인이라 포털의 Supabase 세션을 그대로 쓰고, 없으면 `/login?next=/studio/` 로 보냅니다.
- 채널 연결은 사용자마다 따로 합니다. ae:p 로그인과 별개로 Google · Instagram 동의 화면을 한 번 거치고, 받은 토큰은 서버 키로 암호화해 저장합니다.
- DB 는 공용 Supabase 의 `studio` 스키마입니다. 브라우저 키로는 읽을 수 없고 백엔드만 접근합니다.
- 예전 마이데이 주소(`/day/`)는 `/studio/` 로 넘어갑니다. 마이데이 데이터(`day` 스키마)는 지우지 않았습니다.

## 기술

| 레이어 | 선택 |
|---|---|
| Frontend | Expo SDK 54 (React Native + React Native Web) + TypeScript, expo-router, react-native-svg(도트 그림 · 차트) |
| Backend | Go + 표준 `net/http`, pgx/v5 raw SQL (OAuth 도 표준 라이브러리로 처리) |
| Auth | Supabase Auth (ae:p 포털). 백엔드는 JWKS 로 JWT 검증 |
| DB | 공용 Supabase Postgres `studio` 스키마 ([backend/migrations](backend/migrations)) |

## 개발

```bash
cp .env.example .env          # SUPABASE_URL, DATABASE_URL(풀러), TOKEN_ENC_KEY, (선택) GOOGLE_* · IG_*
cp app/.env.example app/.env  # EXPO_PUBLIC_SUPABASE_*, EXPO_PUBLIC_API_BASE_URL=http://localhost:8093

# DB: Supabase SQL Editor 에서 backend/migrations/0002_studio_schema.sql 을 한 번 실행

# 터미널 1 — 백엔드 (환경변수는 셸에 export 한 뒤)
cd backend && go run ./cmd/api

# 터미널 2 — 앱
cd app && npm install && npm run web
```

테스트: `cd backend && go vet ./... && go test ./...` · `cd app && npm run typecheck`
저장소(SQL) 테스트는 DB 가 있을 때만 돕니다: `STUDIO_TEST_DATABASE_URL=postgres://… go test ./internal/repository/postgres/`

### 채널 연결 준비 (한 번만)

- **YouTube**: Google Cloud 프로젝트에서 YouTube Data API v3 · YouTube Analytics API 를 켜고, OAuth 동의 화면에 `youtube.readonly` · `yt-analytics.readonly` · `yt-analytics-monetary.readonly` 범위를 추가합니다. 웹 클라이언트의 승인된 리디렉션 URI 에 `<PUBLIC_BASE_URL>/api/studio/api/v1/connect/youtube/callback` 을 넣습니다. 앱 인증 전에는 '확인되지 않은 앱' 경고가 뜹니다.
- **Instagram**: Meta 개발자 앱에 'Instagram API with Instagram Login' 을 추가하고 `instagram_business_basic` · `instagram_business_manage_insights` 권한, 리디렉션 URI `<PUBLIC_BASE_URL>/api/studio/api/v1/connect/instagram/callback` 을 넣습니다. 앱 검수 전에는 앱에 역할(테스터 등)로 등록한 계정만 연결됩니다.
- 키를 넣지 않은 공급자는 연결 버튼이 꺼진 채로 보입니다.

## 배포

`main` 에 push 하면 GitHub Actions 가 검사 → 빌드(Go amd64·arm64 + Expo 웹) → Oracle 서버로 전송 → pm2(`day-api`) 교체를 합니다.
필요한 Secrets · Variables 는 [.github/workflows/deploy.yml](.github/workflows/deploy.yml) 머리말을 따릅니다.
서버 `.env` 에 `TOKEN_ENC_KEY`(`openssl rand -base64 32`)를 먼저 넣어야 서버가 뜹니다. 이 키를 바꾸면 저장된 연결을 모두 다시 연결해야 합니다.
