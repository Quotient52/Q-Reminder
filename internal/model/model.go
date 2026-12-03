// Package model defines the core data types shared by the storage layer and UI.
package model

import "time"

// Priority is the urgency of a reminder. Higher values sort first.
type Priority int

const (
	PriorityLow Priority = iota + 1
	PriorityNormal
	PriorityHigh
	PriorityUrgent
)

// Label returns the human readable name of the priority.
func (p Priority) Label() string {
	switch p {
	case PriorityLow:
		return "Low"
	case PriorityHigh:
		return "High"
	case PriorityUrgent:
		return "Urgent"
	default:
		return "Normal"
	}
}

// HexColor returns the accent colour used for the priority in the UI.
func (p Priority) HexColor() string {
	switch p {
	case PriorityLow:
		return "#8B95A9"
	case PriorityHigh:
		return "#F59E0B"
	case PriorityUrgent:
		return "#EF4444"
	default:
		return "#3B82F6"
	}
}

// Valid reports whether the priority is one of the known values.
func (p Priority) Valid() bool {
	return p >= PriorityLow && p <= PriorityUrgent
}

// ParsePriority converts a stored integer into a valid priority.
func ParsePriority(v int) Priority {
	p := Priority(v)
	if !p.Valid() {
		return PriorityNormal
	}
	return p
}

// Recurrence describes how a reminder repeats.
type Recurrence string

const (
	RecurrenceNone   Recurrence = "none"
	RecurrenceDaily  Recurrence = "daily"
	RecurrenceWeekly Recurrence = "weekly"
)

// Label returns a short, human friendly repetition label.
func (r Recurrence) Label() string {
	switch r {
	case RecurrenceDaily:
		return "Every day"
	case RecurrenceWeekly:
		return "Every week"
	default:
		return "Does not repeat"
	}
}

// Short returns a compact label suitable for task cards.
func (r Recurrence) Short() string {
	switch r {
	case RecurrenceDaily:
		return "Daily"
	case RecurrenceWeekly:
		return "Weekly"
	default:
		return ""
	}
}

// Valid reports whether the recurrence value is known.
func (r Recurrence) Valid() bool {
	return r == RecurrenceNone || r == RecurrenceDaily || r == RecurrenceWeekly
}

// ParseRecurrence normalises stored recurrence values.
func ParseRecurrence(s string) Recurrence {
	r := Recurrence(s)
	if !r.Valid() {
		return RecurrenceNone
	}
	return r
}

// Category groups reminders and provides an accent colour.
type Category struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Color     string    `json:"color"`
	CreatedAt time.Time `json:"created_at"`
}

// Subtask is a checklist item belonging to a task.
type Subtask struct {
	ID       int64  `json:"id"`
	TaskID   int64  `json:"task_id"`
	Title    string `json:"title"`
	Done     bool   `json:"done"`
	Position int    `json:"position"`
}

// Task is a single reminder, optionally repeating and containing a checklist.
type Task struct {
	ID            int64      `json:"id"`
	Title         string     `json:"title"`
	Notes         string     `json:"notes"` // Markdown rich text
	CategoryID    *int64     `json:"category_id,omitempty"`
	CategoryName  string     `json:"category_name,omitempty"`
	CategoryColor string     `json:"category_color,omitempty"`
	Priority      Priority   `json:"priority"`
	DueAt         *time.Time `json:"due_at,omitempty"`
	Recurrence    Recurrence `json:"recurrence"`
	Done          bool       `json:"done"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
	NotifiedAt    *time.Time `json:"notified_at,omitempty"`
	MissedCount   int        `json:"missed_count"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	Subtasks      []Subtask  `json:"subtasks,omitempty"`
}

// SubtaskProgress returns the number of completed and total subtasks.
func (t Task) SubtaskProgress() (done, total int) {
	for _, st := range t.Subtasks {
		if st.Done {
			done++
		}
	}
	return done, len(t.Subtasks)
}

// IsRecurring reports whether this task repeats.
func (t Task) IsRecurring() bool {
	return t.Recurrence == RecurrenceDaily || t.Recurrence == RecurrenceWeekly
}

// IsOverdue reports whether an open task has a due date in the past.
func (t Task) IsOverdue(now time.Time) bool {
	return !t.Done && t.DueAt != nil && t.DueAt.Before(now)
}

// DueToday reports whether an open task is due on the current local day.
func (t Task) DueToday(now time.Time) bool {
	if t.Done || t.DueAt == nil {
		return false
	}
	y, m, d := now.Date()
	start := time.Date(y, m, d, 0, 0, 0, 0, now.Location())
	return !t.DueAt.Before(start) && t.DueAt.Before(start.AddDate(0, 0, 1))
}
