// Package provider 는 YouTube · Instagram API 를 net/http 로 직접 부른다 (SDK 없이, 필요한 호출만).
// 공급자 응답 형식은 공식 문서 기준으로 짰다. 실제 계정으로 처음 연결할 때 응답을 확인하고 어긋나면 이 패키지만 고친다.
package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/rasz60/daypad/backend/internal/domain"
)

var httpClient = &http.Client{Timeout: 20 * time.Second}

// apiError 는 공급자가 2xx 가 아닌 응답을 줬을 때다. 401 · invalid_grant 는 ErrReauth 로 감싼다.
type apiError struct {
	Status int
	Body   string
}

func (e *apiError) Error() string { return fmt.Sprintf("provider http %d: %s", e.Status, e.Body) }

func statusOf(err error) int {
	if e, ok := err.(*apiError); ok {
		return e.Status
	}
	return 0
}

func do(req *http.Request, out any) error {
	res, err := httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 4<<20))
	if err != nil {
		return err
	}
	if res.StatusCode/100 != 2 {
		snippet := strings.TrimSpace(string(body))
		if len(snippet) > 300 {
			snippet = snippet[:300]
		}
		e := &apiError{Status: res.StatusCode, Body: snippet}
		if res.StatusCode == http.StatusUnauthorized || strings.Contains(snippet, "invalid_grant") {
			return fmt.Errorf("%w: %w", domain.ErrReauth, e)
		}
		return e
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("provider: decode %s: %w", req.URL.Path, err)
	}
	return nil
}

func getJSON(ctx context.Context, rawURL, bearer string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	return do(req, out)
}

func postForm(ctx context.Context, rawURL string, form url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, rawURL, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return do(req, out)
}

// num 은 JSON 숫자 · 숫자 문자열(YouTube Data API 의 subscriberCount 등)을 float64 로 바꾼다.
func num(v any) (float64, bool) {
	switch x := v.(type) {
	case float64:
		return x, true
	case string:
		var f float64
		if _, err := fmt.Sscan(x, &f); err == nil {
			return f, true
		}
	case json.Number:
		f, err := x.Float64()
		return f, err == nil
	}
	return 0, false
}

func ptr(f float64) *float64 { return &f }

// kst 는 한국 시간대다 (서버 시간대와 상관없이 날짜를 한국 기준으로 자른다).
var kst = time.FixedZone("KST", 9*60*60)

func addDays(date string, n int) string {
	t, _ := time.ParseInLocation("2006-01-02", date, kst)
	return t.AddDate(0, 0, n).Format("2006-01-02")
}
