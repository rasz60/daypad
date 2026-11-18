package http

import (
	"net/http"
	"time"

	"github.com/rasz60/daypad/backend/internal/domain"
	"github.com/rasz60/daypad/backend/internal/usecase"
)

type Handlers struct {
	account *usecase.Account
	diary   *usecase.Diary
	cal     *usecase.Calendar
	friends *usecase.Friends
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	u, err := h.account.Me(r.Context(), userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (h *Handlers) Rename(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DisplayName string `json:"display_name"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	u, err := h.account.Rename(r.Context(), userID(r), req.DisplayName)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// period 는 ?from=&to= 를 읽는다. 없으면 이번 달 전후 한 달.
func period(r *http.Request) (string, string) {
	from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
	if from == "" || to == "" {
		now := time.Now()
		from = now.AddDate(0, -1, 0).Format("2006-01-02")
		to = now.AddDate(0, 1, 0).Format("2006-01-02")
	}
	return from, to
}

// ── 일기 ──
func (h *Handlers) ListEntries(w http.ResponseWriter, r *http.Request) {
	from, to := period(r)
	out, err := h.diary.List(r.Context(), userID(r), from, to)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handlers) GetEntry(w http.ResponseWriter, r *http.Request) {
	e, err := h.diary.Get(r.Context(), userID(r), r.PathValue("date"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (h *Handlers) SaveEntry(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title string `json:"title"`
		Body  string `json:"body"`
		Mood  int    `json:"mood"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	e := &domain.Entry{Date: r.PathValue("date"), Title: req.Title, Body: req.Body, Mood: req.Mood}
	if err := h.diary.Save(r.Context(), userID(r), e); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (h *Handlers) DeleteEntry(w http.ResponseWriter, r *http.Request) {
	if err := h.diary.Delete(r.Context(), userID(r), r.PathValue("date")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ── 일정 ──
type eventRequest struct {
	Title string `json:"title"`
	Date  string `json:"date"`
	Start string `json:"start"`
	End   string `json:"end"`
	Place string `json:"place"`
	Note  string `json:"note"`
}

func (q eventRequest) event(id string) *domain.Event {
	return &domain.Event{ID: id, Title: q.Title, Date: q.Date, Start: q.Start, End: q.End, Place: q.Place, Note: q.Note}
}

func (h *Handlers) ListEvents(w http.ResponseWriter, r *http.Request) {
	from, to := period(r)
	out, err := h.cal.Range(r.Context(), userID(r), from, to)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handlers) CreateEvent(w http.ResponseWriter, r *http.Request) {
	var req eventRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	e := req.event("")
	if err := h.cal.Create(r.Context(), userID(r), e); err != nil {
		writeError(w, err)
		return
	}
	e.OwnerID, e.Source = userID(r), "mine"
	writeJSON(w, http.StatusCreated, e)
}

func (h *Handlers) UpdateEvent(w http.ResponseWriter, r *http.Request) {
	var req eventRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	e := req.event(r.PathValue("id"))
	if err := h.cal.Update(r.Context(), userID(r), e); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, e)
}

func (h *Handlers) DeleteEvent(w http.ResponseWriter, r *http.Request) {
	if err := h.cal.Delete(r.Context(), userID(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) SetDone(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Done bool `json:"done"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := h.cal.SetDone(r.Context(), userID(r), r.PathValue("id"), req.Done); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Invite(w http.ResponseWriter, r *http.Request) {
	if err := h.cal.Invite(r.Context(), userID(r), r.PathValue("id"), r.PathValue("friend")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Uninvite(w http.ResponseWriter, r *http.Request) {
	if err := h.cal.Uninvite(r.Context(), userID(r), r.PathValue("id"), r.PathValue("friend")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Respond(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := h.cal.Respond(r.Context(), userID(r), r.PathValue("id"), req.Status); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) Invitations(w http.ResponseWriter, r *http.Request) {
	out, err := h.cal.Invitations(r.Context(), userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

// ── 친구 ──
func (h *Handlers) ListFriends(w http.ResponseWriter, r *http.Request) {
	out, err := h.friends.List(r.Context(), userID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *Handlers) RequestFriend(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := h.friends.Request(r.Context(), userID(r), req.Email); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) AcceptFriend(w http.ResponseWriter, r *http.Request) {
	if err := h.friends.Accept(r.Context(), userID(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) RemoveFriend(w http.ResponseWriter, r *http.Request) {
	if err := h.friends.Remove(r.Context(), userID(r), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handlers) ShareCalendar(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Share bool `json:"share"`
	}
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, err)
		return
	}
	if err := h.friends.ShareCalendar(r.Context(), userID(r), r.PathValue("id"), req.Share); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
