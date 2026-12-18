package config

import (
	"encoding/base64"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port        string
	DatabaseURL string
	AllowOrigin string

	// DBMaxConns 는 풀 크기, DBQueryMode 는 pgx 실행 방식이다.
	// Supabase Supavisor transaction 모드(포트 6543)에서는 prepared statement
	// 캐시를 끄는 "exec" 가 필요하다. 비워 두면 포트로 자동 판단한다.
	DBMaxConns  int32
	DBQueryMode string

	// SupabaseURL 은 로그인 토큰 검증에 쓴다 (https://<ref>.supabase.co). 공개키(JWKS)를 여기서 받는다.
	SupabaseURL string

	// PublicBaseURL 은 브라우저가 보는 주소다 (https://ae2p.duckdns.org). OAuth 콜백 · 연결 후 돌아갈 화면 주소를 만든다.
	PublicBaseURL string
	// APIPrefix 는 Caddy 가 떼어 내는 앞부분이다 (/api/studio). 콜백 주소 = PublicBaseURL + APIPrefix + /api/v1/connect/{provider}/callback
	APIPrefix string
	// WebPath 는 웹 앱 경로다 (/studio). 연결이 끝나면 PublicBaseURL + WebPath + /connect 로 돌려보낸다.
	WebPath string

	// TokenKey 는 OAuth 토큰을 DB 에 암호화해 넣는 AES-256 키(32바이트)다. TOKEN_ENC_KEY 에 base64 로 넣는다.
	TokenKey []byte

	// 비어 있으면 그 연결은 꺼진다 (연결 버튼이 '준비 중'으로 보인다).
	GoogleClientID     string
	GoogleClientSecret string
	IGAppID            string
	IGAppSecret        string
	IGGraphVersion     string

	// SyncHourKST 는 매일 자동 수집하는 시각(한국 시간, 0~23)이다.
	SyncHourKST int
}

// Load 는 환경변수에서 설정을 읽는다. 필수값이 없으면 에러를 반환한다.
func Load() (*Config, error) {
	cfg := &Config{
		Port:               env("PORT", "8093"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		AllowOrigin:        env("ALLOW_ORIGIN", "*"),
		DBMaxConns:         int32(envInt("DB_MAX_CONNS", 5)),
		DBQueryMode:        os.Getenv("DB_QUERY_MODE"),
		SupabaseURL:        strings.TrimRight(os.Getenv("SUPABASE_URL"), "/"),
		PublicBaseURL:      strings.TrimRight(env("PUBLIC_BASE_URL", "https://ae2p.duckdns.org"), "/"),
		APIPrefix:          strings.TrimRight(env("API_PREFIX", "/api/studio"), "/"),
		WebPath:            strings.TrimRight(env("WEB_PATH", "/studio"), "/"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		IGAppID:            os.Getenv("IG_APP_ID"),
		IGAppSecret:        os.Getenv("IG_APP_SECRET"),
		IGGraphVersion:     env("IG_GRAPH_VERSION", "v25.0"),
		SyncHourKST:        envIntAllowZero("SYNC_HOUR_KST", 6),
	}

	if cfg.DatabaseURL == "" {
		return nil, fmt.Errorf("config: DATABASE_URL is required")
	}
	if !strings.HasPrefix(cfg.SupabaseURL, "https://") {
		return nil, fmt.Errorf("config: SUPABASE_URL is required (https://<ref>.supabase.co)")
	}
	key, err := base64.StdEncoding.DecodeString(os.Getenv("TOKEN_ENC_KEY"))
	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("config: TOKEN_ENC_KEY must be 32 bytes in base64 (openssl rand -base64 32)")
	}
	cfg.TokenKey = key
	if cfg.SyncHourKST < 0 || cfg.SyncHourKST > 23 {
		return nil, fmt.Errorf("config: SYNC_HOUR_KST must be 0..23")
	}

	// Supabase 직접 연결 호스트(db.<ref>.supabase.co)는 IPv6 전용이다.
	// IPv4 환경에서는 반드시 Supavisor 풀러(*.pooler.supabase.com)를 써야 한다.
	if strings.Contains(cfg.DatabaseURL, "db.") && strings.Contains(cfg.DatabaseURL, ".supabase.co") {
		slog.Warn("DATABASE_URL points at the Supabase direct host, which is IPv6-only",
			"hint", "use the Supavisor pooler host (*.pooler.supabase.com) if this network has no IPv6")
	}
	if cfg.GoogleClientID == "" {
		slog.Warn("GOOGLE_CLIENT_ID is empty: YouTube connection is disabled")
	}
	if cfg.IGAppID == "" {
		slog.Warn("IG_APP_ID is empty: Instagram connection is disabled")
	}
	return cfg, nil
}

// CallbackURL 은 공급자에 등록할 OAuth 콜백 주소다.
func (c *Config) CallbackURL(provider string) string {
	return c.PublicBaseURL + c.APIPrefix + "/api/v1/connect/" + provider + "/callback"
}

// ConnectPageURL 은 연결을 마친 뒤 돌아갈 웹 화면 주소다.
func (c *Config) ConnectPageURL() string { return c.PublicBaseURL + c.WebPath + "/connect" }

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil && n > 0 {
		return n
	}
	return fallback
}

func envIntAllowZero(key string, fallback int) int {
	if n, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return n
	}
	return fallback
}
