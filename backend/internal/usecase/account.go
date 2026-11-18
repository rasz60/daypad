package usecase

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/rasz60/daypad/backend/internal/domain"
)

// Account 는 로그인한 사용자의 프로필을 다룬다. 로그인 자체는 ae:p 포털(Supabase Auth)이 한다.
type Account struct {
	users domain.UserRepository
	known sync.Map // 이 프로세스에서 프로필을 이미 확인한 사용자 id
}

func NewAccount(users domain.UserRepository) *Account { return &Account{users: users} }

// Ensure 는 처음 들어온 사용자의 프로필을 만든다. 한 번 확인한 id 는 기억해 요청마다 DB 를 부르지 않는다.
func (a *Account) Ensure(ctx context.Context, userID, email string) error {
	if _, ok := a.known.Load(userID); ok {
		return nil
	}
	name := strings.SplitN(email, "@", 2)[0]
	if name == "" {
		name = "user"
	}
	if err := a.users.Ensure(ctx, userID, strings.ToLower(email), name); err != nil {
		return err
	}
	a.known.Store(userID, struct{}{})
	return nil
}

func (a *Account) Me(ctx context.Context, userID string) (*domain.User, error) {
	return a.users.FindByID(ctx, userID)
}

func (a *Account) Rename(ctx context.Context, userID, name string) (*domain.User, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 30 {
		return nil, fmt.Errorf("이름은 1~30자로 적어 주세요: %w", domain.ErrInvalidInput)
	}
	if err := a.users.UpdateName(ctx, userID, name); err != nil {
		return nil, err
	}
	return a.users.FindByID(ctx, userID)
}
