package provider

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/rasz60/daypad/backend/internal/domain"
)

// Instagram: Instagram API with Instagram Login (프로페셔널 계정만).
// 짧은 토큰 → 60일 장기 토큰으로 바꿔 저장하고, 만료 전에 갱신한다. 수익 금액 API 는 없다.
// Meta 앱 검수(Advanced Access) 전에는 앱에 역할(테스터 등)이 있는 계정만 연결된다.
const igScopes = "instagram_business_basic,instagram_business_manage_insights"

// 하루 단위로 받는 계정 지표. total_value 형식이라 날짜마다 since/until 을 하루로 잘라 부른다.
var igDayMetrics = [][2]string{
	{"views", "views"},
	{"reach", "reach"},
	{"likes", "likes"},
	{"comments", "comments"},
	{"saves", "saves"},
	{"shares", "shares"},
	{"total_interactions", "interactions"},
	{"follows_and_unfollows", "follows"},
}

// 게시물별 지표
var igMediaMetrics = [][2]string{
	{"views", "views"}, {"reach", "reach"}, {"likes", "likes"}, {"comments", "comments"},
	{"saved", "saves"}, {"shares", "shares"},
}

type Instagram struct {
	AppID, AppSecret              string
	Version                       string
	AuthBase, TokenURL, GraphBase string
	// MaxDays 는 한 번에 거슬러 받는 최대 일수다 (날짜마다 호출하므로 제한한다)
	MaxDays  int
	MaxMedia int
}

func NewInstagram(appID, secret, version string) *Instagram {
	return &Instagram{
		AppID: appID, AppSecret: secret, Version: version,
		AuthBase:  "https://www.instagram.com/oauth/authorize",
		TokenURL:  "https://api.instagram.com/oauth/access_token",
		GraphBase: "https://graph.instagram.com",
		MaxDays:   28, MaxMedia: 25,
	}
}

func (g *Instagram) Name() string  { return domain.ProviderInstagram }
func (g *Instagram) Enabled() bool { return g.AppID != "" && g.AppSecret != "" }

func (g *Instagram) AuthURL(state, redirectURI string) string {
	q := url.Values{
		"client_id": {g.AppID}, "redirect_uri": {redirectURI}, "response_type": {"code"},
		"scope": {igScopes}, "state": {state},
	}
	return g.AuthBase + "?" + q.Encode()
}

func (g *Instagram) v(path string) string { return g.GraphBase + "/" + g.Version + path }

func (g *Instagram) Exchange(ctx context.Context, code, redirectURI string) (domain.Token, error) {
	var short struct {
		AccessToken string `json:"access_token"`
	}
	err := postForm(ctx, g.TokenURL, url.Values{
		"client_id": {g.AppID}, "client_secret": {g.AppSecret}, "grant_type": {"authorization_code"},
		"redirect_uri": {redirectURI}, "code": {code},
	}, &short)
	if err != nil {
		return domain.Token{}, fmt.Errorf("instagram: exchange: %w", err)
	}
	var long struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	q := url.Values{"grant_type": {"ig_exchange_token"}, "client_secret": {g.AppSecret}, "access_token": {short.AccessToken}}
	if err := getJSON(ctx, g.GraphBase+"/access_token?"+q.Encode(), "", &long); err != nil {
		return domain.Token{}, fmt.Errorf("instagram: long-lived token: %w", err)
	}
	return domain.Token{Access: long.AccessToken, Expiry: time.Now().Add(time.Duration(long.ExpiresIn) * time.Second), Scopes: igScopes}, nil
}

// Refresh 는 장기 토큰을 다시 60일로 늘린다 (만료 전에만 된다).
func (g *Instagram) Refresh(ctx context.Context, t domain.Token) (domain.Token, error) {
	var r struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	q := url.Values{"grant_type": {"ig_refresh_token"}, "access_token": {t.Access}}
	if err := getJSON(ctx, g.GraphBase+"/refresh_access_token?"+q.Encode(), "", &r); err != nil {
		return domain.Token{}, fmt.Errorf("instagram: refresh: %w", err)
	}
	return domain.Token{Access: r.AccessToken, Expiry: time.Now().Add(time.Duration(r.ExpiresIn) * time.Second), Scopes: t.Scopes}, nil
}

// Instagram 장기 토큰은 따로 폐기 API 가 없다. 우리 DB 에서 지우는 것으로 끝낸다.
func (g *Instagram) Revoke(context.Context, domain.Token) error { return nil }

type igMe struct {
	UserID         string  `json:"user_id"`
	ID             string  `json:"id"`
	Username       string  `json:"username"`
	ProfilePicture string  `json:"profile_picture_url"`
	Followers      float64 `json:"followers_count"`
}

func (g *Instagram) me(ctx context.Context, t domain.Token) (*igMe, error) {
	var m igMe
	if err := getJSON(ctx, g.v("/me?fields=user_id,username,profile_picture_url,followers_count"), t.Access, &m); err != nil {
		return nil, fmt.Errorf("instagram: me: %w", err)
	}
	return &m, nil
}

func (g *Instagram) Profile(ctx context.Context, t domain.Token) (*domain.Profile, error) {
	m, err := g.me(ctx, t)
	if err != nil {
		return nil, err
	}
	id := m.UserID
	if id == "" {
		id = m.ID
	}
	return &domain.Profile{ExternalID: id, Name: "@" + m.Username, Thumbnail: m.ProfilePicture}, nil
}

// igInsights 는 insights 응답이다. total_value 형식과 values(시계열) 형식을 둘 다 받는다.
type igInsights struct {
	Data []struct {
		Name       string `json:"name"`
		TotalValue *struct {
			Value      any `json:"value"`
			Breakdowns []struct {
				Results []struct {
					DimensionValues []string `json:"dimension_values"`
					Value           any      `json:"value"`
				} `json:"results"`
			} `json:"breakdowns"`
		} `json:"total_value"`
		Values []struct {
			Value any `json:"value"`
		} `json:"values"`
	} `json:"data"`
}

// values 는 지표 이름 → 값이다. follows_and_unfollows 는 팔로우 − 언팔로우 순증으로 바꾼다.
func (r *igInsights) values() map[string]float64 {
	out := map[string]float64{}
	for _, d := range r.Data {
		if d.TotalValue != nil {
			if d.Name == "follows_and_unfollows" && len(d.TotalValue.Breakdowns) > 0 {
				net := 0.0
				for _, res := range d.TotalValue.Breakdowns[0].Results {
					v, _ := num(res.Value)
					if len(res.DimensionValues) > 0 && strings.EqualFold(res.DimensionValues[0], "NON_FOLLOWER") {
						net -= v
					} else {
						net += v
					}
				}
				out[d.Name] = net
				continue
			}
			if v, ok := num(d.TotalValue.Value); ok {
				out[d.Name] = v
			}
			continue
		}
		sum := 0.0
		for _, v := range d.Values {
			f, _ := num(v.Value)
			sum += f
		}
		out[d.Name] = sum
	}
	return out
}

func (g *Instagram) Sync(ctx context.Context, t domain.Token, from, to string) (*domain.SyncResult, error) {
	if limit := addDays(to, -(g.MaxDays - 1)); from < limit {
		from = limit
	}
	res := &domain.SyncResult{}
	names := make([]string, len(igDayMetrics))
	for i, m := range igDayMetrics {
		names[i] = m[0]
	}

	for d := from; d <= to; d = addDays(d, 1) {
		start, _ := time.ParseInLocation("2006-01-02", d, kst)
		q := url.Values{
			"metric": {strings.Join(names, ",")}, "period": {"day"}, "metric_type": {"total_value"},
			"since": {strconv.FormatInt(start.Unix(), 10)}, "until": {strconv.FormatInt(start.AddDate(0, 0, 1).Unix(), 10)},
		}
		var r igInsights
		if err := getJSON(ctx, g.v("/me/insights?"+q.Encode()), t.Access, &r); err != nil {
			return nil, fmt.Errorf("instagram: insights %s: %w", d, err)
		}
		vals := r.values()
		for _, m := range igDayMetrics {
			if v, ok := vals[m[0]]; ok {
				res.Daily = append(res.Daily, domain.DailyMetric{Date: d, Metric: m[1], Value: v})
			}
		}
	}

	if m, err := g.me(ctx, t); err == nil {
		res.Goal = &domain.Goal{SnapshotDate: to, Followers: ptr(m.Followers)}
	}
	res.Contents = g.media(ctx, t)
	return res, nil
}

func (g *Instagram) media(ctx context.Context, t domain.Token) []domain.Content {
	var list struct {
		Data []struct {
			ID        string `json:"id"`
			Caption   string `json:"caption"`
			MediaType string `json:"media_type"`
			Permalink string `json:"permalink"`
			Timestamp string `json:"timestamp"`
		} `json:"data"`
	}
	q := url.Values{"fields": {"id,caption,media_type,permalink,timestamp"}, "limit": {strconv.Itoa(g.MaxMedia)}}
	if err := getJSON(ctx, g.v("/me/media?"+q.Encode()), t.Access, &list); err != nil {
		return nil
	}
	mnames := make([]string, len(igMediaMetrics))
	for i, m := range igMediaMetrics {
		mnames[i] = m[0]
	}
	var out []domain.Content
	for _, it := range list.Data {
		c := domain.Content{ContentID: it.ID, Title: firstLine(it.Caption, 60), URL: it.Permalink, Metrics: map[string]float64{}}
		if ts, err := time.Parse("2006-01-02T15:04:05-0700", it.Timestamp); err == nil {
			c.PublishedAt = &ts
		}
		var r igInsights
		if err := getJSON(ctx, g.v("/"+it.ID+"/insights?metric="+strings.Join(mnames, ",")), t.Access, &r); err == nil {
			vals := r.values()
			for _, m := range igMediaMetrics {
				if v, ok := vals[m[0]]; ok {
					c.Metrics[m[1]] = v
				}
			}
		}
		out = append(out, c)
	}
	return out
}

func firstLine(s string, n int) string {
	s = strings.TrimSpace(strings.SplitN(s, "\n", 2)[0])
	r := []rune(s)
	if len(r) > n {
		return string(r[:n]) + "…"
	}
	if s == "" {
		return "(설명 없음)"
	}
	return s
}
