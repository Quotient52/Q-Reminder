package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/quotient52/q-reminder/internal/model"
)

// View selects the primary reminder list shown in the sidebar.
type View int

const (
	ViewAll View = iota
	ViewToday
	ViewUpcoming
	ViewOverdue
	ViewDone
)

// Filter describes a reminder list query.
type Filter struct {
	View       View
	CategoryID int64 // zero means all categories
	Search     string
	Now        time.Time
}

// Stats contains the counters shown in the sidebar.
type Stats struct {
	Open       int
	Today      int
	Upcoming   int
	Overdue    int
	Done       int
	ByCategory map[int64]int
}

const taskColumns = `t.id, t.title, t.notes, t.category_id, t.priority, t.due_at,
	t.recurrence, t.done, t.completed_at, t.notified_at, t.missed_count,
	t.created_at, t.updated_at, COALESCE(c.name, ''), COALESCE(c.color, '#7C5CFF')`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTask(sc rowScanner) (model.Task, error) {
	var (
		t                                    model.Task
		categoryID, due, completed, notified sql.NullInt64
		priority, done                       int
		recurrence                           string
		created, updated                     int64
	)
	err := sc.Scan(
		&t.ID, &t.Title, &t.Notes, &categoryID, &priority, &due,
		&recurrence, &done, &completed, &notified, &t.MissedCount,
		&created, &updated, &t.CategoryName, &t.CategoryColor,
	)
	if err != nil {
		return model.Task{}, err
	}
	if categoryID.Valid {
		id := categoryID.Int64
		t.CategoryID = &id
	}
	t.Priority = model.ParsePriority(priority)
	t.Recurrence = model.ParseRecurrence(recurrence)
	t.Done = done != 0
	t.DueAt = timePtr(due)
	t.CompletedAt = timePtr(completed)
	t.NotifiedAt = timePtr(notified)
	t.CreatedAt = time.Unix(created, 0).Local()
	t.UpdatedAt = time.Unix(updated, 0).Local()
	return t, nil
}

func timePtr(v sql.NullInt64) *time.Time {
	if !v.Valid {
		return nil
	}
	t := time.Unix(v.Int64, 0).Local()
	return &t
}

func unixOrNil(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return t.Unix()
}

func dayBounds(now time.Time) (time.Time, time.Time) {
	y, m, d := now.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	return start, start.AddDate(0, 0, 1)
}

func likePattern(q string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(strings.TrimSpace(q)) + "%"
}

func validateTask(t *model.Task) error {
	t.Title = strings.TrimSpace(t.Title)
	if t.Title == "" {
		return errors.New("reminder title is required")
	}
	if !t.Priority.Valid() {
		t.Priority = model.PriorityNormal
	}
	if !t.Recurrence.Valid() {
		t.Recurrence = model.RecurrenceNone
	}
	return nil
}

func insertSubtasks(ctx context.Context, tx *sql.Tx, taskID int64, subtasks []model.Subtask) error {
	position := 0
	for _, st := range subtasks {
		title := strings.TrimSpace(st.Title)
		if title == "" {
			continue
		}
		done := 0
		if st.Done {
			done = 1
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO subtasks(task_id, title, done, position) VALUES(?,?,?,?)`,
			taskID, title, done, position); err != nil {
			return fmt.Errorf("save subtask: %w", err)
		}
		position++
	}
	return nil
}

// CreateTask inserts a reminder together with its checklist.
func (s *Store) CreateTask(ctx context.Context, t *model.Task) error {
	if err := validateTask(t); err != nil {
		return err
	}
	now := time.Now()
	t.UpdatedAt = now
	if t.CreatedAt.IsZero() {
		t.CreatedAt = now
	}
	done := 0
	if t.Done {
		done = 1
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("create reminder: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx,
		`INSERT INTO tasks(title, notes, category_id, priority, due_at, recurrence,
			done, completed_at, notified_at, created_at, updated_at)
		 VALUES(?,?,?,?,?,?,?,?,?,?,?)`,
		t.Title, t.Notes, nullableID(t.CategoryID), int(t.Priority), unixOrNil(t.DueAt),
		string(t.Recurrence), done, unixOrNil(t.CompletedAt), nil,
		t.CreatedAt.Unix(), t.UpdatedAt.Unix())
	if err != nil {
		return fmt.Errorf("create reminder: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	if err := insertSubtasks(ctx, tx, id, t.Subtasks); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	t.ID = id
	return nil
}

func nullableID(id *int64) any {
	if id == nil || *id <= 0 {
		return nil
	}
	return *id
}

// UpdateTask updates a reminder and replaces its checklist. If the due date
// changes, the notification marker is cleared so the new time fires again.
func (s *Store) UpdateTask(ctx context.Context, t *model.Task) error {
	if err := validateTask(t); err != nil {
		return err
	}
	if t.ID <= 0 {
		return ErrNotFound
	}
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("update reminder: %w", err)
	}
	defer tx.Rollback()

	var oldDue sql.NullInt64
	if err := tx.QueryRowContext(ctx, `SELECT due_at FROM tasks WHERE id=?`, t.ID).Scan(&oldDue); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	resetNotified := !sameUnix(oldDue, t.DueAt)

	if _, err := tx.ExecContext(ctx,
		`UPDATE tasks SET title=?, notes=?, category_id=?, priority=?, due_at=?,
			recurrence=?, updated_at=?, notified_at=CASE WHEN ? THEN NULL ELSE notified_at END
		 WHERE id=?`,
		t.Title, t.Notes, nullableID(t.CategoryID), int(t.Priority), unixOrNil(t.DueAt),
		string(t.Recurrence), now.Unix(), resetNotified, t.ID); err != nil {
		return fmt.Errorf("update reminder: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM subtasks WHERE task_id=?`, t.ID); err != nil {
		return fmt.Errorf("replace checklist: %w", err)
	}
	if err := insertSubtasks(ctx, tx, t.ID, t.Subtasks); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	t.UpdatedAt = now
	return nil
}

func sameUnix(old sql.NullInt64, due *time.Time) bool {
	if !old.Valid {
		return due == nil || due.IsZero()
	}
	return due != nil && !due.IsZero() && old.Int64 == due.Unix()
}

// DeleteTask removes a reminder and its checklist.
func (s *Store) DeleteTask(ctx context.Context, id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	res, err := s.db.ExecContext(ctx, `DELETE FROM tasks WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete reminder: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
