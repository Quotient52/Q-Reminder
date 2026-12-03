// Package recur implements the repeating-reminder schedule maths.
//
// All calculations use the location of the supplied due time, so a reminder
// set for 09:00 keeps firing at 09:00 local time across daylight-saving
// changes (AddDate preserves the wall-clock time).
package recur

import (
	"time"

	"github.com/quotient52/q-reminder/internal/model"
)

// NextAfter advances a recurrence until the result is strictly after the
// supplied "after" time. It is used by the scheduler and by the offline
// catch-up logic.
//
// The returned count is the number of scheduled occurrences at or before
// "after" (the first one included), which is useful for reporting how many
// times a reminder was missed while the computer was off. A zero count means
// no occurrence was processed (for example the due time is still in the
// future, or the reminder does not repeat).
func NextAfter(due time.Time, r model.Recurrence, after time.Time) (time.Time, int) {
	if r != model.RecurrenceDaily && r != model.RecurrenceWeekly {
		return time.Time{}, 0
	}
	if due.After(after) {
		return due, 0
	}

	next := due
	missed := 0
	for !next.After(after) {
		missed++
		next = add(next, r)
		// Defensive guard against an invalid repetition value causing an
		// infinite loop.
		if missed > 100000 {
			break
		}
	}
	return next, missed
}

// NextCompletion returns the next occurrence after a task is completed.
// Completion always moves at least one interval forward, even when the user
// finishes a reminder early. If the task was completed late, the function
// skips over occurrences that are already in the past.
func NextCompletion(due time.Time, r model.Recurrence, now time.Time) (time.Time, int) {
	if r != model.RecurrenceDaily && r != model.RecurrenceWeekly {
		return time.Time{}, 0
	}

	next := add(due, r)
	skipped := 1
	for next.Before(now) {
		next = add(next, r)
		skipped++
		if skipped > 100000 {
			break
		}
	}
	return next, skipped
}

func add(t time.Time, r model.Recurrence) time.Time {
	switch r {
	case model.RecurrenceDaily:
		return t.AddDate(0, 0, 1)
	case model.RecurrenceWeekly:
		return t.AddDate(0, 0, 7)
	default:
		return t
	}
}
