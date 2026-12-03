package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/quotient52/q-reminder/internal/model"
	"github.com/quotient52/q-reminder/internal/recur"
)

// DueEvent describes a reminder that fired. DueAt is the occurrence that was
// scheduled (not the new, advanced due date of a repeating reminder).
type DueEvent struct {
	Task        model.Task
	DueAt       time.Time
	Occurrences int
}

// CollectDue finds every open reminder whose due time has passed and that has
// not been notified yet, then transitions it:
//
//   - one-off reminders are marked notified and stay overdue in the list;
//   - repeating reminders are advanced to their next future occurrence and
//     their missed counter is incremented.
//
// It is used both by the startup offline catch-up and by the live scheduler.
func (s *Store) CollectDue(ctx context.Context, now time.Time) ([]DueEvent, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("process due reminders: %w", err)
	}
	defer tx.Rollback()

	rows, err := tx.QueryContext(ctx,
		`SELECT `+taskColumns+` FROM tasks t
		 LEFT JOIN categories c ON c.id = t.category_id
		 WHERE t.done=0 AND t.due_at IS NOT NULL AND t.due_at <= ? AND t.notified_at IS NULL
		 ORDER BY t.due_at ASC`, now.Unix())
	if err != nil {
		return nil, fmt.Errorf("find due reminders: %w", err)
	}

	var events []DueEvent
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan due reminder: %w", err)
		}
		if t.DueAt == nil {
			continue
		}
		events = append(events, DueEvent{Task: t, DueAt: *t.DueAt, Occurrences: 1})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	for i := range events {
		ev := &events[i]
		advanced := false
		if ev.Task.IsRecurring() {
			next, missed := recur.NextAfter(ev.DueAt, ev.Task.Recurrence, now)
			if !next.IsZero() && missed > 0 {
				ev.Occurrences = missed
				if _, err := tx.ExecContext(ctx,
					`UPDATE tasks SET due_at=?, notified_at=NULL,
						missed_count=missed_count+?, updated_at=? WHERE id=?`,
					next.Unix(), missed, now.Unix(), ev.Task.ID); err != nil {
					return nil, fmt.Errorf("reschedule reminder: %w", err)
				}
				advanced = true
			}
		}
		if !advanced {
			if _, err := tx.ExecContext(ctx,
				`UPDATE tasks SET notified_at=? WHERE id=?`, now.Unix(), ev.Task.ID); err != nil {
				return nil, fmt.Errorf("mark reminder notified: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("process due reminders: %w", err)
	}
	return events, nil
}

// CompleteTask marks a reminder done. Repeating reminders stay open and are
// advanced to their next occurrence instead; the returned time is that next
// occurrence (nil for one-off reminders).
func (s *Store) CompleteTask(ctx context.Context, id int64, done bool, now time.Time) (*time.Time, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("complete reminder: %w", err)
	}
	defer tx.Rollback()

	var due sql.NullInt64
	var rec string
	if err := tx.QueryRowContext(ctx,
		`SELECT due_at, recurrence FROM tasks WHERE id=?`, id).Scan(&due, &rec); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	recurrence := model.ParseRecurrence(rec)
	if done && due.Valid && (recurrence == model.RecurrenceDaily || recurrence == model.RecurrenceWeekly) {
		next, _ := recur.NextCompletion(time.Unix(due.Int64, 0).Local(), recurrence, now)
		if _, err := tx.ExecContext(ctx,
			`UPDATE tasks SET due_at=?, notified_at=NULL, done=0, completed_at=NULL,
				updated_at=? WHERE id=?`, next.Unix(), now.Unix(), id); err != nil {
			return nil, fmt.Errorf("advance repeating reminder: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return nil, err
		}
		return &next, nil
	}

	if done {
		_, err = tx.ExecContext(ctx,
			`UPDATE tasks SET done=1, completed_at=?, updated_at=? WHERE id=?`,
			now.Unix(), now.Unix(), id)
	} else {
		_, err = tx.ExecContext(ctx,
			`UPDATE tasks SET done=0, completed_at=NULL, updated_at=? WHERE id=?`,
			now.Unix(), id)
	}
	if err != nil {
		return nil, fmt.Errorf("complete reminder: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return nil, nil
}

// SnoozeTask moves an open reminder to a new due time and re-arms its alert.
func (s *Store) SnoozeTask(ctx context.Context, id int64, until time.Time) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.ExecContext(ctx,
		`UPDATE tasks SET due_at=?, notified_at=NULL, done=0, completed_at=NULL, updated_at=?
		 WHERE id=?`, until.Unix(), time.Now().Unix(), id)
	if err != nil {
		return fmt.Errorf("snooze reminder: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ClearCompleted deletes all completed (non-repeating) reminders.
func (s *Store) ClearCompleted(ctx context.Context) (int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.ExecContext(ctx, `DELETE FROM tasks WHERE done=1`)
	if err != nil {
		return 0, fmt.Errorf("clear completed reminders: %w", err)
	}
	n, _ := res.RowsAffected()
	return n, nil
}

// SearchSuggestions returns distinct titles matching q, used for lightweight
// future autocomplete support.
func (s *Store) SearchSuggestions(ctx context.Context, q string, limit int) ([]string, error) {
	if strings.TrimSpace(q) == "" {
		return nil, nil
	}
	if limit <= 0 {
		limit = 8
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT title FROM tasks WHERE title LIKE ? ESCAPE '\'
		 ORDER BY updated_at DESC LIMIT ?`, likePattern(q), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			return nil, err
		}
		out = append(out, title)
	}
	return out, rows.Err()
}
