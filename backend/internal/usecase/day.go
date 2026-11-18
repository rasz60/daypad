package usecase

import (
	"context"
	"strings"

	"github.com/rasz60/daypad/backend/internal/domain"
)

// Diary 는 하루 한 편 일기를 다룬다. 첫 버전은 본인만 본다.
type Diary struct{ entries domain.EntryRepository }

func NewDiary(r domain.EntryRepository) *Diary { return &Diary{entries: r} }

func (d *Diary) Save(ctx context.Context, userID string, e *domain.Entry) error {
	if err := normalizeEntry(e); err != nil {
		return err
	}
	return d.entries.Save(ctx, userID, e)
}

func (d *Diary) Get(ctx context.Context, userID, date string) (*domain.Entry, error) {
	if err := validDate(date); err != nil {
		return nil, err
	}
	return d.entries.Get(ctx, userID, date)
}

func (d *Diary) List(ctx context.Context, userID, from, to string) ([]domain.Entry, error) {
	if err := checkRange(from, to); err != nil {
		return nil, err
	}
	return d.entries.List(ctx, userID, from, to)
}

func (d *Diary) Delete(ctx context.Context, userID, date string) error {
	if err := validDate(date); err != nil {
		return err
	}
	return d.entries.Delete(ctx, userID, date)
}

// Calendar 는 일정과 공유(초대 · 응답)를 다룬다.
type Calendar struct {
	events  domain.EventRepository
	friends domain.FriendRepository
}

func NewCalendar(e domain.EventRepository, f domain.FriendRepository) *Calendar {
	return &Calendar{events: e, friends: f}
}

func (c *Calendar) Create(ctx context.Context, userID string, e *domain.Event) error {
	if err := normalizeEvent(e); err != nil {
		return err
	}
	return c.events.Create(ctx, userID, e)
}

func (c *Calendar) Update(ctx context.Context, userID string, e *domain.Event) error {
	if err := normalizeEvent(e); err != nil {
		return err
	}
	return c.events.Update(ctx, userID, e)
}

func (c *Calendar) Delete(ctx context.Context, userID, id string) error {
	return c.events.Delete(ctx, userID, id)
}

func (c *Calendar) SetDone(ctx context.Context, userID, id string, done bool) error {
	return c.events.SetDone(ctx, userID, id, done)
}

func (c *Calendar) Range(ctx context.Context, userID, from, to string) ([]domain.Event, error) {
	if err := checkRange(from, to); err != nil {
		return nil, err
	}
	return c.events.Range(ctx, userID, from, to)
}

// Invite 는 내 일정을 친구에게 보낸다. 수락된 친구에게만 보낼 수 있다.
func (c *Calendar) Invite(ctx context.Context, userID, eventID, friendID string) error {
	if friendID == userID {
		return invalid("나에게는 초대를 보낼 수 없어요")
	}
	ok, err := c.friends.AreFriends(ctx, userID, friendID)
	if err != nil {
		return err
	}
	if !ok {
		return forbidden("친구에게만 일정을 보낼 수 있어요")
	}
	return c.events.Invite(ctx, userID, eventID, friendID)
}

func (c *Calendar) Uninvite(ctx context.Context, userID, eventID, friendID string) error {
	return c.events.Uninvite(ctx, userID, eventID, friendID)
}

// Respond 는 초대에 참석 / 불참으로 답한다.
func (c *Calendar) Respond(ctx context.Context, userID, eventID, status string) error {
	if status != "going" && status != "declined" {
		return invalid("응답은 going(참석) 또는 declined(불참)이에요")
	}
	return c.events.Respond(ctx, userID, eventID, status)
}

func (c *Calendar) Invitations(ctx context.Context, userID string) ([]domain.Event, error) {
	return c.events.Invitations(ctx, userID)
}

// Friends 는 친구 신청 · 수락 · 공개 설정을 다룬다.
type Friends struct {
	users   domain.UserRepository
	friends domain.FriendRepository
}

func NewFriends(u domain.UserRepository, f domain.FriendRepository) *Friends {
	return &Friends{users: u, friends: f}
}

func (f *Friends) List(ctx context.Context, userID string) ([]domain.Friend, error) {
	return f.friends.List(ctx, userID)
}

// Request 는 이메일로 친구 신청을 보낸다. 가입자가 아니면 "찾을 수 없어요".
func (f *Friends) Request(ctx context.Context, userID, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(email, "@") {
		return invalid("이메일 주소를 적어 주세요")
	}
	target, err := f.users.FindByEmail(ctx, email)
	if err != nil {
		return err
	}
	if target.ID == userID {
		return invalid("나에게는 신청할 수 없어요")
	}
	return f.friends.Request(ctx, userID, target.ID)
}

func (f *Friends) Accept(ctx context.Context, userID, id string) error {
	return f.friends.Accept(ctx, userID, id)
}

func (f *Friends) Remove(ctx context.Context, userID, id string) error {
	return f.friends.Remove(ctx, userID, id)
}

func (f *Friends) ShareCalendar(ctx context.Context, userID, id string, share bool) error {
	return f.friends.SetShareCalendar(ctx, userID, id, share)
}
