package http

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/rasz60/daypad/backend/internal/config"
	"github.com/rasz60/daypad/backend/internal/domain"
	"github.com/rasz60/daypad/backend/internal/platform/auth"
	"github.com/rasz60/daypad/backend/internal/usecase"
)

type Deps struct {
	Config   *config.Config
	Verifier *auth.Verifier
	Studio   *usecase.Studio
}

type server struct {
	cfg     *config.Config
	studio  *usecase.Studio
	limiter *usecase.RateLimiter
}

// NewRouter 는 /api/studio 접두사가 벗겨진 경로를 받는다 (Caddy handle_path).
func NewRouter(d Deps) http.Handler {
	s := &server{cfg: d.Config, studio: d.Studio, limiter: usecase.NewRateLimiter(60, time.Minute)}
	auth := func(h http.HandlerFunc) http.HandlerFunc { return requireAuth(d.Verifier, h) }

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	mux.HandleFunc("GET /api/v1/me", auth(s.me))
	mux.HandleFunc("GET /api/v1/dashboard", auth(s.dashboard))

	mux.HandleFunc("GET /api/v1/connect/{provider}/start", auth(s.connectStart))
	mux.HandleFunc("GET /api/v1/connect/{provider}/callback", s.connectCallback) // 공급자가 돌려보내는 주소 (state 로 사용자 확인)
	mux.HandleFunc("GET /api/v1/connections/{id}", auth(s.channel))
	mux.HandleFunc("POST /api/v1/connections/{id}/sync", auth(s.syncNow))
	mux.HandleFunc("DELETE /api/v1/connections/{id}", auth(s.disconnect))

	mux.HandleFunc("GET /api/v1/toss-apps", auth(s.listTossApps))
	mux.HandleFunc("POST /api/v1/toss-apps", auth(s.createTossApp))
	mux.HandleFunc("GET /api/v1/toss-apps/{id}", auth(s.tossApp))
	mux.HandleFunc("PATCH /api/v1/toss-apps/{id}", auth(s.renameTossApp))
	mux.HandleFunc("DELETE /api/v1/toss-apps/{id}", auth(s.deleteTossApp))
	mux.HandleFunc("POST /api/v1/toss-apps/{id}/rotate-key", auth(s.rotateTossKey))

	// 미니앱(다른 출처)이 부르는 공개 주소. 이 경로만 모든 출처를 허용한다.
	mux.Handle("OPTIONS /api/v1/ingest/{key}", ingestCORS(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})))
	mux.Handle("POST /api/v1/ingest/{key}", ingestCORS(http.HandlerFunc(s.ingest)))

	return withLogging(withCORS(d.Config.AllowOrigin, mux))
}

func days(r *http.Request) int {
	n, _ := strconv.Atoi(r.URL.Query().Get("days"))
	return n // 범위 밖이면 usecase 가 28일로 맞춘다
}

func (s *server) me(w http.ResponseWriter, r *http.Request) {
	conns, err := s.studio.Connections(r.Context(), userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	apps, err := s.studio.TossApps(r.Context(), userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"providers":   s.studio.Providers(),
		"connections": conns,
		"toss_apps":   apps,
		"ingest_base": s.cfg.PublicBaseURL + s.cfg.APIPrefix + "/api/v1/ingest/",
	})
}

func (s *server) dashboard(w http.ResponseWriter, r *http.Request) {
	d, err := s.studio.Dashboard(r.Context(), userID(r), days(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

// connectStart 는 동의 화면 주소를 JSON 으로 준다. 브라우저 이동은 화면이 한다 (Bearer 헤더를 붙이기 위해).
func (s *server) connectStart(w http.ResponseWriter, r *http.Request) {
	u, err := s.studio.StartConnect(r.Context(), userID(r), r.PathValue("provider"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": u})
}

func (s *server) connectCallback(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	q := r.URL.Query()
	back := url.Values{}
	if e := q.Get("error"); e != "" {
		back.Set("error", "cancelled")
	} else if _, err := s.studio.FinishConnect(r.Context(), provider, q.Get("state"), q.Get("code")); err != nil {
		back.Set("error", userMessage(err))
		if !errors.Is(err, domain.ErrInvalidInput) {
			back.Set("error", "연결하지 못했어요. 잠시 뒤 다시 시도해 주세요")
			writeErrorLog(err)
		}
	} else {
		back.Set("ok", provider)
	}
	http.Redirect(w, r, s.cfg.ConnectPageURL()+"?"+back.Encode(), http.StatusFound)
}

func (s *server) channel(w http.ResponseWriter, r *http.Request) {
	d, err := s.studio.ChannelDetail(r.Context(), userID(r), r.PathValue("id"), days(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *server) syncNow(w http.ResponseWriter, r *http.Request) {
	c, err := s.studio.SyncNow(r.Context(), userID(r), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *server) disconnect(w http.ResponseWriter, r *http.Request) {
	if err := s.studio.Disconnect(r.Context(), userID(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type nameBody struct {
	Name string `json:"name"`
}

func (s *server) listTossApps(w http.ResponseWriter, r *http.Request) {
	a, err := s.studio.TossApps(r.Context(), userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, a)
}

func (s *server) createTossApp(w http.ResponseWriter, r *http.Request) {
	var b nameBody
	if err := decodeJSON(w, r, &b); err != nil {
		writeError(w, err)
		return
	}
	a, key, err := s.studio.NewTossApp(r.Context(), userID(r), b.Name)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"app": a, "key": key})
}

func (s *server) tossApp(w http.ResponseWriter, r *http.Request) {
	d, err := s.studio.TossDetail(r.Context(), userID(r), r.PathValue("id"), days(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *server) renameTossApp(w http.ResponseWriter, r *http.Request) {
	var b nameBody
	if err := decodeJSON(w, r, &b); err != nil {
		writeError(w, err)
		return
	}
	if err := s.studio.RenameTossApp(r.Context(), userID(r), r.PathValue("id"), b.Name); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) deleteTossApp(w http.ResponseWriter, r *http.Request) {
	if err := s.studio.DeleteTossApp(r.Context(), userID(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) rotateTossKey(w http.ResponseWriter, r *http.Request) {
	key, err := s.studio.RotateTossKey(r.Context(), userID(r), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"key": key})
}

// ingest 는 {"events":[...]} 또는 이벤트 하나를 받는다. 미니앱 쪽 코드는 응답을 기다리지 않아도 된다.
func (s *server) ingest(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if err := s.limiter.Allow(key); err != nil {
		writeError(w, err)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, usecase.MaxIngestBytes))
	if err != nil {
		writeError(w, fmt.Errorf("본문은 %dKB 까지예요: %w", usecase.MaxIngestBytes>>10, domain.ErrInvalidInput))
		return
	}
	var batch struct {
		Events []domain.TossEvent `json:"events"`
	}
	if err := json.Unmarshal(raw, &batch); err != nil || batch.Events == nil {
		var one domain.TossEvent
		if err := json.Unmarshal(raw, &one); err != nil || one.Name == "" {
			writeError(w, fmt.Errorf("이벤트 형식이 올바르지 않아요: %w", domain.ErrInvalidInput))
			return
		}
		batch.Events = []domain.TossEvent{one}
	}
	n, err := s.studio.Ingest(r.Context(), key, batch.Events)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]int{"accepted": n})
}

func ingestCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Headers", "Content-Type")
		h.Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		h.Set("Access-Control-Max-Age", "86400")
		next.ServeHTTP(w, r)
	})
}
