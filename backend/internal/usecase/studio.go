package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rasz60/daypad/backend/internal/domain"
	"github.com/rasz60/daypad/backend/internal/platform/crypto"
)

var kst = time.FixedZone("KST", 9*60*60)

const (
	dateFmt       = "2006-01-02"
	stateMaxAge   = 10 * time.Minute
	manualSyncGap = 10 * time.Minute
	backfillDays  = 90 // 처음 연결하면 90일을 거슬러 받는다 (기간 선택 최대 90일)
	resyncOverlap = 3  // 이미 받은 날도 3일은 다시 받는다 (공급자가 숫자를 늦게 확정한다)
	tossKeepDays  = 90
	maxPeriodDays = 90
)

// Studio 는 채널 연결 · 수집 · 대시보드 · 앱인토스 이벤트를 다룬다.
type Studio struct {
	repo      domain.StudioRepository
	sealer    *crypto.Sealer
	providers map[string]domain.Provider
	callback  func(provider string) string
	now       func() time.Time
}

func NewStudio(repo domain.StudioRepository, sealer *crypto.Sealer, callback func(string) string, providers ...domain.Provider) *Studio {
	m := map[string]domain.Provider{}
	for _, p := range providers {
		m[p.Name()] = p
	}
	return &Studio{repo: repo, sealer: sealer, providers: m, callback: callback, now: time.Now}
}

func invalid(format string, args ...any) error {
	return fmt.Errorf(format+": %w", append(args, domain.ErrInvalidInput)...)
}

func (s *Studio) provider(name string) (domain.Provider, error) {
	p, ok := s.providers[name]
	if !ok {
		return nil, invalid("모르는 연결 종류예요 (%s)", name)
	}
	if !p.Enabled() {
		return nil, invalid("%s 연결은 아직 서버에 설정되지 않았어요", name)
	}
	return p, nil
}

// Providers 는 연결할 수 있는 공급자와 켜짐 여부다 (연결 화면의 버튼).
func (s *Studio) Providers() map[string]bool {
	out := map[string]bool{}
	for n, p := range s.providers {
		out[n] = p.Enabled()
	}
	return out
}

// ── 연결 ──

// StartConnect 는 공급자 동의 화면 주소를 돌려준다. state 는 DB 에 10분 동안 둔다.
func (s *Studio) StartConnect(ctx context.Context, userID, provider string) (string, error) {
	p, err := s.provider(provider)
	if err != nil {
		return "", err
	}
	state, err := crypto.RandomState()
	if err != nil {
		return "", err
	}
	if err := s.repo.SaveState(ctx, state, userID, provider); err != nil {
		return "", err
	}
	return p.AuthURL(state, s.callback(provider)), nil
}

// FinishConnect 는 콜백에서 코드를 토큰으로 바꾸고 연결을 저장한 뒤 첫 수집을 한다.
func (s *Studio) FinishConnect(ctx context.Context, provider, state, code string) (*domain.Connection, error) {
	p, err := s.provider(provider)
	if err != nil {
		return nil, err
	}
	if state == "" || code == "" {
		return nil, invalid("연결이 취소됐거나 응답이 올바르지 않아요")
	}
	userID, err := s.repo.TakeState(ctx, state, provider, stateMaxAge)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return nil, invalid("연결 시간이 지났어요. 다시 시도해 주세요")
		}
		return nil, err
	}
	tok, err := p.Exchange(ctx, code, s.callback(provider))
	if err != nil {
		return nil, err
	}
	prof, err := p.Profile(ctx, tok)
	if err != nil {
		return nil, err
	}
	access, refresh, err := s.seal(tok)
	if err != nil {
		return nil, err
	}
	c, err := s.repo.UpsertConnection(ctx, &domain.Connection{
		UserID: userID, Provider: provider, ExternalID: prof.ExternalID, Name: prof.Name, Thumbnail: prof.Thumbnail,
	}, access, refresh, tok.Expiry, tok.Scopes)
	if err != nil {
		return nil, err
	}
	if err := s.Sync(ctx, c); err != nil {
		slog.Warn("first sync failed", "connection", c.ID, "error", err)
	}
	return c, nil
}

func (s *Studio) seal(t domain.Token) (string, string, error) {
	a, err := s.sealer.Seal(t.Access)
	if err != nil {
		return "", "", err
	}
	r, err := s.sealer.Seal(t.Refresh)
	return a, r, err
}

func (s *Studio) token(ctx context.Context, c *domain.Connection, p domain.Provider) (domain.Token, error) {
	a, r, exp, scopes, err := s.repo.LoadToken(ctx, c.ID)
	if err != nil {
		return domain.Token{}, err
	}
	t := domain.Token{Expiry: exp, Scopes: scopes}
	if t.Access, err = s.sealer.Open(a); err != nil {
		return t, err
	}
	if t.Refresh, err = s.sealer.Open(r); err != nil {
		return t, err
	}
	// 만료 직전이면 갱신한다. Instagram 장기 토큰은 7일 남았을 때부터 미리 늘린다
	refreshAt := t.Expiry
	if c.Provider == domain.ProviderInstagram && !refreshAt.IsZero() {
		refreshAt = refreshAt.Add(-7 * 24 * time.Hour)
	}
	if !refreshAt.IsZero() && s.now().Add(2*time.Minute).After(refreshAt) {
		nt, err := p.Refresh(ctx, t)
		if err != nil {
			return t, err
		}
		sa, sr, err := s.seal(nt)
		if err != nil {
			return t, err
		}
		if err := s.repo.SaveToken(ctx, c.ID, sa, sr, nt.Expiry); err != nil {
			return t, err
		}
		return nt, nil
	}
	return t, nil
}

// Sync 는 연결 하나를 수집한다. 결과(성공 · 다시 연결 필요 · 실패)는 연결 상태에 남긴다.
func (s *Studio) Sync(ctx context.Context, c *domain.Connection) error {
	p, ok := s.providers[c.Provider]
	if !ok || !p.Enabled() {
		return invalid("%s 연결이 꺼져 있어요", c.Provider)
	}
	monetized, err := s.sync(ctx, c, p)
	status, msg := domain.StatusOK, ""
	switch {
	case err == nil:
		c.Monetized = monetized
	case errors.Is(err, domain.ErrReauth):
		status, msg = domain.StatusReauth, "로그인이 만료됐어요. 다시 연결해 주세요"
	default:
		status, msg = domain.StatusError, "수집하지 못했어요. 다음 수집 때 다시 시도해요"
		slog.Error("sync failed", "connection", c.ID, "provider", c.Provider, "error", err)
	}
	if markErr := s.repo.MarkSynced(ctx, c.ID, status, msg, c.Monetized, s.now()); markErr != nil {
		return markErr
	}
	return err
}

func (s *Studio) sync(ctx context.Context, c *domain.Connection, p domain.Provider) (bool, error) {
	tok, err := s.token(ctx, c, p)
	if err != nil {
		return false, err
	}
	to := s.now().In(kst).AddDate(0, 0, -1).Format(dateFmt) // 어제까지 (오늘 숫자는 아직 확정 전)
	from := addDays(to, -(backfillDays - 1))
	if last, err := s.repo.LatestDailyDate(ctx, c.ID); err == nil && last != "" {
		if f := addDays(last, -resyncOverlap); f > from {
			from = f
		}
	}
	if from > to {
		from = to
	}
	res, err := p.Sync(ctx, tok, from, to)
	if err != nil {
		return false, err
	}
	if err := s.repo.UpsertDaily(ctx, c.ID, res.Daily); err != nil {
		return false, err
	}
	if res.Contents != nil {
		if err := s.repo.ReplaceContents(ctx, c.ID, to, res.Contents); err != nil {
			return false, err
		}
	}
	if res.Goal != nil {
		if err := s.repo.SaveGoal(ctx, c.ID, res.Goal); err != nil {
			return false, err
		}
	}
	return res.Monetized, nil
}

// SyncNow 는 화면의 '지금 새로고침'이다. 정상 연결은 10분에 한 번.
func (s *Studio) SyncNow(ctx context.Context, userID, id string) (*domain.Connection, error) {
	c, err := s.repo.GetConnection(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	if c.Status == domain.StatusOK && c.LastSyncedAt != nil && s.now().Sub(*c.LastSyncedAt) < manualSyncGap {
		return nil, fmt.Errorf("방금 받아 왔어요. 10분 뒤에 다시 시도해 주세요: %w", domain.ErrTooMany)
	}
	if err := s.Sync(ctx, c); err != nil && !errors.Is(err, domain.ErrReauth) {
		return nil, err
	}
	return s.repo.GetConnection(ctx, userID, id)
}

// SyncAll 은 매일 자동 수집이다. 다시 연결이 필요한 연결은 저장소가 빼고 준다.
func (s *Studio) SyncAll(ctx context.Context) {
	conns, err := s.repo.AllConnections(ctx)
	if err != nil {
		slog.Error("sync all: list", "error", err)
		return
	}
	for i := range conns {
		_ = s.Sync(ctx, &conns[i])
	}
	if err := s.repo.RollupAndPruneToss(ctx, tossKeepDays); err != nil {
		slog.Error("toss rollup", "error", err)
	}
	slog.Info("sync all done", "connections", len(conns))
}

// Disconnect 는 공급자에 토큰 폐기를 요청하고(실패해도 진행) 연결과 수집한 데이터를 지운다.
func (s *Studio) Disconnect(ctx context.Context, userID, id string) error {
	c, err := s.repo.GetConnection(ctx, userID, id)
	if err != nil {
		return err
	}
	if p, ok := s.providers[c.Provider]; ok && p.Enabled() {
		if a, r, _, _, err := s.repo.LoadToken(ctx, c.ID); err == nil {
			at, _ := s.sealer.Open(a)
			rt, _ := s.sealer.Open(r)
			if err := p.Revoke(ctx, domain.Token{Access: at, Refresh: rt}); err != nil {
				slog.Warn("revoke failed", "connection", c.ID, "error", err)
			}
		}
	}
	return s.repo.DeleteConnection(ctx, userID, id)
}

// ── 스케줄러 ──

// shouldRunDaily 는 지금(한국 시간)이 매일 수집 시각이고 오늘 아직 안 돌렸는지다.
func shouldRunDaily(now time.Time, hour int, lastRun string) (bool, string) {
	k := now.In(kst)
	today := k.Format(dateFmt)
	return k.Hour() >= hour && lastRun != today, today
}

// RunScheduler 는 5분마다 확인해 하루 한 번 SyncAll 을 돈다. 서버를 수집 시각 뒤에 켜도 그날 한 번은 돈다.
func (s *Studio) RunScheduler(ctx context.Context, hour int) {
	lastRun := ""
	tick := time.NewTicker(5 * time.Minute)
	defer tick.Stop()
	for {
		if ok, today := shouldRunDaily(s.now(), hour, lastRun); ok {
			lastRun = today
			s.SyncAll(ctx)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// ── 대시보드 ──

// Period 는 조회 기간과 바로 앞 같은 길이의 비교 기간이다.
type Period struct {
	Days     int      `json:"days"`
	From     string   `json:"from"`
	To       string   `json:"to"`
	PrevFrom string   `json:"prev_from"`
	PrevTo   string   `json:"prev_to"`
	Dates    []string `json:"dates"`
}

func makePeriod(end time.Time, days int) Period {
	if days < 1 || days > maxPeriodDays {
		days = 28
	}
	to := end.In(kst).Format(dateFmt)
	from := addDays(to, -(days - 1))
	p := Period{Days: days, From: from, To: to, PrevTo: addDays(from, -1), PrevFrom: addDays(from, -days)}
	for d := from; d <= to; d = addDays(d, 1) {
		p.Dates = append(p.Dates, d)
	}
	return p
}

// ChannelSummary 는 대시보드의 채널 칸 하나다.
type ChannelSummary struct {
	Connection domain.Connection    `json:"connection"`
	Period     Period               `json:"period"`
	Totals     map[string]float64   `json:"totals"`
	PrevTotals map[string]float64   `json:"prev_totals"`
	Series     map[string][]float64 `json:"series"` // 지표 → Period.Dates 순서의 값 (없는 날 0)
	Goal       *domain.Goal         `json:"goal"`
	Contents   []domain.Content     `json:"contents"` // 최근 28일 콘텐츠별 (YouTube 조회 상위 50 · Instagram 최근 25)
}

// TossSummary 는 대시보드의 미니앱 칸 하나다.
type TossSummary struct {
	App        domain.TossApp       `json:"app"`
	Period     Period               `json:"period"`
	Totals     *domain.TossTotals   `json:"totals"`
	PrevTotals *domain.TossTotals   `json:"prev_totals"`
	Series     map[string][]float64 `json:"series"` // 이벤트 이름 → 일별 횟수, "_users" → 일별 고유 사용자, "_amount" → 일별 결제 금액
	Ranking    []NameCount          `json:"ranking"`
}

type NameCount struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type Dashboard struct {
	Providers   map[string]bool  `json:"providers"`
	Channels    []ChannelSummary `json:"channels"`
	TossApps    []TossSummary    `json:"toss_apps"`
	GeneratedAt time.Time        `json:"generated_at"`
}

// 평균형 지표는 합이 아니라 가중 평균으로 낸다 (지표 → 가중치 지표)
var weighted = map[string]string{"avg_view_duration": "views", "cpm": "monetized_playbacks"}

func totals(rows []domain.DailyMetric) map[string]float64 {
	sum, wsum, wt := map[string]float64{}, map[string]float64{}, map[string]float64{}
	byDate := map[string]map[string]float64{}
	for _, r := range rows {
		if byDate[r.Date] == nil {
			byDate[r.Date] = map[string]float64{}
		}
		byDate[r.Date][r.Metric] = r.Value
	}
	for _, m := range byDate {
		for k, v := range m {
			if w, ok := weighted[k]; ok {
				wsum[k] += v * m[w]
				wt[k] += m[w]
				continue
			}
			sum[k] += v
		}
	}
	for k := range wsum {
		if wt[k] > 0 {
			sum[k] = wsum[k] / wt[k]
		}
	}
	return sum
}

func series(rows []domain.DailyMetric, dates []string) map[string][]float64 {
	pos := map[string]int{}
	for i, d := range dates {
		pos[d] = i
	}
	out := map[string][]float64{}
	for _, r := range rows {
		i, ok := pos[r.Date]
		if !ok {
			continue
		}
		if out[r.Metric] == nil {
			out[r.Metric] = make([]float64, len(dates))
		}
		out[r.Metric][i] = r.Value
	}
	return out
}

func (s *Studio) channelSummary(ctx context.Context, c domain.Connection, days int) (*ChannelSummary, error) {
	p := makePeriod(s.now().AddDate(0, 0, -1), days)
	rows, err := s.repo.Daily(ctx, c.ID, p.PrevFrom, p.To)
	if err != nil {
		return nil, err
	}
	var cur, prev []domain.DailyMetric
	for _, r := range rows {
		if r.Date >= p.From {
			cur = append(cur, r)
		} else {
			prev = append(prev, r)
		}
	}
	goal, err := s.repo.LatestGoal(ctx, c.ID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, err
	}
	contents, err := s.repo.Contents(ctx, c.ID)
	if err != nil {
		return nil, err
	}
	if contents == nil {
		contents = []domain.Content{}
	}
	return &ChannelSummary{Connection: c, Period: p, Totals: totals(cur), PrevTotals: totals(prev), Series: series(cur, p.Dates), Goal: goal, Contents: contents}, nil
}

func (s *Studio) tossSummary(ctx context.Context, a domain.TossApp, days int) (*TossSummary, error) {
	p := makePeriod(s.now(), days) // 미니앱 이벤트는 실시간이라 오늘까지
	cur, err := s.repo.TossTotals(ctx, a.ID, p.From, p.To)
	if err != nil {
		return nil, err
	}
	prev, err := s.repo.TossTotals(ctx, a.ID, p.PrevFrom, p.PrevTo)
	if err != nil {
		return nil, err
	}
	daily, err := s.repo.TossDaily(ctx, a.ID, p.From, p.To)
	if err != nil {
		return nil, err
	}
	pos := map[string]int{}
	for i, d := range p.Dates {
		pos[d] = i
	}
	sr := map[string][]float64{}
	add := func(k string, i int, v float64) {
		if sr[k] == nil {
			sr[k] = make([]float64, len(p.Dates))
		}
		sr[k][i] += v
	}
	usersByDay := map[string]int64{}
	for _, d := range daily {
		i, ok := pos[d.Date]
		if !ok {
			continue
		}
		add(d.Name, i, float64(d.Events))
		add("_amount", i, d.Amount)
		if d.Users > usersByDay[d.Date] {
			usersByDay[d.Date] = d.Users // 이벤트 이름별 사용자 중 가장 큰 값 (하루 고유 사용자 근사)
		}
	}
	for d, u := range usersByDay {
		add("_users", pos[d], float64(u))
	}
	var rank []NameCount
	for n, c := range cur.Events {
		rank = append(rank, NameCount{n, c})
	}
	sortRanking(rank)
	return &TossSummary{App: a, Period: p, Totals: cur, PrevTotals: prev, Series: sr, Ranking: rank}, nil
}

func sortRanking(r []NameCount) {
	for i := 1; i < len(r); i++ {
		for j := i; j > 0 && (r[j].Count > r[j-1].Count || (r[j].Count == r[j-1].Count && r[j].Name < r[j-1].Name)); j-- {
			r[j], r[j-1] = r[j-1], r[j]
		}
	}
}

func (s *Studio) Dashboard(ctx context.Context, userID string, days int) (*Dashboard, error) {
	conns, err := s.repo.ListConnections(ctx, userID)
	if err != nil {
		return nil, err
	}
	apps, err := s.repo.ListTossApps(ctx, userID)
	if err != nil {
		return nil, err
	}
	d := &Dashboard{Providers: s.Providers(), Channels: []ChannelSummary{}, TossApps: []TossSummary{}, GeneratedAt: s.now()}
	for _, c := range conns {
		sum, err := s.channelSummary(ctx, c, days)
		if err != nil {
			return nil, err
		}
		d.Channels = append(d.Channels, *sum)
	}
	for _, a := range apps {
		sum, err := s.tossSummary(ctx, a, days)
		if err != nil {
			return nil, err
		}
		d.TossApps = append(d.TossApps, *sum)
	}
	return d, nil
}

// ChannelDetail 은 채널 화면이다 (요약 + 콘텐츠별 표).
func (s *Studio) ChannelDetail(ctx context.Context, userID, id string, days int) (*ChannelSummary, error) {
	c, err := s.repo.GetConnection(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return s.channelSummary(ctx, *c, days)
}

func (s *Studio) TossDetail(ctx context.Context, userID, id string, days int) (*TossSummary, error) {
	a, err := s.repo.GetTossApp(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	return s.tossSummary(ctx, *a, days)
}

func (s *Studio) Connections(ctx context.Context, userID string) ([]domain.Connection, error) {
	c, err := s.repo.ListConnections(ctx, userID)
	if c == nil {
		c = []domain.Connection{}
	}
	return c, err
}

// ── 앱인토스 미니앱 ──

func cleanName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 40 {
		return "", invalid("미니앱 이름은 1~40자로 적어 주세요")
	}
	return name, nil
}

// NewTossApp 은 미니앱을 등록하고 수집 키를 한 번만 돌려준다 (DB 에는 해시만 남는다).
func (s *Studio) NewTossApp(ctx context.Context, userID, name string) (*domain.TossApp, string, error) {
	name, err := cleanName(name)
	if err != nil {
		return nil, "", err
	}
	key, hash, hint, err := crypto.NewIngestKey()
	if err != nil {
		return nil, "", err
	}
	a, err := s.repo.CreateTossApp(ctx, userID, name, hash, hint)
	return a, key, err
}

func (s *Studio) TossApps(ctx context.Context, userID string) ([]domain.TossApp, error) {
	a, err := s.repo.ListTossApps(ctx, userID)
	if a == nil {
		a = []domain.TossApp{}
	}
	return a, err
}

func (s *Studio) RenameTossApp(ctx context.Context, userID, id, name string) error {
	name, err := cleanName(name)
	if err != nil {
		return err
	}
	return s.repo.RenameTossApp(ctx, userID, id, name)
}

func (s *Studio) RotateTossKey(ctx context.Context, userID, id string) (string, error) {
	key, hash, hint, err := crypto.NewIngestKey()
	if err != nil {
		return "", err
	}
	return key, s.repo.RotateTossKey(ctx, userID, id, hash, hint)
}

func (s *Studio) DeleteTossApp(ctx context.Context, userID, id string) error {
	return s.repo.DeleteTossApp(ctx, userID, id)
}

// Ingest 는 미니앱이 보낸 이벤트를 검증해 저장한다. 키가 틀리면 ErrNotFound.
func (s *Studio) Ingest(ctx context.Context, key string, events []domain.TossEvent) (int, error) {
	if !strings.HasPrefix(key, "sk_") || len(key) > 64 {
		return 0, fmt.Errorf("수집 키가 올바르지 않아요: %w", domain.ErrNotFound)
	}
	clean, err := CleanEvents(events, s.now())
	if err != nil {
		return 0, err
	}
	appID, err := s.repo.TossAppByKey(ctx, crypto.HashKey(key))
	if errors.Is(err, domain.ErrNotFound) {
		return 0, fmt.Errorf("수집 키가 올바르지 않아요: %w", domain.ErrNotFound)
	}
	if err != nil {
		return 0, err
	}
	if len(clean) == 0 {
		return 0, nil
	}
	return len(clean), s.repo.InsertTossEvents(ctx, appID, clean)
}

func addDays(date string, n int) string {
	t, _ := time.ParseInLocation(dateFmt, date, kst)
	return t.AddDate(0, 0, n).Format(dateFmt)
}
