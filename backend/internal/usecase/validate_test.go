package usecase

import (
	"errors"
	"testing"

	"github.com/rasz60/daypad/backend/internal/domain"
)

func TestNormalizeEvent(t *testing.T) {
	ok := domain.Event{Title: " 점심 ", Date: "2026-11-17", Start: "12:00", End: "13:00"}
	if err := normalizeEvent(&ok); err != nil || ok.Title != "점심" {
		t.Fatalf("정상 일정이 거절됨: %v (%q)", err, ok.Title)
	}
	bad := []domain.Event{
		{Title: "", Date: "2026-11-17"},
		{Title: "x", Date: "2026-13-40"},
		{Title: "x", Date: "2026-11-17", Start: "25:00"},
		{Title: "x", Date: "2026-11-17", Start: "13:00", End: "12:00"},
		{Title: "x", Date: "2026-11-17", End: "12:00"},
	}
	for i, e := range bad {
		if err := normalizeEvent(&e); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("잘못된 일정 #%d 가 통과함: %v", i, err)
		}
	}
}

func TestNormalizeEntry(t *testing.T) {
	if err := normalizeEntry(&domain.Entry{Date: "2026-11-17", Body: "오늘", Mood: 2}); err != nil {
		t.Fatalf("정상 일기가 거절됨: %v", err)
	}
	for i, e := range []domain.Entry{
		{Date: "2026-11-17", Mood: 0, Body: "x"},
		{Date: "2026-11-17", Mood: 4, Body: "x"},
		{Date: "bad", Mood: 2, Body: "x"},
		{Date: "2026-11-17", Mood: 2},
	} {
		if err := normalizeEntry(&e); !errors.Is(err, domain.ErrInvalidInput) {
			t.Errorf("잘못된 일기 #%d 가 통과함: %v", i, err)
		}
	}
}

func TestCheckRange(t *testing.T) {
	if err := checkRange("2026-11-01", "2026-11-30"); err != nil {
		t.Fatal(err)
	}
	if checkRange("2026-11-30", "2026-11-01") == nil || checkRange("2025-01-01", "2026-11-30") == nil {
		t.Fatal("거꾸로 된 기간 · 너무 긴 기간이 통과함")
	}
}
