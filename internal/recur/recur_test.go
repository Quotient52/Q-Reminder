package recur

import (
	"testing"
	"time"

	"github.com/quotient52/q-reminder/internal/model"
)

func local(y int, m time.Month, d, hh, mm int) time.Time {
	return time.Date(y, m, d, hh, mm, 0, 0, time.Local)
}

func TestNextAfterDailyMissed(t *testing.T) {
	due := local(2026, time.March, 10, 9, 0)
	now := local(2026, time.March, 12, 10, 0)

	next, missed := NextAfter(due, model.RecurrenceDaily, now)
	want := local(2026, time.March, 13, 9, 0)
	if !next.Equal(want) {
		t.Fatalf("next = %v, want %v", next, want)
	}
	if missed != 3 {
		t.Fatalf("missed = %d, want 3", missed)
	}
}

func TestNextAfterFutureLeavesUnchanged(t *testing.T) {
	due := local(2026, time.March, 20, 9, 0)
	now := local(2026, time.March, 12, 10, 0)

	next, missed := NextAfter(due, model.RecurrenceWeekly, now)
	if !next.Equal(due) || missed != 0 {
		t.Fatalf("got (%v, %d), want (%v, 0)", next, missed, due)
	}
}

func TestNextAfterWeekly(t *testing.T) {
	due := local(2026, time.March, 1, 18, 30)
	now := local(2026, time.March, 12, 12, 0)

	next, missed := NextAfter(due, model.RecurrenceWeekly, now)
	want := local(2026, time.March, 15, 18, 30)
	if !next.Equal(want) {
		t.Fatalf("next = %v, want %v", next, want)
	}
	if missed != 2 {
		t.Fatalf("missed = %d, want 2", missed)
	}
}

func TestNextAfterNone(t *testing.T) {
	due := local(2026, time.March, 10, 9, 0)
	next, missed := NextAfter(due, model.RecurrenceNone, local(2026, time.March, 12, 9, 0))
	if !next.IsZero() || missed != 0 {
		t.Fatalf("got (%v, %d), want zero values", next, missed)
	}
}

func TestNextCompletionEarly(t *testing.T) {
	due := local(2026, time.March, 12, 18, 0)
	now := local(2026, time.March, 12, 10, 0)

	next, skipped := NextCompletion(due, model.RecurrenceDaily, now)
	want := local(2026, time.March, 13, 18, 0)
	if !next.Equal(want) {
		t.Fatalf("next = %v, want %v", next, want)
	}
	if skipped != 1 {
		t.Fatalf("skipped = %d, want 1", skipped)
	}
}

func TestNextCompletionLate(t *testing.T) {
	due := local(2026, time.March, 10, 9, 0)
	now := local(2026, time.March, 12, 10, 0)

	next, skipped := NextCompletion(due, model.RecurrenceDaily, now)
	want := local(2026, time.March, 13, 9, 0)
	if !next.Equal(want) {
		t.Fatalf("next = %v, want %v", next, want)
	}
	if skipped != 3 {
		t.Fatalf("skipped = %d, want 3", skipped)
	}
}
