// Package store implements the local SQLite persistence for Q-Reminder.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	_ "github.com/mattn/go-sqlite3"

	"github.com/quotient52/q-reminder/internal/model"
)

// ErrNotFound is returned when a reminder or category does not exist.
var ErrNotFound = errors.New("not found")

// Store owns the SQLite database and exposes typed reminder operations.
// A single connection is used so writes are naturally serialised; this is
// perfectly adequate for a personal reminder database and avoids SQLITE_BUSY
// surprises when the UI and the background scheduler write concurrently.
type Store struct {
	db   *sql.DB
	path string
	mu   sync.Mutex
}

const schema = `
CREATE TABLE IF NOT EXISTS categories (
	id         INTEGER PRIMARY KEY AUTOINCREMENT,
	name       TEXT NOT NULL UNIQUE COLLATE NOCASE,
	color      TEXT NOT NULL DEFAULT '#7C5CFF',
	created_at INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS tasks (
	id           INTEGER PRIMARY KEY AUTOINCREMENT,
	title        TEXT NOT NULL,
	notes        TEXT NOT NULL DEFAULT '',
	category_id  INTEGER REFERENCES categories(id) ON DELETE SET NULL,
	priority     INTEGER NOT NULL DEFAULT 2,
	due_at       INTEGER,
	recurrence   TEXT NOT NULL DEFAULT 'none',
	done         INTEGER NOT NULL DEFAULT 0,
	completed_at INTEGER,
	notified_at  INTEGER,
	missed_count INTEGER NOT NULL DEFAULT 0,
	created_at   INTEGER NOT NULL,
	updated_at   INTEGER NOT NULL
);

CREATE TABLE IF NOT EXISTS subtasks (
	id       INTEGER PRIMARY KEY AUTOINCREMENT,
	task_id  INTEGER NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
	title    TEXT NOT NULL,
	done     INTEGER NOT NULL DEFAULT 0,
	position INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS settings (
	key   TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_due  ON tasks(done, due_at);
CREATE INDEX IF NOT EXISTS idx_tasks_cat  ON tasks(category_id);
CREATE INDEX IF NOT EXISTS idx_subtasks   ON subtasks(task_id, position);
`

// Open creates (or opens) the database at path, applies the schema and seeds
// the default categories on first run.
func Open(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("database path is empty")
	}
	if path != ":memory:" {
		dir := filepath.Dir(path)
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("create data directory: %w", err)
			}
		}
	}

	dsn := path
	if !strings.HasPrefix(dsn, "file:") {
		sep := "?"
		if strings.Contains(dsn, "?") {
			sep = "&"
		}
		dsn += sep + "_foreign_keys=on&_busy_timeout=5000&_journal_mode=WAL"
	}

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	s := &Store{db: db, path: path}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("apply schema: %w", err)
	}
	if err := s.seed(context.Background()); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// Close releases the database connection.
func (s *Store) Close() error { return s.db.Close() }

// Path returns the filesystem location of the database.
func (s *Store) Path() string { return s.path }

func (s *Store) seed(ctx context.Context) error {
	if s.Setting(ctx, "seeded", "") == "1" {
		return nil
	}
	var count int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM categories`).Scan(&count); err != nil {
		return fmt.Errorf("count categories: %w", err)
	}
	if count > 0 {
		return s.SetSetting(ctx, "seeded", "1")
	}
	defaults := []struct{ name, color string }{
		{"Personal", "#7C5CFF"},
		{"Work", "#22C55E"},
		{"Ideas", "#F59E0B"},
	}
	now := time.Now().Unix()
	for _, c := range defaults {
		if _, err := s.db.ExecContext(ctx,
			`INSERT INTO categories(name, color, created_at) VALUES(?,?,?)`,
			c.name, c.color, now); err != nil {
			return fmt.Errorf("seed category %q: %w", c.name, err)
		}
	}
	return s.SetSetting(ctx, "seeded", "1")
}

// Categories returns all categories ordered by name.
func (s *Store) Categories(ctx context.Context) ([]model.Category, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, name, color, created_at FROM categories ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	var out []model.Category
	for rows.Next() {
		var c model.Category
		var created int64
		if err := rows.Scan(&c.ID, &c.Name, &c.Color, &created); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		c.CreatedAt = time.Unix(created, 0).Local()
		out = append(out, c)
	}
	return out, rows.Err()
}

// CreateCategory adds a category and returns it with its assigned ID.
func (s *Store) CreateCategory(ctx context.Context, name, color string) (model.Category, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.Category{}, errors.New("category name is required")
	}
	if color == "" {
		color = "#7C5CFF"
	}
	now := time.Now()
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO categories(name, color, created_at) VALUES(?,?,?)`,
		name, color, now.Unix())
	if err != nil {
		return model.Category{}, fmt.Errorf("create category: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Category{}, err
	}
	return model.Category{ID: id, Name: name, Color: color, CreatedAt: now}, nil
}

// UpdateCategory changes the name and colour of an existing category.
func (s *Store) UpdateCategory(ctx context.Context, id int64, name, color string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("category name is required")
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE categories SET name=?, color=? WHERE id=?`, name, color, id)
	if err != nil {
		return fmt.Errorf("update category: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteCategory removes a category. Existing tasks become uncategorised
// through the ON DELETE SET NULL foreign key.
func (s *Store) DeleteCategory(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM categories WHERE id=?`, id)
	if err != nil {
		return fmt.Errorf("delete category: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Setting reads a value from the settings table, returning fallback when unset.
func (s *Store) Setting(ctx context.Context, key, fallback string) string {
	var value string
	err := s.db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key=?`, key).Scan(&value)
	if err != nil {
		return fallback
	}
	return value
}

// SetSetting stores a settings value.
func (s *Store) SetSetting(ctx context.Context, key, value string) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO settings(key, value) VALUES(?,?)
		 ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, value)
	if err != nil {
		return fmt.Errorf("save setting %q: %w", key, err)
	}
	return nil
}

// BoolSetting reads a boolean setting using "1"/"0" storage.
func (s *Store) BoolSetting(ctx context.Context, key string, fallback bool) bool {
	def := "0"
	if fallback {
		def = "1"
	}
	return s.Setting(ctx, key, def) == "1"
}

// SetBoolSetting stores a boolean setting.
func (s *Store) SetBoolSetting(ctx context.Context, key string, value bool) error {
	v := "0"
	if value {
		v = "1"
	}
	return s.SetSetting(ctx, key, v)
}
