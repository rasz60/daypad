package postgres

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/rasz60/daypad/backend/internal/domain"
)

// STUDIO_TEST_DATABASE_URL 이 있을 때만 돈다. 0002 마이그레이션과 auth.users 에 아래 사용자가 있어야 한다.
const testUser = "11111111-1111-1111-1111-111111111111"

func TestStudioRepository(t *testing.T) {
	dsn := os.Getenv("STUDIO_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("STUDIO_TEST_DATABASE_URL 없음")
	}
	ctx := context.Background()
	pool, err := Connect(ctx, dsn, Options{MaxConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, `TRUNCATE studio.connections, studio.toss_apps, studio.oauth_states CASCADE`); err != nil {
		t.Fatal(err)
	}
	r := NewStudioRepository(pool)

	// state 는 한 번만 쓸 수 있다
	if err := r.SaveState(ctx, "st1", testUser, "youtube"); err != nil {
		t.Fatal(err)
	}
	if u, err := r.TakeState(ctx, "st1", "youtube", time.Minute); err != nil || u != testUser {
		t.Fatalf("take state %q %v", u, err)
	}
	if _, err := r.TakeState(ctx, "st1", "youtube", time.Minute); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("second take = %v", err)
	}

	// 다시 연결해도 같은 행, 빈 refresh 는 예전 값을 지킨다
	exp := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	c, err := r.UpsertConnection(ctx, &domain.Connection{UserID: testUser, Provider: "youtube", ExternalID: "UC1", Name: "채널"}, "a1", "r1", exp, "s")
	if err != nil {
		t.Fatal(err)
	}
	if err := r.MarkSynced(ctx, c.ID, domain.StatusReauth, "x", true, time.Now()); err != nil {
		t.Fatal(err)
	}
	c2, err := r.UpsertConnection(ctx, &domain.Connection{UserID: testUser, Provider: "youtube", ExternalID: "UC1", Name: "새 이름"}, "a2", "", exp, "s")
	if err != nil || c2.ID != c.ID || c2.Status != domain.StatusOK || c2.Name != "새 이름" {
		t.Fatalf("reconnect %+v %v", c2, err)
	}
	a, rf, gotExp, _, err := r.LoadToken(ctx, c.ID)
	if err != nil || a != "a2" || rf != "r1" || !gotExp.Equal(exp) {
		t.Fatalf("token %s %s %v %v", a, rf, gotExp, err)
	}
	if _, err := r.GetConnection(ctx, "22222222-2222-2222-2222-222222222222", c.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("other user must not see connection: %v", err)
	}

	// 일별 지표 덮어쓰기
	rows := []domain.DailyMetric{{Date: "2026-12-16", Metric: "views", Value: 1}, {Date: "2026-12-17", Metric: "views", Value: 2}}
	if err := r.UpsertDaily(ctx, c.ID, rows); err != nil {
		t.Fatal(err)
	}
	if err := r.UpsertDaily(ctx, c.ID, []domain.DailyMetric{{Date: "2026-12-17", Metric: "views", Value: 5}}); err != nil {
		t.Fatal(err)
	}
	got, err := r.Daily(ctx, c.ID, "2026-12-01", "2026-12-31")
	if err != nil || len(got) != 2 || got[1].Value != 5 {
		t.Fatalf("daily %+v %v", got, err)
	}
	if d, _ := r.LatestDailyDate(ctx, c.ID); d != "2026-12-17" {
		t.Fatalf("latest %s", d)
	}

	subs := 120.0
	if err := r.SaveGoal(ctx, c.ID, &domain.Goal{SnapshotDate: "2026-12-17", Subscribers: &subs}); err != nil {
		t.Fatal(err)
	}
	if g, err := r.LatestGoal(ctx, c.ID); err != nil || g.Subscribers == nil || *g.Subscribers != 120 {
		t.Fatalf("goal %+v %v", g, err)
	}
	if err := r.ReplaceContents(ctx, c.ID, "2026-12-17", []domain.Content{{ContentID: "v1", Title: "영상", Metrics: map[string]float64{"views": 10}}}); err != nil {
		t.Fatal(err)
	}
	if cs, err := r.Contents(ctx, c.ID); err != nil || len(cs) != 1 || cs[0].Metrics["views"] != 10 {
		t.Fatalf("contents %+v %v", cs, err)
	}
	if all, err := r.AllConnections(ctx); err != nil || len(all) != 1 {
		t.Fatalf("all %d %v", len(all), err)
	}

	// 앱인토스
	app, err := r.CreateTossApp(ctx, testUser, "미니앱", "hash1", "ab12")
	if err != nil {
		t.Fatal(err)
	}
	if id, err := r.TossAppByKey(ctx, "hash1"); err != nil || id != app.ID {
		t.Fatalf("by key %s %v", id, err)
	}
	kst := time.FixedZone("KST", 9*3600)
	day1 := time.Date(2026, 12, 16, 23, 30, 0, 0, kst).UnixMilli()
	day2 := time.Date(2026, 12, 17, 0, 30, 0, 0, kst).UnixMilli() // UTC 로는 16일이지만 한국 날짜는 17일
	events := []domain.TossEvent{
		{Name: "ad_impression", TS: day1, AnonID: "u1"},
		{Name: "ad_impression", TS: day2, AnonID: "u1"},
		{Name: "purchase_complete", TS: day2, AnonID: "u2", Props: map[string]any{"amount": 3300.0}},
	}
	if err := r.InsertTossEvents(ctx, app.ID, events); err != nil {
		t.Fatal(err)
	}
	tot, err := r.TossTotals(ctx, app.ID, "2026-12-16", "2026-12-17")
	if err != nil || tot.Users != 2 || tot.Amount != 3300 || tot.Events["ad_impression"] != 2 {
		t.Fatalf("totals %+v %v", tot, err)
	}
	daily, err := r.TossDaily(ctx, app.ID, "2026-12-16", "2026-12-17")
	if err != nil {
		t.Fatal(err)
	}
	byKey := map[string]int64{}
	for _, d := range daily {
		byKey[d.Date+"/"+d.Name] = d.Events
	}
	if byKey["2026-12-16/ad_impression"] != 1 || byKey["2026-12-17/ad_impression"] != 1 || byKey["2026-12-17/purchase_complete"] != 1 {
		t.Fatalf("daily by KST date %v", byKey)
	}

	// 합산 후 원본을 지워도 일별 값은 남는다
	if err := r.RollupAndPruneToss(ctx, 0); err != nil {
		t.Fatal(err)
	}
	daily, err = r.TossDaily(ctx, app.ID, "2026-12-16", "2026-12-17")
	if err != nil || len(daily) != 3 {
		t.Fatalf("after rollup %+v %v", daily, err)
	}

	if err := r.RotateTossKey(ctx, testUser, app.ID, "hash2", "cd34"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.TossAppByKey(ctx, "hash1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("old key should stop working: %v", err)
	}
	if err := r.DeleteTossApp(ctx, testUser, app.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.DeleteConnection(ctx, testUser, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := r.GetConnection(ctx, testUser, c.ID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("deleted: %v", err)
	}
}
