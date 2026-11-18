package domain

import (
	"context"
	"time"
)

// User 는 마이데이의 프로필이다. id 는 Supabase Auth 의 사용자 id(auth.users.id) 와 같다.
type User struct {
	ID          string    `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

type UserRepository interface {
	// Ensure 는 처음 들어온 사용자의 프로필을 만든다. 이미 있으면 이메일만 맞춘다.
	Ensure(ctx context.Context, id, email, displayName string) error
	UpdateName(ctx context.Context, id, displayName string) error
	FindByID(ctx context.Context, id string) (*User, error)
	// FindByEmail 은 친구 신청에 쓴다. 없으면 ErrNotFound
	FindByEmail(ctx context.Context, email string) (*User, error)
}

// Entry 는 하루 한 편의 일기다. Date 는 YYYY-MM-DD.
type Entry struct {
	ID        string    `json:"id"`
	Date      string    `json:"date"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Mood      int       `json:"mood"` // 1 잔불, 2 보통, 3 활활
	UpdatedAt time.Time `json:"updated_at"`
}

type EntryRepository interface {
	// Save 는 그 날짜의 일기를 만들거나 덮어쓴다.
	Save(ctx context.Context, userID string, e *Entry) error
	Get(ctx context.Context, userID, date string) (*Entry, error)
	// List 는 [from, to] 날짜 범위(포함)를 최신순으로 돌려준다. 본문은 포함한다.
	List(ctx context.Context, userID, from, to string) ([]Entry, error)
	Delete(ctx context.Context, userID, date string) error
}

// Event 는 캘린더 일정이다. OwnerID 가 내가 아니면 친구에게서 공유받은 일정이다.
type Event struct {
	ID        string `json:"id"`
	OwnerID   string `json:"owner_id"`
	OwnerName string `json:"owner_name"`
	Title     string `json:"title"`
	Date      string `json:"date"`
	Start     string `json:"start,omitempty"` // HH:MM
	End       string `json:"end,omitempty"`
	Place     string `json:"place,omitempty"`
	Note      string `json:"note,omitempty"`
	Done      bool   `json:"done"`
	// Source: mine(내 것) / shared(초대받은 것) / friend(캘린더를 공개한 친구의 것)
	Source string `json:"source"`
	// RSVP 는 shared 일 때 내 응답 (invited / going / declined)
	RSVP string `json:"rsvp,omitempty"`
	// Guests 는 내 일정에 초대한 사람들 (mine 일 때만)
	Guests []Guest `json:"guests,omitempty"`
}

type Guest struct {
	UserID string `json:"user_id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type EventRepository interface {
	Create(ctx context.Context, userID string, e *Event) error
	// Update/Delete 는 내 일정만 바꾼다. 없으면 ErrNotFound
	Update(ctx context.Context, userID string, e *Event) error
	Delete(ctx context.Context, userID, id string) error
	SetDone(ctx context.Context, userID, id string, done bool) error
	// Range 는 [from, to] 의 내 일정 + 초대받은 일정 + 캘린더를 공개한 친구의 일정을 돌려준다.
	Range(ctx context.Context, userID, from, to string) ([]Event, error)
	Invite(ctx context.Context, ownerID, eventID, friendID string) error
	Uninvite(ctx context.Context, ownerID, eventID, friendID string) error
	Respond(ctx context.Context, userID, eventID, status string) error
	// Invitations 는 응답을 기다리는 내게 온 초대
	Invitations(ctx context.Context, userID string) ([]Event, error)
}

// Friend 는 친구 관계 한 건이다.
type Friend struct {
	ID    string `json:"id"` // friendships.id
	User  User   `json:"user"`
	State string `json:"state"` // accepted / incoming(받은 신청) / outgoing(보낸 신청)
	// ShareMine 은 내 일정을 이 친구에게 공개하는지, ShareTheirs 는 이 친구가 내게 공개하는지
	ShareMine   bool `json:"share_mine"`
	ShareTheirs bool `json:"share_theirs"`
}

type FriendRepository interface {
	Request(ctx context.Context, from, to string) error
	Accept(ctx context.Context, userID, friendshipID string) error
	// Remove 는 거절 · 취소 · 친구 끊기를 한꺼번에 처리한다 (관계의 당사자만)
	Remove(ctx context.Context, userID, friendshipID string) error
	List(ctx context.Context, userID string) ([]Friend, error)
	SetShareCalendar(ctx context.Context, userID, friendshipID string, share bool) error
	// AreFriends 는 수락된 친구인지
	AreFriends(ctx context.Context, a, b string) (bool, error)
}
