package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/quotient52/q-reminder/internal/model"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "q-reminder-test.db"))
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

func testNow() time.Time {
	return time.Date(2026, time.March, 12, 10, 0, 0, 0, time.Local)
}

func TestSeedCategories(t *testing.T) {
	s := newTestStore(t)
	cats, err := s.Categories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(cats) != 3 {
		t.Fatalf("got %d categories, want 3", len(cats))
	}
}

func TestTaskCRUDAndSubtasks(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	cats, _ := s.Categories(ctx)
	catID := cats[0].ID
	due := testNow().Add(2 * time.Hour)

	task := &model.Task{
		Title:      "Prepare quarterly report",
		Notes:      "**Important**\n\n- numbers\n- slides",
		CategoryID: &catID,
		Priority:   model.PriorityHigh,
		DueAt:      &due,
		Recurrence: model.RecurrenceWeekly,
		Subtasks: []model.Subtask{
			{Title: "Collect numbers", Done: true},
			{Title: "Build slides"},
			{Title: "   "},
		},
	}
	if err := s.CreateTask(ctx, task); err != nil {
		t.Fatalf("create: %v", err)
	}
	if task.ID == 0 {
		t.Fatal("expected an assigned id")
	}

	got, err := s.GetTask(ctx, task.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Title != task.Title || got.CategoryName != cats[0].Name {
		t.Fatalf("unexpected task: %+v", got)
	}
	if len(got.Subtasks) != 2 {
		t.Fatalf("got %d subtasks, want 2", len(got.Subtasks))
	}
	if done, total := got.SubtaskProgress(); done != 1 || total != 2 {
		t.Fatalf("progress = %d/%d, want 1/2", done, total)
	}

	got.Title = "Prepare Q1 report"
	got.Priority = model.PriorityUrgent
	if err := s.UpdateTask(ctx, &got); err != nil {
		t.Fatalf("update: %v", err)
	}
	got, _ = s.GetTask(ctx, task.ID)
	if got.Title != "Prepare Q1 report" || got.Priority != model.PriorityUrgent {
		t.Fatalf("update not applied: %+v", got)
	}

	listed, err := s.ListTasks(ctx, Filter{View: ViewAll, Now: testNow()})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 1 || len(listed[0].Subtasks) != 2 {
		t.Fatalf("list = %+v", listed)
	}

	filtered, err := s.ListTasks(ctx, Filter{View: ViewAll, Search: "slides", Now: testNow()})
	if err != nil {
		t.Fatal(err)
	}
	if len(filtered) != 1 {
		t.Fatalf("search returned %d tasks, want 1", len(filtered))
	}
	if filtered, _ = s.ListTasks(ctx, Filter{View: ViewAll, Search: "missing", Now: testNow()}); len(filtered) != 0 {
		t.Fatalf("search returned unexpected %d tasks", len(filtered))
	}

	if err := s.DeleteTask(ctx, task.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetTask(ctx, task.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestCollectDueOneOffAndRecurring(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	now := testNow()

	oneOffDue := now.Add(-2 * time.Hour)
	oneOff := &model.Task{Title: "One off", DueAt: &oneOffDue, Priority: model.PriorityNormal}
	if err := s.CreateTask(ctx, oneOff); err != nil {
		t.Fatal(err)
	}

	dailyDue := time.Date(2026, time.March, 10, 9, 0, 0, 0, time.Local)
	daily := &model.Task{
		Title: "Daily stand-up", DueAt: &dailyDue,
		Recurrence: model.RecurrenceDaily, Priority: model.PriorityHigh,
	}
	if err := s.CreateTask(ctx, daily); err != nil {
		t.Fatal(err)
	}

	events, err := s.CollectDue(ctx, now)
	if err != nil {
		t.Fatalf("collect due: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("got %d due events, want 2", len(events))
	}
	for _, ev := range events {
		switch ev.Task.Title {
		case "One off":
			if ev.Occurrences != 1 {
				t.Fatalf("one-off occurrences = %d, want 1", ev.Occurrences)
			}
		case "Daily stand-up":
			if ev.Occurrences != 3 {
				t.Fatalf("daily occurrences = %d, want 3", ev.Occurrences)
			}
		default:
			t.Fatalf("unexpected event %q", ev.Task.Title)
		}
	}

	gotOne, _ := s.GetTask(ctx, oneOff.ID)
	if gotOne.NotifiedAt == nil {
		t.Fatal("one-off reminder should be marked notified")
	}
	gotDaily, _ := s.GetTask(ctx, daily.ID)
	wantNext := time.Date(2026, time.March, 13, 9, 0, 0, 0, time.Local)
	if gotDaily.DueAt == nil || !gotDaily.DueAt.Equal(wantNext) {
		t.Fatalf("next due = %v, want %v", gotDaily.DueAt, wantNext)
	}
	if gotDaily.NotifiedAt != nil || gotDaily.MissedCount != 3 {
		t.Fatalf("daily state: notified=%v missed=%d", gotDaily.NotifiedAt, gotDaily.MissedCount)
	}

	events, err = s.CollectDue(ctx, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("expected no duplicate due events, got %d", len(events))
	}
}

func TestSnoozeTask(t *testing.T) {
	s := newTestStore(t)
	ctx := context.Background()
	now := testNow()
	due := now.Add(-time.Hour)
	task := &model.Task{Title: "Call back", DueAt: &due}
	if err := s.CreateTask(ctx, task); err != nil {
		t.Fatal(err)
	}
	if _, err := s.CollectDue(ctx, now); err != nil {
		t.Fatal(err)
	}
	until := now.Add(10 * time.Minute)
	if err := s.SnoozeTask(ctx, task.ID, until); err != nil {
		t.Fatal(err)
	}
	got, _ := s.GetTask(ctx, task.ID)
	if got.NotifiedAt != nil || got.DueAt == nil || !got.DueAt.Equal(until) {
		t.Fatalf("snooze state: %+v", got)
	}
}
