package store

import (
	"context"
	"testing"
	"time"

	"github.com/quotient52/q-reminder/internal/model"
)

func TestCompleteTaskRecurringAndOneOff(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	now := testNow()

	future := now.Add(8 * time.Hour)
	repeating := &model.Task{Title: "Water plants", DueAt: &future, Recurrence: model.RecurrenceDaily}
	if err := s.CreateTask(ctx, repeating); err != nil {
		t.Fatal(err)
	}
	next, err := s.CompleteTask(ctx, repeating.ID, true, now)
	if err != nil {
		t.Fatal(err)
	}
	want := future.AddDate(0, 0, 1)
	if next == nil || !next.Equal(want) {
		t.Fatalf("next = %v, want %v", next, want)
	}
	got, _ := s.GetTask(ctx, repeating.ID)
	if got.Done {
		t.Fatal("recurring reminder should stay open")
	}
	if got.DueAt == nil || !got.DueAt.Equal(want) {
		t.Fatalf("due = %v, want %v", got.DueAt, want)
	}

	oneOff := &model.Task{Title: "Send invoice", DueAt: &future}
	if err := s.CreateTask(ctx, oneOff); err != nil {
		t.Fatal(err)
	}
	next, err = s.CompleteTask(ctx, oneOff.ID, true, now)
	if err != nil || next != nil {
		t.Fatalf("one-off completion returned %v, %v", next, err)
	}
	got, _ = s.GetTask(ctx, oneOff.ID)
	if !got.Done || got.CompletedAt == nil {
		t.Fatalf("one-off should be completed: %+v", got)
	}
	if _, err := s.CompleteTask(ctx, oneOff.ID, false, now); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetTask(ctx, oneOff.ID)
	if got.Done {
		t.Fatal("reminder should be reopened")
	}
}

func TestStatsAndCategoryDeletion(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	now := testNow()
	cats, _ := s.Categories(ctx)
	catID := cats[0].ID

	today := now.Add(2 * time.Hour)
	overdue := now.Add(-time.Hour)
	for _, task := range []*model.Task{
		{Title: "Today task", DueAt: &today, CategoryID: &catID},
		{Title: "Overdue task", DueAt: &overdue, CategoryID: &catID},
		{Title: "No date task"},
	} {
		if err := s.CreateTask(ctx, task); err != nil {
			t.Fatal(err)
		}
	}

	stats, err := s.Stats(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	// Both the 09:00 overdue task and the 12:00 task fall on the current day,
	// so Today counts them both; Upcoming counts open tasks at/after now.
	if stats.Open != 3 || stats.Today != 2 || stats.Overdue != 1 || stats.Upcoming != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if stats.ByCategory[catID] != 2 {
		t.Fatalf("category count = %d, want 2", stats.ByCategory[catID])
	}

	if err := s.DeleteCategory(ctx, catID); err != nil {
		t.Fatal(err)
	}
	listed, _ := s.ListTasks(ctx, Filter{View: ViewAll, Now: now})
	for _, task := range listed {
		if task.CategoryID != nil {
			t.Fatalf("task %q should be uncategorised", task.Title)
		}
	}
}

func TestSettingsRoundTrip(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	if got := s.Setting(ctx, "theme", "dark"); got != "dark" {
		t.Fatalf("fallback = %q", got)
	}
	if err := s.SetSetting(ctx, "theme", "light"); err != nil {
		t.Fatal(err)
	}
	if got := s.Setting(ctx, "theme", "dark"); got != "light" {
		t.Fatalf("setting = %q, want light", got)
	}
	if err := s.SetBoolSetting(ctx, "auto_check", true); err != nil {
		t.Fatal(err)
	}
	if !s.BoolSetting(ctx, "auto_check", false) {
		t.Fatal("expected true")
	}
}

func TestDueDateChangeRearmsNotification(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	now := testNow()
	due := now.Add(-time.Hour)
	task := &model.Task{Title: "Renew passport", DueAt: &due}
	if err := s.CreateTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CollectDue(ctx, now); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetTask(ctx, task.ID)
	if got.NotifiedAt == nil {
		t.Fatal("expected notified marker")
	}

	newDue := now.Add(48 * time.Hour)
	got.DueAt = &newDue
	if err := s.UpdateTask(ctx, &got); err != nil {
		t.Fatal(err)
	}
	got, _ = s.GetTask(ctx, task.ID)
	if got.NotifiedAt != nil {
		t.Fatal("changing the due date should re-arm the notification")
	}
}
