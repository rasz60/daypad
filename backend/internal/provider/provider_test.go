package provider

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rasz60/daypad/backend/internal/domain"
)

func fakeYouTube(t *testing.T, monetized bool) (*YouTube, *httptest.Server) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/data/channels", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"items":[{"id":"UC1","snippet":{"title":"코딩하는 고양이","thumbnails":{"default":{"url":"https://img/1"}}},"statistics":{"subscriberCount":"742"}}]}`))
	})
	mux.HandleFunc("/data/videos", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"items":[{"id":"v1","snippet":{"title":"영상 하나","publishedAt":"2026-12-10T09:00:00Z"}}]}`))
	})
	mux.HandleFunc("/an/reports", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("ids") != "channel==MINE" {
			t.Errorf("ids = %q", q.Get("ids"))
		}
		m, dim := q.Get("metrics"), q.Get("dimensions")
		switch {
		case strings.Contains(m, "estimatedRevenue") && dim == "day":
			if !monetized {
				http.Error(w, `{"error":{"code":403}}`, http.StatusForbidden)
				return
			}
			w.Write([]byte(`{"columnHeaders":[{"name":"day"},{"name":"estimatedRevenue"},{"name":"playbackBasedCpm"},{"name":"monetizedPlaybacks"}],"rows":[["2026-12-16",1200.5,5870,300]]}`))
		case dim == "day":
			w.Write([]byte(`{"columnHeaders":[{"name":"day"},{"name":"views"},{"name":"estimatedMinutesWatched"},{"name":"averageViewDuration"},{"name":"subscribersGained"},{"name":"subscribersLost"},{"name":"likes"},{"name":"comments"},{"name":"shares"}],"rows":[["2026-12-16",1000,600,36,12,2,40,5,3],["2026-12-17",1500,900,36,20,1,60,8,4]]}`))
		case dim == "creatorContentType":
			w.Write([]byte(`{"columnHeaders":[{"name":"creatorContentType"},{"name":"views"}],"rows":[["VIDEO_ON_DEMAND",50000],["SHORTS",1830000]]}`))
		case dim == "video":
			w.Write([]byte(`{"columnHeaders":[{"name":"video"},{"name":"views"},{"name":"estimatedMinutesWatched"},{"name":"likes"}],"rows":[["v1",14820,36720,300]]}`))
		default: // 12개월 시청 시간
			w.Write([]byte(`{"columnHeaders":[{"name":"estimatedMinutesWatched"}],"rows":[[188400]]}`))
		}
	})
	srv := httptest.NewServer(mux)
	y := NewYouTube("id", "secret")
	y.DataBase, y.AnalyticsBase = srv.URL+"/data", srv.URL+"/an"
	return y, srv
}

func TestYouTubeSyncNotMonetized(t *testing.T) {
	y, srv := fakeYouTube(t, false)
	defer srv.Close()
	res, err := y.Sync(context.Background(), domain.Token{Access: "a", Scopes: ytScopeMoney}, "2026-12-16", "2026-12-17")
	if err != nil {
		t.Fatal(err)
	}
	if res.Monetized {
		t.Fatal("403 on revenue must mean not monetized")
	}
	got := map[string]float64{}
	for _, d := range res.Daily {
		if d.Date == "2026-12-17" {
			got[d.Metric] = d.Value
		}
	}
	if got["views"] != 1500 || got["watch_minutes"] != 900 || got["subs_gained"] != 20 || got["subs_lost"] != 1 {
		t.Fatalf("daily = %v", got)
	}
	if _, ok := got["revenue"]; ok {
		t.Fatal("no revenue when not monetized")
	}
	g := res.Goal
	if g == nil || *g.Subscribers != 742 || *g.WatchHours12m != 3140 || *g.ShortsViews90d != 1830000 {
		t.Fatalf("goal = %+v", g)
	}
	if len(res.Contents) != 1 || res.Contents[0].Title != "영상 하나" || res.Contents[0].Metrics["views"] != 14820 {
		t.Fatalf("contents = %+v", res.Contents)
	}
}

func TestYouTubeSyncMonetized(t *testing.T) {
	y, srv := fakeYouTube(t, true)
	defer srv.Close()
	res, err := y.Sync(context.Background(), domain.Token{Access: "a", Scopes: ytScopeMoney}, "2026-12-16", "2026-12-17")
	if err != nil {
		t.Fatal(err)
	}
	if !res.Monetized {
		t.Fatal("revenue 200 must mean monetized")
	}
	found := false
	for _, d := range res.Daily {
		if d.Metric == "revenue" && d.Value == 1200.5 {
			found = true
		}
	}
	if !found {
		t.Fatalf("revenue missing: %+v", res.Daily)
	}
}

func TestYouTubeSkipsRevenueWithoutScope(t *testing.T) {
	y, srv := fakeYouTube(t, true)
	defer srv.Close()
	res, err := y.Sync(context.Background(), domain.Token{Access: "a", Scopes: ytScopeRead}, "2026-12-16", "2026-12-17")
	if err != nil || res.Monetized {
		t.Fatalf("without monetary scope: monetized=%v err=%v", res.Monetized, err)
	}
}

func TestUnauthorizedBecomesReauth(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid_token"}`, http.StatusUnauthorized)
	}))
	defer srv.Close()
	y := NewYouTube("id", "secret")
	y.AnalyticsBase = srv.URL
	_, err := y.Sync(context.Background(), domain.Token{Access: "a"}, "2026-12-16", "2026-12-17")
	if !errors.Is(err, domain.ErrReauth) {
		t.Fatalf("err = %v, want ErrReauth", err)
	}
}

func TestYouTubeRefreshKeepsRefreshToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		if r.Form.Get("grant_type") != "refresh_token" || r.Form.Get("refresh_token") != "r1" {
			t.Errorf("form = %v", r.Form)
		}
		w.Write([]byte(`{"access_token":"a2","expires_in":3600}`))
	}))
	defer srv.Close()
	y := NewYouTube("id", "secret")
	y.TokenURL = srv.URL
	nt, err := y.Refresh(context.Background(), domain.Token{Access: "a1", Refresh: "r1", Scopes: "s"})
	if err != nil || nt.Access != "a2" || nt.Refresh != "r1" || nt.Scopes != "s" || nt.Expiry.IsZero() {
		t.Fatalf("token = %+v err=%v", nt, err)
	}
}

func TestYouTubeAuthURL(t *testing.T) {
	u := NewYouTube("cid", "s").AuthURL("st", "https://x/cb")
	for _, want := range []string{"client_id=cid", "access_type=offline", "state=st", "yt-analytics-monetary.readonly"} {
		if !strings.Contains(u, want) {
			t.Errorf("auth url missing %q: %s", want, u)
		}
	}
}

func TestInstagramSync(t *testing.T) {
	calls := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/v25.0/me/insights", func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Query().Get("metric_type") != "total_value" {
			t.Errorf("metric_type = %q", r.URL.Query().Get("metric_type"))
		}
		w.Write([]byte(`{"data":[{"name":"views","total_value":{"value":900}},{"name":"reach","total_value":{"value":500}},{"name":"likes","total_value":{"value":20}},{"name":"follows_and_unfollows","total_value":{"value":0,"breakdowns":[{"results":[{"dimension_values":["FOLLOWER"],"value":9},{"dimension_values":["NON_FOLLOWER"],"value":2}]}]}}]}`))
	})
	mux.HandleFunc("/v25.0/me", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"user_id":"178","username":"cat.codes","followers_count":3208}`))
	})
	mux.HandleFunc("/v25.0/me/media", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"id":"m1","caption":"키보드 청소하는 고양이\n#cat","media_type":"VIDEO","permalink":"https://ig/p/1","timestamp":"2026-12-13T10:00:00+0000"}]}`))
	})
	mux.HandleFunc("/v25.0/m1/insights", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"data":[{"name":"views","values":[{"value":9870}]},{"name":"saved","values":[{"value":40}]}]}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()
	g := NewInstagram("id", "secret", "v25.0")
	g.GraphBase = srv.URL
	res, err := g.Sync(context.Background(), domain.Token{Access: "a"}, "2026-12-16", "2026-12-17")
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("insights calls = %d, want one per day", calls)
	}
	got := map[string]float64{}
	for _, d := range res.Daily {
		if d.Date == "2026-12-17" {
			got[d.Metric] = d.Value
		}
	}
	if got["views"] != 900 || got["reach"] != 500 || got["follows"] != 7 {
		t.Fatalf("daily = %v", got)
	}
	if res.Goal == nil || *res.Goal.Followers != 3208 {
		t.Fatalf("goal = %+v", res.Goal)
	}
	if len(res.Contents) != 1 || res.Contents[0].Title != "키보드 청소하는 고양이" || res.Contents[0].Metrics["saves"] != 40 || res.Contents[0].PublishedAt == nil {
		t.Fatalf("contents = %+v", res.Contents)
	}
}

func TestInstagramCapsDays(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/me/insights") {
			calls++
		}
		w.Write([]byte(`{"data":[]}`))
	}))
	defer srv.Close()
	g := NewInstagram("id", "secret", "v25.0")
	g.GraphBase, g.MaxDays = srv.URL, 5
	if _, err := g.Sync(context.Background(), domain.Token{Access: "a"}, "2026-01-01", "2026-12-17"); err != nil {
		t.Fatal(err)
	}
	if calls != 5 {
		t.Fatalf("calls = %d, want capped to 5", calls)
	}
}
