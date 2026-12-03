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

// GetTask loads one reminder including its checklist.
func (s *Store) GetTask(ctx context.Context, id int64) (model.Task, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT `+taskColumns+` FROM tasks t
		 LEFT JOIN categories c ON c.id = t.category_id
		 WHERE t.id = ?`, id)
	t, err := scanTask(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Task{}, ErrNotFound
		}
		return model.Task{}, fmt.Errorf("load reminder: %w", err)
	}
	subs, err := s.subtasksFor(ctx, id)
	if err != nil {
		return model.Task{}, err
	}
	t.Subtasks = subs
	return t, nil
}

func (s *Store) subtasksFor(ctx context.Context, taskID int64) ([]model.Subtask, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, task_id, title, done, position FROM subtasks
		 WHERE task_id=? ORDER BY position, id`, taskID)
	if err != nil {
		return nil, fmt.Errorf("load checklist: %w", err)
	}
	defer rows.Close()

	var out []model.Subtask
	for rows.Next() {
		var st model.Subtask
		var done int
		if err := rows.Scan(&st.ID, &st.TaskID, &st.Title, &done, &st.Position); err != nil {
			return nil, fmt.Errorf("scan checklist: %w", err)
		}
		st.Done = done != 0
		out = append(out, st)
	}
	return out, rows.Err()
}

// ListTasks returns reminders matching filter with checklists attached.
func (s *Store) ListTasks(ctx context.Context, filter Filter) ([]model.Task, error) {
	if filter.Now.IsZero() {
		filter.Now = time.Now()
	}
	where, args := buildTaskWhere(filter)
	order := `ORDER BY CASE WHEN t.due_at IS NULL THEN 1 ELSE 0 END,
		t.due_at ASC, t.priority DESC, t.created_at ASC`
	if filter.View == ViewDone {
		order = `ORDER BY t.completed_at DESC, t.updated_at DESC`
	}

	query := `SELECT ` + taskColumns + ` FROM tasks t
		LEFT JOIN categories c ON c.id = t.category_id
		WHERE ` + strings.Join(where, " AND ") + ` ` + order
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list reminders: %w", err)
	}
	defer rows.Close()

	var tasks []model.Task
	index := map[int64]int{}
	for rows.Next() {
		t, err := scanTask(rows)
		if err != nil {
			return nil, fmt.Errorf("scan reminder: %w", err)
		}
		index[t.ID] = len(tasks)
		tasks = append(tasks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(tasks) == 0 {
		return tasks, nil
	}
	if err := s.attachAllSubtasks(ctx, tasks, index); err != nil {
		return nil, err
	}
	return tasks, nil
}

func buildTaskWhere(filter Filter) ([]string, []any) {
	where := []string{}
	args := []any{}

	if filter.View == ViewDone {
		where = append(where, `t.done = 1`)
	} else {
		where = append(where, `t.done = 0`)
	}

	start, end := dayBounds(filter.Now)
	switch filter.View {
	case ViewToday:
		where = append(where, `t.due_at >= ? AND t.due_at < ?`)
		args = append(args, start.Unix(), end.Unix())
	case ViewUpcoming:
		where = append(where, `t.due_at >= ?`)
		args = append(args, filter.Now.Unix())
	case ViewOverdue:
		where = append(where, `t.due_at IS NOT NULL AND t.due_at < ?`)
		args = append(args, filter.Now.Unix())
	}

	if filter.CategoryID > 0 {
		where = append(where, `t.category_id = ?`)
		args = append(args, filter.CategoryID)
	}
	if q := strings.TrimSpace(filter.Search); q != "" {
		where = append(where, `(t.title LIKE ? ESCAPE '\' OR t.notes LIKE ? ESCAPE '\')`)
		pattern := likePattern(q)
		args = append(args, pattern, pattern)
	}
	return where, args
}

func (s *Store) attachAllSubtasks(ctx context.Context, tasks []model.Task, index map[int64]int) error {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, task_id, title, done, position FROM subtasks ORDER BY task_id, position, id`)
	if err != nil {
		return fmt.Errorf("load checklists: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var st model.Subtask
		var done int
		if err := rows.Scan(&st.ID, &st.TaskID, &st.Title, &done, &st.Position); err != nil {
			return fmt.Errorf("scan checklist: %w", err)
		}
		st.Done = done != 0
		if i, ok := index[st.TaskID]; ok {
			tasks[i].Subtasks = append(tasks[i].Subtasks, st)
		}
	}
	return rows.Err()
}

// Stats computes the sidebar counters.
func (s *Store) Stats(ctx context.Context, now time.Time) (Stats, error) {
	start, end := dayBounds(now)
	out := Stats{ByCategory: map[int64]int{}}

	row := s.db.QueryRowContext(ctx,
		`SELECT
			COALESCE(SUM(CASE WHEN done=0 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN done=0 AND due_at>=? AND due_at<? THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN done=0 AND due_at>=? THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN done=0 AND due_at IS NOT NULL AND due_at<? THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN done=1 THEN 1 ELSE 0 END), 0)
		 FROM tasks`,
		start.Unix(), end.Unix(), now.Unix(), now.Unix())
	if err := row.Scan(&out.Open, &out.Today, &out.Upcoming, &out.Overdue, &out.Done); err != nil {
		return Stats{}, fmt.Errorf("load stats: %w", err)
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT category_id, COUNT(*) FROM tasks
		 WHERE done=0 AND category_id IS NOT NULL GROUP BY category_id`)
	if err != nil {
		return Stats{}, fmt.Errorf("load category stats: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var count int
		if err := rows.Scan(&id, &count); err != nil {
			return Stats{}, err
		}
		out.ByCategory[id] = count
	}
	return out, rows.Err()
}
