package tasks

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	database "github.com/luis-octavius/akrasia/internal/db/out"
)

// historyOn records a completion straight on a date, so tests can reach
// months and years other than the current one.
func historyOn(t *testing.T, tkm *TaskManager, id interface{}, date, notes string) {
	t.Helper()
	_, err := tkm.Queries.AddTodoHistoryOn(context.Background(), database.AddTodoHistoryOnParams{
		ID:          uuid.New(),
		TodoID:      id,
		Date:        date,
		Completed:   sql.NullBool{Bool: true, Valid: true},
		CompletedAt: sql.NullTime{Time: time.Now(), Valid: true},
		Notes:       sql.NullString{String: notes, Valid: notes != ""},
	})
	if err != nil {
		t.Fatalf("AddTodoHistoryOn(%s) error = %v", date, err)
	}
}

func TestYearReviewCountsCompletions(t *testing.T) {
	tkm, _ := newTestTaskManager(t)
	ctx := context.Background()
	year := time.Now().Year()

	read := addTestTodo(t, tkm, "read", "medium", true)
	addTestTodo(t, tkm, "taxes", "high", false)

	if _, err := tkm.Complete(ctx, "read", "chapter 3"); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if _, err := tkm.Complete(ctx, "taxes", ""); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	historyOn(t, tkm, read.ID, fmt.Sprintf("%d-03-10", year), "")

	r, err := tkm.YearReview(ctx, year)
	if err != nil {
		t.Fatalf("YearReview() error = %v", err)
	}
	if r.Total != 3 || r.ActiveDays != 2 {
		t.Fatalf("expected 3 completions on 2 days, got %d on %d", r.Total, r.ActiveDays)
	}
	if r.ByRecurrence[RecurDaily] != 2 || r.ByRecurrence[RecurNone] != 1 {
		t.Fatalf("unexpected recurrence breakdown: %v", r.ByRecurrence)
	}
	if len(r.Notes) != 1 || r.Notes[0].Name != "read" || r.Notes[0].Notes != "chapter 3" {
		t.Fatalf("expected the chapter 3 note, got %+v", r.Notes)
	}
}

func TestYearReviewIncludesDeletedTasks(t *testing.T) {
	tkm, _ := newTestTaskManager(t)
	ctx := context.Background()
	year := time.Now().Year()

	addTestTodo(t, tkm, "gym", "medium", true)
	if _, err := tkm.Complete(ctx, "gym", "legs day"); err != nil {
		t.Fatalf("Complete() error = %v", err)
	}
	if _, err := tkm.DeleteByName(ctx, "gym"); err != nil {
		t.Fatalf("DeleteByName() error = %v", err)
	}

	// the task is gone from every day-to-day view…
	if _, err := tkm.FindTodo(ctx, "gym"); !errors.Is(err, ErrTodoNotFound) {
		t.Fatalf("expected the task to be gone, got %v", err)
	}
	if todos, err := tkm.ListTodos(ctx, ""); err != nil || len(todos) != 0 {
		t.Fatalf("expected no tasks listed, got %v, %v", todos, err)
	}

	// …but its completion still shows in the year, marked as deleted
	r, err := tkm.YearReview(ctx, year)
	if err != nil {
		t.Fatalf("YearReview() error = %v", err)
	}
	if r.Total != 1 || r.DeletedTasks != 1 || len(r.Entries) != 1 {
		t.Fatalf("expected the deleted task's completion, got %+v", r)
	}
	if !r.Entries[0].Deleted || r.Entries[0].Name != "gym" || r.Entries[0].Notes != "legs day" {
		t.Fatalf("unexpected entry: %+v", r.Entries[0])
	}

	// and its name is free to be reused
	if _, err := tkm.AddTodo(ctx, NewTodo{Name: "gym", ExpiresAt: time.Now().Add(24 * time.Hour)}); err != nil {
		t.Fatalf("recreating a deleted task's name should work, got %v", err)
	}
}

func TestYearReviewStaysInItsYear(t *testing.T) {
	tkm, _ := newTestTaskManager(t)
	ctx := context.Background()
	year := time.Now().Year()

	read := addTestTodo(t, tkm, "read", "medium", true)
	historyOn(t, tkm, read.ID, fmt.Sprintf("%d-12-31", year), "new year's eve")
	historyOn(t, tkm, read.ID, fmt.Sprintf("%d-01-01", year-1), "last year")

	r, err := tkm.YearReview(ctx, year)
	if err != nil {
		t.Fatalf("YearReview(%d) error = %v", year, err)
	}
	if r.Total != 1 || r.Entries[0].Date != fmt.Sprintf("%d-12-31", year) {
		t.Fatalf("expected only this year's completion, got %+v", r.Entries)
	}

	r, err = tkm.YearReview(ctx, year-1)
	if err != nil {
		t.Fatalf("YearReview(%d) error = %v", year-1, err)
	}
	if r.Total != 1 || r.Entries[0].Notes != "last year" {
		t.Fatalf("expected only last year's completion, got %+v", r.Entries)
	}
}

func TestYearReviewRejectsBadYears(t *testing.T) {
	tkm, _ := newTestTaskManager(t)
	for _, year := range []int{0, -1, 10000} {
		if _, err := tkm.YearReview(context.Background(), year); !errors.Is(err, ErrInvalidInput) {
			t.Fatalf("YearReview(%d) should fail with ErrInvalidInput, got %v", year, err)
		}
	}
}

func TestReviewMonthsAndBreakdown(t *testing.T) {
	entry := func(date, rec string) ReviewEntry {
		return ReviewEntry{Date: date, Name: "x", Recurrence: rec}
	}
	r := YearReview{
		Year: 2026,
		Entries: []ReviewEntry{
			entry("2026-01-05", RecurDaily),
			entry("2026-01-20", RecurDaily),
			entry("2026-03-02", RecurWeekly),
			entry("2026-11-30", RecurNone),
		},
		ByRecurrence: map[string]int{RecurDaily: 2, RecurWeekly: 1, RecurNone: 1},
	}

	months := r.Months()
	if len(months) != 3 || months[0].Month != time.January || months[1].Month != time.March || months[2].Month != time.November {
		t.Fatalf("unexpected months: %+v", months)
	}
	if len(months[0].Entries) != 2 || len(months[1].Entries) != 1 {
		t.Fatalf("unexpected grouping: %+v", months)
	}

	if got := r.Breakdown(); got == "" {
		t.Fatal("breakdown should list every kind present")
	}
}
