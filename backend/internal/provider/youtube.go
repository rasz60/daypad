package provider

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rasz60/daypad/backend/internal/domain"
)

// YouTube: Google OAuth 2.0 + YouTube Data API v3(채널 · 영상 정보) + YouTube Analytics API v2(지표).
// 수익 지표는 yt-analytics-monetary.readonly 범위 + 파트너 프로그램 가입 채널에서만 온다. 가입 전이면 403 → 조건 진행률을 보여 준다.
const (
	ytScopeRead     = "https://www.googleapis.com/auth/youtube.readonly"
	ytScopeAnalytic = "https://www.googleapis.com/auth/yt-analytics.readonly"
	ytScopeMoney    = "https://www.googleapis.com/auth/yt-analytics-monetary.readonly"
)

// 일별로 받는 지표 → 저장 이름
var ytDailyMetrics = [][2]string{
	{"views", "views"},
	{"estimatedMinutesWatched", "watch_minutes"},
	{"averageViewDuration", "avg_view_duration"},
	{"subscribersGained", "subs_gained"},
	{"subscribersLost", "subs_lost"},
	{"likes", "likes"},
	{"comments", "comments"},
	{"shares", "shares"},
}

var ytMoneyMetrics = [][2]string{
	{"estimatedRevenue", "revenue"},
	{"playbackBasedCpm", "cpm"},
	{"monetizedPlaybacks", "monetized_playbacks"},
}

type YouTube struct {
	ClientID, ClientSecret string
	// 테스트에서 가짜 서버로 바꾼다
	AuthBase, TokenURL, RevokeURL, DataBase, AnalyticsBase string
	Currency                                               string
}

func NewYouTube(clientID, secret string) *YouTube {
	return &YouTube{
		ClientID: clientID, ClientSecret: secret,
		AuthBase:      "https://accounts.google.com/o/oauth2/v2/auth",
		TokenURL:      "https://oauth2.googleapis.com/token",
		RevokeURL:     "https://oauth2.googleapis.com/revoke",
		DataBase:      "https://www.googleapis.com/youtube/v3",
		AnalyticsBase: "https://youtubeanalytics.googleapis.com/v2",
		Currency:      "KRW",
	}
}

func (y *YouTube) Name() string  { return domain.ProviderYouTube }
func (y *YouTube) Enabled() bool { return y.ClientID != "" && y.ClientSecret != "" }

func (y *YouTube) AuthURL(state, redirectURI string) string {
	q := url.Values{
		"client_id":     {y.ClientID},
		"redirect_uri":  {redirectURI},
		"response_type": {"code"},
		"scope":         {strings.Join([]string{ytScopeRead, ytScopeAnalytic, ytScopeMoney}, " ")},
		"access_type":   {"offline"}, // refresh token 을 받는다
		"prompt":        {"consent select_account"},
		"state":         {state},
	}
	return y.AuthBase + "?" + q.Encode()
}

type googleToken struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	Scope        string `json:"scope"`
}

func (g googleToken) toToken(prevRefresh string) domain.Token {
	t := domain.Token{Access: g.AccessToken, Refresh: g.RefreshToken, Scopes: g.Scope}
	if t.Refresh == "" {
		t.Refresh = prevRefresh // 갱신 응답에는 refresh token 이 없을 수 있다
	}
	if g.ExpiresIn > 0 {
		t.Expiry = time.Now().Add(time.Duration(g.ExpiresIn) * time.Second)
	}
	return t
}

func (y *YouTube) Exchange(ctx context.Context, code, redirectURI string) (domain.Token, error) {
	var g googleToken
	err := postForm(ctx, y.TokenURL, url.Values{
		"code": {code}, "client_id": {y.ClientID}, "client_secret": {y.ClientSecret},
		"redirect_uri": {redirectURI}, "grant_type": {"authorization_code"},
	}, &g)
	if err != nil {
		return domain.Token{}, fmt.Errorf("youtube: exchange: %w", err)
	}
	return g.toToken(""), nil
}

func (y *YouTube) Refresh(ctx context.Context, t domain.Token) (domain.Token, error) {
	if t.Refresh == "" {
		return domain.Token{}, fmt.Errorf("youtube: no refresh token: %w", domain.ErrReauth)
	}
	var g googleToken
	err := postForm(ctx, y.TokenURL, url.Values{
		"refresh_token": {t.Refresh}, "client_id": {y.ClientID}, "client_secret": {y.ClientSecret},
		"grant_type": {"refresh_token"},
	}, &g)
	if err != nil {
		return domain.Token{}, fmt.Errorf("youtube: refresh: %w", err)
	}
	nt := g.toToken(t.Refresh)
	if nt.Scopes == "" {
		nt.Scopes = t.Scopes
	}
	return nt, nil
}

func (y *YouTube) Revoke(ctx context.Context, t domain.Token) error {
	tok := t.Refresh
	if tok == "" {
		tok = t.Access
	}
	if tok == "" {
		return nil
	}
	return postForm(ctx, y.RevokeURL, url.Values{"token": {tok}}, nil)
}

type ytChannels struct {
	Items []struct {
		ID      string `json:"id"`
		Snippet struct {
			Title      string `json:"title"`
			Thumbnails map[string]struct {
				URL string `json:"url"`
			} `json:"thumbnails"`
		} `json:"snippet"`
		Statistics map[string]any `json:"statistics"`
	} `json:"items"`
}

func (y *YouTube) channel(ctx context.Context, t domain.Token) (*ytChannels, error) {
	var c ytChannels
	if err := getJSON(ctx, y.DataBase+"/channels?part=snippet,statistics&mine=true", t.Access, &c); err != nil {
		return nil, fmt.Errorf("youtube: channels: %w", err)
	}
	if len(c.Items) == 0 {
		return nil, fmt.Errorf("이 Google 계정에 YouTube 채널이 없어요. 채널을 가진 계정으로 다시 연결해 주세요: %w", domain.ErrInvalidInput)
	}
	return &c, nil
}

func (y *YouTube) Profile(ctx context.Context, t domain.Token) (*domain.Profile, error) {
	c, err := y.channel(ctx, t)
	if err != nil {
		return nil, err
	}
	it := c.Items[0]
	thumb := ""
	for _, k := range []string{"default", "medium", "high"} {
		if th, ok := it.Snippet.Thumbnails[k]; ok {
			thumb = th.URL
			break
		}
	}
	return &domain.Profile{ExternalID: it.ID, Name: it.Snippet.Title, Thumbnail: thumb}, nil
}

// ytReport 는 Analytics reports.query 응답이다: 열 이름 목록 + 행(값 배열).
type ytReport struct {
	ColumnHeaders []struct {
		Name string `json:"name"`
	} `json:"columnHeaders"`
	Rows [][]any `json:"rows"`
}

// col 은 열 이름 → 위치다.
func (r *ytReport) col() map[string]int {
	m := make(map[string]int, len(r.ColumnHeaders))
	for i, h := range r.ColumnHeaders {
		m[h.Name] = i
	}
	return m
}

func (y *YouTube) report(ctx context.Context, t domain.Token, q url.Values) (*ytReport, error) {
	q.Set("ids", "channel==MINE")
	var r ytReport
	if err := getJSON(ctx, y.AnalyticsBase+"/reports?"+q.Encode(), t.Access, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// dailyRows 는 dimensions=day 보고서를 DailyMetric 으로 바꾼다.
func dailyRows(r *ytReport, names [][2]string) []domain.DailyMetric {
	idx := r.col()
	di, ok := idx["day"]
	if !ok {
		return nil
	}
	var out []domain.DailyMetric
	for _, row := range r.Rows {
		date, _ := row[di].(string)
		for _, n := range names {
			ci, ok := idx[n[0]]
			if !ok || ci >= len(row) {
				continue
			}
			if v, ok := num(row[ci]); ok {
				out = append(out, domain.DailyMetric{Date: date, Metric: n[1], Value: v})
			}
		}
	}
	return out
}

func metricList(names [][2]string) string {
	s := make([]string, len(names))
	for i, n := range names {
		s[i] = n[0]
	}
	return strings.Join(s, ",")
}

func (y *YouTube) Sync(ctx context.Context, t domain.Token, from, to string) (*domain.SyncResult, error) {
	res := &domain.SyncResult{}

	// 1) 일별 기본 지표
	r, err := y.report(ctx, t, url.Values{
		"startDate": {from}, "endDate": {to}, "dimensions": {"day"}, "sort": {"day"},
		"metrics": {metricList(ytDailyMetrics)},
	})
	if err != nil {
		return nil, fmt.Errorf("youtube: daily report: %w", err)
	}
	res.Daily = dailyRows(r, ytDailyMetrics)

	// 2) 수익 지표 (권한 · 파트너 가입이 있을 때만). 403 이면 가입 전으로 본다
	if strings.Contains(t.Scopes, ytScopeMoney) {
		mr, err := y.report(ctx, t, url.Values{
			"startDate": {from}, "endDate": {to}, "dimensions": {"day"}, "sort": {"day"},
			"metrics": {metricList(ytMoneyMetrics)}, "currency": {y.Currency},
		})
		switch {
		case err == nil:
			res.Monetized = true
			res.Daily = append(res.Daily, dailyRows(mr, ytMoneyMetrics)...)
		case statusOf(err) == http.StatusForbidden:
			res.Monetized = false
		default:
			return nil, fmt.Errorf("youtube: revenue report: %w", err)
		}
	}

	// 3) 파트너 조건 스냅숏 (구독자 · 12개월 시청 시간 · 90일 Shorts 조회). 실패한 값은 비워 둔다
	goal := &domain.Goal{SnapshotDate: to}
	if c, err := y.channel(ctx, t); err == nil {
		if v, ok := num(c.Items[0].Statistics["subscriberCount"]); ok {
			goal.Subscribers = ptr(v)
		}
	}
	if wr, err := y.report(ctx, t, url.Values{
		"startDate": {addDays(to, -364)}, "endDate": {to}, "metrics": {"estimatedMinutesWatched"},
	}); err == nil && len(wr.Rows) > 0 {
		if v, ok := num(wr.Rows[0][0]); ok {
			goal.WatchHours12m = ptr(v / 60)
		}
	}
	if sr, err := y.report(ctx, t, url.Values{
		"startDate": {addDays(to, -89)}, "endDate": {to}, "metrics": {"views"}, "dimensions": {"creatorContentType"},
	}); err == nil {
		idx := sr.col()
		goal.ShortsViews90d = ptr(0)
		for _, row := range sr.Rows {
			if kind, _ := row[idx["creatorContentType"]].(string); strings.EqualFold(kind, "shorts") {
				if v, ok := num(row[idx["views"]]); ok {
					goal.ShortsViews90d = ptr(v)
				}
			}
		}
	}
	res.Goal = goal

	// 4) 영상별 (최근 28일 상위 50개) + 제목
	vm := "views,estimatedMinutesWatched,likes"
	if res.Monetized {
		vm += ",estimatedRevenue"
	}
	q := url.Values{
		"startDate": {addDays(to, -27)}, "endDate": {to}, "dimensions": {"video"},
		"metrics": {vm}, "sort": {"-views"}, "maxResults": {"50"},
	}
	if res.Monetized {
		q.Set("currency", y.Currency)
	}
	vr, err := y.report(ctx, t, q)
	if err != nil {
		if errors.Is(err, domain.ErrReauth) {
			return nil, err
		}
		return res, nil // 영상별이 실패해도 일별 지표는 저장한다
	}
	res.Contents = videoRows(vr)
	y.fillTitles(ctx, t, res.Contents)
	return res, nil
}

func videoRows(r *ytReport) []domain.Content {
	idx := r.col()
	vi, ok := idx["video"]
	if !ok {
		return nil
	}
	names := map[string]string{"views": "views", "estimatedMinutesWatched": "watch_minutes", "likes": "likes", "estimatedRevenue": "revenue"}
	var out []domain.Content
	for _, row := range r.Rows {
		id, _ := row[vi].(string)
		c := domain.Content{ContentID: id, URL: "https://www.youtube.com/watch?v=" + id, Metrics: map[string]float64{}}
		for api, ours := range names {
			if ci, ok := idx[api]; ok && ci < len(row) {
				if v, ok := num(row[ci]); ok {
					c.Metrics[ours] = v
				}
			}
		}
		out = append(out, c)
	}
	return out
}

func (y *YouTube) fillTitles(ctx context.Context, t domain.Token, cs []domain.Content) {
	if len(cs) == 0 {
		return
	}
	ids := make([]string, len(cs))
	for i, c := range cs {
		ids[i] = c.ContentID
	}
	var v struct {
		Items []struct {
			ID      string `json:"id"`
			Snippet struct {
				Title       string    `json:"title"`
				PublishedAt time.Time `json:"publishedAt"`
			} `json:"snippet"`
		} `json:"items"`
	}
	if err := getJSON(ctx, y.DataBase+"/videos?part=snippet&id="+url.QueryEscape(strings.Join(ids, ",")), t.Access, &v); err != nil {
		return
	}
	by := map[string]int{}
	for i, c := range cs {
		by[c.ContentID] = i
	}
	for _, it := range v.Items {
		if i, ok := by[it.ID]; ok {
			cs[i].Title = it.Snippet.Title
			p := it.Snippet.PublishedAt
			cs[i].PublishedAt = &p
		}
	}
}
