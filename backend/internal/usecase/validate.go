package usecase

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rasz60/daypad/backend/internal/domain"
)

func invalid(format string, args ...any) error {
	return fmt.Errorf(format+": %w", append(args, domain.ErrInvalidInput)...)
}

// validDate 는 YYYY-MM-DD 인지 본다.
func validDate(s string) error {
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return invalid("날짜는 YYYY-MM-DD 형식이어야 해요")
	}
	return nil
}

// validTime 은 비어 있거나 HH:MM 인지 본다.
func validTime(s string) error {
	if s == "" {
		return nil
	}
	if _, err := time.Parse("15:04", s); err != nil {
		return invalid("시간은 HH:MM 형식이어야 해요")
	}
	return nil
}

func maxRunes(label, s string, n int) error {
	if utf8.RuneCountInString(s) > n {
		return invalid("%s 은(는) %d자까지 쓸 수 있어요", label, n)
	}
	return nil
}

// checkRange 는 조회 기간을 본다. 최대 400일 (한 해 + 여유).
func checkRange(from, to string) error {
	if err := validDate(from); err != nil {
		return err
	}
	if err := validDate(to); err != nil {
		return err
	}
	f, _ := time.Parse("2006-01-02", from)
	t, _ := time.Parse("2006-01-02", to)
	if t.Before(f) {
		return invalid("끝 날짜가 시작 날짜보다 빨라요")
	}
	if t.Sub(f) > 400*24*time.Hour {
		return invalid("한 번에 400일까지만 볼 수 있어요")
	}
	return nil
}

func normalizeEvent(e *domain.Event) error {
	e.Title = strings.TrimSpace(e.Title)
	if e.Title == "" {
		return invalid("일정 제목을 적어 주세요")
	}
	if err := maxRunes("제목", e.Title, 100); err != nil {
		return err
	}
	if err := validDate(e.Date); err != nil {
		return err
	}
	if err := validTime(e.Start); err != nil {
		return err
	}
	if err := validTime(e.End); err != nil {
		return err
	}
	if e.Start != "" && e.End != "" && e.End < e.Start {
		return invalid("끝 시간이 시작 시간보다 빨라요")
	}
	if e.Start == "" && e.End != "" {
		return invalid("끝 시간만 있을 수 없어요")
	}
	if err := maxRunes("장소", e.Place, 100); err != nil {
		return err
	}
	return maxRunes("메모", e.Note, 1000)
}

func normalizeEntry(e *domain.Entry) error {
	if err := validDate(e.Date); err != nil {
		return err
	}
	if e.Mood < 1 || e.Mood > 3 {
		return invalid("기분은 1(잔불) · 2(보통) · 3(활활) 중 하나예요")
	}
	e.Title = strings.TrimSpace(e.Title)
	if err := maxRunes("제목", e.Title, 100); err != nil {
		return err
	}
	if strings.TrimSpace(e.Body) == "" && e.Title == "" {
		return invalid("제목이나 본문을 적어 주세요")
	}
	return maxRunes("본문", e.Body, 5000)
}

func forbidden(msg string) error { return fmt.Errorf("%s: %w", msg, domain.ErrForbidden) }
