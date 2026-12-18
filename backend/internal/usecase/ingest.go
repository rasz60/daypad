package usecase

import (
	"fmt"
	"regexp"
	"sync"
	"time"

	"github.com/rasz60/daypad/backend/internal/domain"
)

const (
	MaxIngestEvents   = 50
	MaxIngestBytes    = 8 << 10
	maxPropKeys       = 20
	maxPropValueRunes = 200
	maxAnonIDLen      = 64
	maxEventAge       = 7 * 24 * time.Hour // 일주일 넘게 묵은 이벤트는 버린다 (오프라인 큐 허용 범위)
	maxEventSkew      = 10 * time.Minute   // 기기 시계가 앞서는 것은 10분까지 허용
)

var eventNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

// CleanEvents 는 미니앱 이벤트를 검사한다. 묶음 전체가 잘못되면 오류, 이벤트 하나가 잘못되면 그것만 버린다.
func CleanEvents(events []domain.TossEvent, now time.Time) ([]domain.TossEvent, error) {
	if len(events) == 0 {
		return nil, invalid("이벤트가 비어 있어요")
	}
	if len(events) > MaxIngestEvents {
		return nil, invalid("한 번에 %d개까지 보낼 수 있어요", MaxIngestEvents)
	}
	out := make([]domain.TossEvent, 0, len(events))
	for _, e := range events {
		if !eventNameRe.MatchString(e.Name) || len(e.AnonID) > maxAnonIDLen {
			continue
		}
		ts := time.UnixMilli(e.TS)
		if e.TS == 0 {
			ts = now
		}
		if ts.Before(now.Add(-maxEventAge)) || ts.After(now.Add(maxEventSkew)) {
			continue
		}
		if ts.After(now) {
			ts = now
		}
		e.TS = ts.UnixMilli()
		props, ok := cleanProps(e.Props)
		if !ok {
			continue
		}
		e.Props = props
		out = append(out, e)
	}
	return out, nil
}

func cleanProps(p map[string]any) (map[string]any, bool) {
	if len(p) == 0 {
		return nil, true
	}
	if len(p) > maxPropKeys {
		return nil, false
	}
	out := make(map[string]any, len(p))
	for k, v := range p {
		if !eventNameRe.MatchString(k) {
			return nil, false
		}
		switch t := v.(type) {
		case string:
			if r := []rune(t); len(r) > maxPropValueRunes {
				t = string(r[:maxPropValueRunes])
			}
			out[k] = t
		case float64, bool, nil:
			out[k] = t
		default:
			return nil, false // 중첩 객체 · 배열은 받지 않는다
		}
	}
	return out, true
}

// RateLimiter 는 키별 1분 창 카운터다. 서버 한 대(pm2 1개)라 메모리로 충분하다.
type RateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*rateWindow
	now    func() time.Time
}

type rateWindow struct {
	start time.Time
	count int
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{limit: limit, window: window, hits: map[string]*rateWindow{}, now: time.Now}
}

func (l *RateLimiter) Allow(key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if len(l.hits) > 10000 { // 오래된 창 정리
		for k, w := range l.hits {
			if now.Sub(w.start) >= l.window {
				delete(l.hits, k)
			}
		}
	}
	w := l.hits[key]
	if w == nil || now.Sub(w.start) >= l.window {
		l.hits[key] = &rateWindow{start: now, count: 1}
		return nil
	}
	if w.count >= l.limit {
		return fmt.Errorf("이벤트를 너무 자주 보냈어요: %w", domain.ErrTooMany)
	}
	w.count++
	return nil
}
