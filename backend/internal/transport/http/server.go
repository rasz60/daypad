package http

import (
	"net/http"

	"github.com/rasz60/daypad/backend/internal/config"
	"github.com/rasz60/daypad/backend/internal/platform/auth"
	"github.com/rasz60/daypad/backend/internal/usecase"
)

// Deps 는 라우터가 필요로 하는 유스케이스 묶음이다.
type Deps struct {
	Config   *config.Config
	Verifier *auth.Verifier
	Account  *usecase.Account
	Diary    *usecase.Diary
	Calendar *usecase.Calendar
	Friends  *usecase.Friends
}

// NewRouter 는 Go 1.22 ServeMux 패턴 라우팅으로 전체 API 를 구성한다.
func NewRouter(d Deps) http.Handler {
	h := &Handlers{account: d.Account, diary: d.Diary, cal: d.Calendar, friends: d.Friends}
	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// 로그인 · 가입은 ae:p 포털(Supabase Auth)이 한다. 아래 API 는 전부 인증 필요
	p := func(pattern string, handler http.HandlerFunc) {
		mux.HandleFunc(pattern, requireAuth(d.Verifier, d.Account, handler))
	}

	p("GET /api/v1/me", h.Me)
	p("PATCH /api/v1/me", h.Rename)

	p("GET /api/v1/entries", h.ListEntries)
	p("GET /api/v1/entries/{date}", h.GetEntry)
	p("PUT /api/v1/entries/{date}", h.SaveEntry)
	p("DELETE /api/v1/entries/{date}", h.DeleteEntry)

	p("GET /api/v1/events", h.ListEvents)
	p("POST /api/v1/events", h.CreateEvent)
	p("PUT /api/v1/events/{id}", h.UpdateEvent)
	p("DELETE /api/v1/events/{id}", h.DeleteEvent)
	p("PUT /api/v1/events/{id}/done", h.SetDone)
	p("PUT /api/v1/events/{id}/invites/{friend}", h.Invite)
	p("DELETE /api/v1/events/{id}/invites/{friend}", h.Uninvite)
	p("PUT /api/v1/events/{id}/rsvp", h.Respond)
	p("GET /api/v1/invitations", h.Invitations)

	p("GET /api/v1/friends", h.ListFriends)
	p("POST /api/v1/friends", h.RequestFriend)
	p("POST /api/v1/friends/{id}/accept", h.AcceptFriend)
	p("DELETE /api/v1/friends/{id}", h.RemoveFriend)
	p("PUT /api/v1/friends/{id}/share", h.ShareCalendar)

	return withLogging(withCORS(d.Config.AllowOrigin, mux))
}
