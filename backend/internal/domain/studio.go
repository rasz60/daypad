package domain

import (
	"context"
	"time"
)

// 공급자(연결할 수 있는 채널 종류)
const (
	ProviderYouTube   = "youtube"
	ProviderInstagram = "instagram"
)

// 연결 상태
const (
	StatusOK     = "ok"     // 정상
	StatusReauth = "reauth" // 토큰 만료 · 권한 철회 → 다시 연결해야 함
	StatusError  = "error"  // 그 밖의 수집 실패 (다음 수집 때 다시 시도)
)

// Connection 은 사용자가 연결한 채널 계정 하나다.
type Connection struct {
	ID           string     `json:"id"`
	UserID       string     `json:"-"`
	Provider     string     `json:"provider"`
	ExternalID   string     `json:"external_id"`
	Name         string     `json:"name"`
	Thumbnail    string     `json:"thumbnail"`
	Status       string     `json:"status"`
	Monetized    bool       `json:"monetized"`
	LastSyncedAt *time.Time `json:"last_synced_at"`
	LastError    string     `json:"last_error"`
	CreatedAt    time.Time  `json:"created_at"`
}

// Token 은 공급자가 준 OAuth 토큰이다. DB 에는 암호화해서 넣는다.
type Token struct {
	Access  string
	Refresh string
	Expiry  time.Time
	Scopes  string
}

// Expired 는 곧(2분 안에) 만료되는지다.
func (t Token) Expired(now time.Time) bool {
	return !t.Expiry.IsZero() && now.Add(2*time.Minute).After(t.Expiry)
}

// DailyMetric 은 하루치 지표 하나다 (예: 2026-12-17 views 1203).
type DailyMetric struct {
	Date   string  `json:"date"` // YYYY-MM-DD
	Metric string  `json:"metric"`
	Value  float64 `json:"value"`
}

// Content 는 영상 · 게시물 하나의 기간 합계 지표다.
type Content struct {
	ContentID   string             `json:"content_id"`
	Title       string             `json:"title"`
	URL         string             `json:"url"`
	PublishedAt *time.Time         `json:"published_at"`
	Metrics     map[string]float64 `json:"metrics"`
}

// Goal 은 YouTube 파트너 프로그램 조건 진행 상황 스냅숏이다. 모르는 값은 nil.
type Goal struct {
	SnapshotDate   string   `json:"snapshot_date"`
	Subscribers    *float64 `json:"subscribers"`
	WatchHours12m  *float64 `json:"watch_hours_12m"`
	ShortsViews90d *float64 `json:"shorts_views_90d"`
	Followers      *float64 `json:"followers"` // Instagram 팔로워 수
}

// SyncResult 는 공급자 한 번 수집 결과다.
type SyncResult struct {
	Daily     []DailyMetric
	Contents  []Content
	Goal      *Goal
	Monetized bool
}

// Profile 은 연결할 때 받아 오는 계정 정보다.
type Profile struct {
	ExternalID string
	Name       string
	Thumbnail  string
}

// TossApp 은 이벤트를 보내는 앱인토스 미니앱이다.
type TossApp struct {
	ID        string     `json:"id"`
	UserID    string     `json:"-"`
	Name      string     `json:"name"`
	KeyHint   string     `json:"key_hint"` // 수집 키 끝 4자리
	CreatedAt time.Time  `json:"created_at"`
	RotatedAt *time.Time `json:"rotated_at"`
	LastEvent *time.Time `json:"last_event_at"`
}

// TossEvent 는 미니앱이 보낸 이벤트 하나다.
type TossEvent struct {
	Name   string         `json:"name"`
	TS     int64          `json:"ts"` // 밀리초
	AnonID string         `json:"anon_id"`
	Props  map[string]any `json:"props,omitempty"`
}

// TossDay 는 미니앱의 하루 · 이벤트 이름별 집계다.
type TossDay struct {
	Date   string  `json:"date"`
	Name   string  `json:"name"`
	Events int64   `json:"events"`
	Users  int64   `json:"users"`
	Amount float64 `json:"amount"`
}

// TossTotals 는 기간 전체 합계다 (사용자 수는 날짜를 넘어 겹치지 않게 센다).
type TossTotals struct {
	Users  int64            `json:"users"`
	Events map[string]int64 `json:"events"`
	Amount float64          `json:"amount"`
}

// 앱인토스 수익 이벤트 이름 약속 (대시보드 수익 칸에 자동 집계)
const (
	EventAdImpression     = "ad_impression"
	EventAdRewardComplete = "ad_reward_complete"
	EventPurchaseComplete = "purchase_complete"
	EventAppOpen          = "app_open"
)

// StudioRepository 는 studio 스키마 저장소다. 모든 조회는 user_id 로 거른다.
type StudioRepository interface {
	// OAuth state (CSRF 방지, 10분)
	SaveState(ctx context.Context, state, userID, provider string) error
	TakeState(ctx context.Context, state, provider string, maxAge time.Duration) (userID string, err error)

	// 연결
	UpsertConnection(ctx context.Context, c *Connection, sealedAccess, sealedRefresh string, expiry time.Time, scopes string) (*Connection, error)
	ListConnections(ctx context.Context, userID string) ([]Connection, error)
	GetConnection(ctx context.Context, userID, id string) (*Connection, error)
	AllConnections(ctx context.Context) ([]Connection, error)
	LoadToken(ctx context.Context, id string) (sealedAccess, sealedRefresh string, expiry time.Time, scopes string, err error)
	SaveToken(ctx context.Context, id, sealedAccess, sealedRefresh string, expiry time.Time) error
	MarkSynced(ctx context.Context, id, status, lastError string, monetized bool, at time.Time) error
	DeleteConnection(ctx context.Context, userID, id string) error

	// 지표
	UpsertDaily(ctx context.Context, connectionID string, rows []DailyMetric) error
	Daily(ctx context.Context, connectionID, from, to string) ([]DailyMetric, error)
	LatestDailyDate(ctx context.Context, connectionID string) (string, error)
	ReplaceContents(ctx context.Context, connectionID, snapshotDate string, rows []Content) error
	Contents(ctx context.Context, connectionID string) ([]Content, error)
	SaveGoal(ctx context.Context, connectionID string, g *Goal) error
	LatestGoal(ctx context.Context, connectionID string) (*Goal, error)

	// 앱인토스
	CreateTossApp(ctx context.Context, userID, name, keyHash, keyHint string) (*TossApp, error)
	ListTossApps(ctx context.Context, userID string) ([]TossApp, error)
	GetTossApp(ctx context.Context, userID, id string) (*TossApp, error)
	RenameTossApp(ctx context.Context, userID, id, name string) error
	RotateTossKey(ctx context.Context, userID, id, keyHash, keyHint string) error
	DeleteTossApp(ctx context.Context, userID, id string) error
	TossAppByKey(ctx context.Context, keyHash string) (appID string, err error)
	InsertTossEvents(ctx context.Context, appID string, events []TossEvent) error
	TossDaily(ctx context.Context, appID, from, to string) ([]TossDay, error)
	TossTotals(ctx context.Context, appID, from, to string) (*TossTotals, error)
	RollupAndPruneToss(ctx context.Context, keepDays int) error
}

// Provider 는 YouTube · Instagram 같은 외부 공급자다.
type Provider interface {
	Name() string
	Enabled() bool
	AuthURL(state, redirectURI string) string
	Exchange(ctx context.Context, code, redirectURI string) (Token, error)
	Refresh(ctx context.Context, t Token) (Token, error)
	Profile(ctx context.Context, t Token) (*Profile, error)
	// Sync 는 from~to(YYYY-MM-DD, 한국 날짜) 일별 지표와 콘텐츠 · 조건 스냅숏을 가져온다.
	Sync(ctx context.Context, t Token, from, to string) (*SyncResult, error)
	Revoke(ctx context.Context, t Token) error
}
