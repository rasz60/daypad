package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rasz60/daypad/backend/internal/domain"
	"github.com/rasz60/daypad/backend/internal/platform/crypto"
)

// fakeRepo 는 테스트에 필요한 메서드만 구현한다 (나머지는 nil 인터페이스라 부르면 패닉).
type fakeRepo struct {
	domain.StudioRepository
	conn       domain.Connection
	access     string
	expiry     time.Time
	marked     []string
	monetized  bool
	daily      []domain.DailyMetric
	latest     string
	states     map[string]string
	appByHash  map[string]string
	inserted   []domain.TossEvent
	savedToken bool
}

func (f *fakeRepo) GetConnection(_ context.Context, _, id string) (*domain.Connection, error) {
	if id != f.conn.ID {
		return nil, domain.ErrNotFound
	}
	c := f.conn
	return &c, nil
}
func (f *fakeRepo) LoadToken(context.Context, string) (string, string, time.Time, string, error) {
	return f.access, "", f.expiry, "", nil
}
func (f *fakeRepo) SaveToken(context.Context, string, string, string, time.Time) error {
	f.savedToken = true
	return nil
}
func (f *fakeRepo) MarkSynced(_ context.Context, _, status, _ string, monetized bool, at time.Time) error {
	f.marked = append(f.marked, status)
	f.monetized = monetized
	f.conn.Status, f.conn.Monetized, f.conn.LastSyncedAt = status, monetized, &at
	return nil
}
func (f *fakeRepo) LatestDailyDate(context.Context, string) (string, error) { return f.latest, nil }
func (f *fakeRepo) UpsertDaily(_ context.Context, _ string, rows []domain.DailyMetric) error {
	f.daily = append(f.daily, rows...)
	return nil
}
func (f *fakeRepo) SaveGoal(context.Context, string, *domain.Goal) error { return nil }
func (f *fakeRepo) TakeState(_ context.Context, state, _ string, _ time.Duration) (string, error) {
	u, ok := f.states[state]
	if !ok {
		return "", domain.ErrNotFound
	}
	return u, nil
}
func (f *fakeRepo) TossAppByKey(_ context.Context, h string) (string, error) {
	if id, ok := f.appByHash[h]; ok {
		return id, nil
	}
	return "", domain.ErrNotFound
}
func (f *fakeRepo) InsertTossEvents(_ context.Context, _ string, e []domain.TossEvent) error {
	f.inserted = append(f.inserted, e...)
	return nil
}

type fakeProvider struct {
	err       error
	monetized bool
	from, to  string
	refreshed bool
}

func (p *fakeProvider) Name() string                   { return domain.ProviderYouTube }
func (p *fakeProvider) Enabled() bool                  { return true }
func (p *fakeProvider) AuthURL(state, _ string) string { return "https://auth?state=" + state }
func (p *fakeProvider) Exchange(context.Context, string, string) (domain.Token, error) {
	return domain.Token{}, nil
}
func (p *fakeProvider) Refresh(_ context.Context, t domain.Token) (domain.Token, error) {
	p.refreshed = true
	t.Expiry = time.Now().Add(time.Hour)
	return t, nil
}
func (p *fakeProvider) Profile(context.Context, domain.Token) (*domain.Profile, error) {
	return nil, nil
}
func (p *fakeProvider) Sync(_ context.Context, _ domain.Token, from, to string) (*domain.SyncResult, error) {
	p.from, p.to = from, to
	if p.err != nil {
		return nil, p.err
	}
	return &domain.SyncResult{Daily: []domain.DailyMetric{{Date: to, Metric: "views", Value: 3}}, Monetized: p.monetized}, nil
}
func (p *fakeProvider) Revoke(context.Context, domain.Token) error { return nil }

var fixedNow = time.Date(2026, 12, 18, 3, 0, 0, 0, time.UTC) // 한국 12:00

func newTestStudio(t *testing.T, repo *fakeRepo, p *fakeProvider) *Studio {
	t.Helper()
	sealer, err := crypto.NewSealer(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	if repo.access == "" {
		repo.access, _ = sealer.Seal("tok")
	}
	s := NewStudio(repo, sealer, func(p string) string { return "https://cb/" + p }, p)
	s.now = func() time.Time { return fixedNow }
	return s
}

func TestSyncRanges(t *testing.T) {
	repo := &fakeRepo{conn: domain.Connection{ID: "c1", Provider: domain.ProviderYouTube}}
	p := &fakeProvider{monetized: true}
	s := newTestStudio(t, repo, p)

	if err := s.Sync(context.Background(), &repo.conn); err != nil {
		t.Fatal(err)
	}
	if p.to != "2026-12-17" || p.from != "2026-09-19" {
		t.Fatalf("first sync range = %s~%s", p.from, p.to)
	}
	if !repo.monetized || repo.marked[0] != domain.StatusOK {
		t.Fatalf("marked %v monetized %v", repo.marked, repo.monetized)
	}

	repo.latest = "2026-12-16"
	_ = s.Sync(context.Background(), &repo.conn)
	if p.from != "2026-12-13" {
		t.Fatalf("incremental from = %s, want 3-day overlap", p.from)
	}
}

func TestSyncReauthAndError(t *testing.T) {
	repo := &fakeRepo{conn: domain.Connection{ID: "c1", Provider: domain.ProviderYouTube, Monetized: true}}
	p := &fakeProvider{err: errors.Join(errors.New("401"), domain.ErrReauth)}
	s := newTestStudio(t, repo, p)

	if err := s.Sync(context.Background(), &repo.conn); !errors.Is(err, domain.ErrReauth) {
		t.Fatalf("err = %v", err)
	}
	if repo.marked[0] != domain.StatusReauth || !repo.monetized {
		t.Fatalf("reauth should keep monetized flag; got %v %v", repo.marked, repo.monetized)
	}
	p.err = errors.New("boom")
	_ = s.Sync(context.Background(), &repo.conn)
	if repo.marked[1] != domain.StatusError {
		t.Fatalf("marked %v", repo.marked)
	}
}

func TestSyncRefreshesExpiredToken(t *testing.T) {
	repo := &fakeRepo{conn: domain.Connection{ID: "c1", Provider: domain.ProviderYouTube}, expiry: fixedNow.Add(time.Minute)}
	p := &fakeProvider{}
	s := newTestStudio(t, repo, p)
	if err := s.Sync(context.Background(), &repo.conn); err != nil {
		t.Fatal(err)
	}
	if !p.refreshed || !repo.savedToken {
		t.Fatal("token close to expiry should be refreshed and saved")
	}
}

func TestSyncNowThrottle(t *testing.T) {
	recent := fixedNow.Add(-time.Minute)
	repo := &fakeRepo{conn: domain.Connection{ID: "c1", Provider: domain.ProviderYouTube, Status: domain.StatusOK, LastSyncedAt: &recent}}
	s := newTestStudio(t, repo, &fakeProvider{})
	if _, err := s.SyncNow(context.Background(), "u", "c1"); !errors.Is(err, domain.ErrTooMany) {
		t.Fatalf("err = %v, want ErrTooMany", err)
	}
	repo.conn.Status = domain.StatusError // 실패한 연결은 바로 다시 시도할 수 있다
	if _, err := s.SyncNow(context.Background(), "u", "c1"); err != nil {
		t.Fatal(err)
	}
}

func TestFinishConnectRejectsUnknownState(t *testing.T) {
	repo := &fakeRepo{states: map[string]string{}}
	s := newTestStudio(t, repo, &fakeProvider{})
	_, err := s.FinishConnect(context.Background(), domain.ProviderYouTube, "nope", "code")
	if !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("err = %v", err)
	}
	if _, err := s.FinishConnect(context.Background(), "tiktok", "s", "c"); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("unknown provider err = %v", err)
	}
}

func TestIngest(t *testing.T) {
	key, hash, _, _ := crypto.NewIngestKey()
	repo := &fakeRepo{appByHash: map[string]string{hash: "app1"}}
	s := newTestStudio(t, repo, &fakeProvider{})
	ev := []domain.TossEvent{{Name: "ad_impression", TS: fixedNow.UnixMilli()}, {Name: "Bad Name"}}

	n, err := s.Ingest(context.Background(), key, ev)
	if err != nil || n != 1 || len(repo.inserted) != 1 {
		t.Fatalf("n=%d err=%v inserted=%d", n, err, len(repo.inserted))
	}
	if _, err := s.Ingest(context.Background(), "sk_wrong", ev); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("wrong key err = %v", err)
	}
}

func TestCleanEvents(t *testing.T) {
	now := fixedNow
	long := strings.Repeat("가", 300)
	in := []domain.TossEvent{
		{Name: "purchase_complete", TS: now.UnixMilli(), Props: map[string]any{"amount": 3300.0, "sku": long}},
		{Name: "app_open"}, // ts 없음 → 지금
		{Name: "old", TS: now.Add(-8 * 24 * time.Hour).UnixMilli()},
		{Name: "future", TS: now.Add(time.Hour).UnixMilli()},
		{Name: "nested", Props: map[string]any{"x": map[string]any{}}},
		{Name: "1bad"},
	}
	out, err := CleanEvents(in, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 {
		t.Fatalf("kept %d events: %+v", len(out), out)
	}
	if got := []rune(out[0].Props["sku"].(string)); len(got) != maxPropValueRunes {
		t.Fatalf("sku not truncated: %d", len(got))
	}
	if out[1].TS != now.UnixMilli() {
		t.Fatal("missing ts should become now")
	}
	if _, err := CleanEvents(make([]domain.TossEvent, MaxIngestEvents+1), now); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatal("too many events should fail")
	}
	if _, err := CleanEvents(nil, now); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatal("empty batch should fail")
	}
}

func TestRateLimiter(t *testing.T) {
	l := NewRateLimiter(2, time.Minute)
	now := fixedNow
	l.now = func() time.Time { return now }
	if l.Allow("k") != nil || l.Allow("k") != nil {
		t.Fatal("first two should pass")
	}
	if err := l.Allow("k"); !errors.Is(err, domain.ErrTooMany) {
		t.Fatal("third should be limited")
	}
	if l.Allow("other") != nil {
		t.Fatal("keys are independent")
	}
	now = now.Add(time.Minute)
	if l.Allow("k") != nil {
		t.Fatal("new window should pass")
	}
}

func TestShouldRunDaily(t *testing.T) {
	// 한국 05:59 → 아직, 06:00 → 실행, 같은 날 두 번째 → 안 함
	before := time.Date(2026, 12, 17, 20, 59, 0, 0, time.UTC)
	at := time.Date(2026, 12, 17, 21, 0, 0, 0, time.UTC)
	if ok, _ := shouldRunDaily(before, 6, ""); ok {
		t.Fatal("before hour")
	}
	ok, today := shouldRunDaily(at, 6, "")
	if !ok || today != "2026-12-18" {
		t.Fatalf("ok=%v today=%s", ok, today)
	}
	if ok, _ := shouldRunDaily(at.Add(time.Hour), 6, today); ok {
		t.Fatal("already ran today")
	}
}

func TestPeriodAndTotals(t *testing.T) {
	p := makePeriod(time.Date(2026, 12, 17, 12, 0, 0, 0, kst), 7)
	if p.From != "2026-12-11" || p.To != "2026-12-17" || p.PrevFrom != "2026-12-04" || p.PrevTo != "2026-12-10" || len(p.Dates) != 7 {
		t.Fatalf("period %+v", p)
	}
	if makePeriod(fixedNow, 500).Days != 28 {
		t.Fatal("out of range days should fall back to 28")
	}

	rows := []domain.DailyMetric{
		{Date: "2026-12-11", Metric: "views", Value: 100},
		{Date: "2026-12-11", Metric: "avg_view_duration", Value: 60},
		{Date: "2026-12-12", Metric: "views", Value: 300},
		{Date: "2026-12-12", Metric: "avg_view_duration", Value: 20},
	}
	tot := totals(rows)
	if tot["views"] != 400 || tot["avg_view_duration"] != 30 { // (100*60+300*20)/400
		t.Fatalf("totals %v", tot)
	}
	sr := series(rows, p.Dates)
	if len(sr["views"]) != 7 || sr["views"][1] != 300 || sr["views"][6] != 0 {
		t.Fatalf("series %v", sr["views"])
	}
}
