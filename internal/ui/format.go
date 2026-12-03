package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/quotient52/q-reminder/internal/model"
)

func sameDay(a, b time.Time) bool {
	y1, m1, d1 := a.In(b.Location()).Date()
	y2, m2, d2 := b.Date()
	return y1 == y2 && m1 == m2 && d1 == d2
}

// FormatDue renders a due date in a friendly, Samsung-Reminder-style format.
func FormatDue(due *time.Time, now time.Time) string {
	if due == nil {
		return "No date"
	}
	d := due.In(now.Location())
	switch {
	case sameDay(d, now):
		return "Today, " + d.Format("15:04")
	case sameDay(d, now.AddDate(0, 0, 1)):
		return "Tomorrow, " + d.Format("15:04")
	case sameDay(d, now.AddDate(0, 0, -1)):
		return "Yesterday, " + d.Format("15:04")
	case d.Year() == now.Year():
		return d.Format("Mon 2 Jan, 15:04")
	default:
		return d.Format("2 Jan 2006, 15:04")
	}
}

// FormatClock returns just the time of a due date.
func FormatClock(due *time.Time) string {
	if due == nil {
		return ""
	}
	return due.Format("15:04")
}

// FormatRelative describes how far a due time is from now.
func FormatRelative(due *time.Time, now time.Time) string {
	if due == nil {
		return ""
	}
	diff := due.Sub(now)
	future := diff >= 0
	if !future {
		diff = -diff
	}
	var s string
	switch {
	case diff < time.Minute:
		s = "moments"
	case diff < time.Hour:
		s = fmt.Sprintf("%d min", int(diff.Minutes()))
	case diff < 24*time.Hour:
		h := int(diff.Hours())
		m := int(diff.Minutes()) % 60
		if m > 0 {
			s = fmt.Sprintf("%dh %dm", h, m)
		} else {
			s = fmt.Sprintf("%dh", h)
		}
	default:
		s = fmt.Sprintf("%d days", int(diff.Hours()/24))
	}
	if future {
		return "in " + s
	}
	return s + " ago"
}

// TaskGroups splits tasks into the sections shown in the main list.
type TaskGroup struct {
	Title string
	Tasks []model.Task
}

// GroupTasks organises reminders into Overdue / Today / Upcoming / No date.
func GroupTasks(tasks []model.Task, now time.Time, doneView bool) []TaskGroup {
	var overdue, today, upcoming, someday, completed []model.Task
	for _, t := range tasks {
		if doneView {
			if t.Done {
				completed = append(completed, t)
			}
			continue
		}
		if t.Done {
			continue
		}
		switch {
		case t.DueAt == nil:
			someday = append(someday, t)
		case t.DueAt.Before(now):
			overdue = append(overdue, t)
		case t.DueToday(now):
			today = append(today, t)
		default:
			upcoming = append(upcoming, t)
		}
	}
	out := make([]TaskGroup, 0, 5)
	if len(overdue) > 0 {
		out = append(out, TaskGroup{Title: "Overdue", Tasks: overdue})
	}
	if len(today) > 0 {
		out = append(out, TaskGroup{Title: "Today", Tasks: today})
	}
	if len(upcoming) > 0 {
		out = append(out, TaskGroup{Title: "Upcoming", Tasks: upcoming})
	}
	if len(someday) > 0 {
		out = append(out, TaskGroup{Title: "No date", Tasks: someday})
	}
	if len(completed) > 0 {
		out = append(out, TaskGroup{Title: "Completed", Tasks: completed})
	}
	return out
}

// PlainPreview flattens Markdown into a short single-line snippet.
func PlainPreview(markdown string, max int) string {
	s := markdown
	replacements := []struct{ old, new string }{
		{"**", ""}, {"__", ""}, {"~~", ""}, {"`", ""},
		{"- [x] ", ""}, {"- [X] ", ""}, {"- [ ] ", ""},
		{"[x] ", ""}, {"[X] ", ""}, {"[ ] ", ""},
		{"### ", ""}, {"## ", ""}, {"# ", ""}, {"> ", ""},
		{"- ", ""}, {"*", ""}, {"_", ""},
	}
	for _, r := range replacements {
		s = strings.ReplaceAll(s, r.old, r.new)
	}
	// Remove link targets: [label](url) -> label
	for {
		open := strings.Index(s, "[")
		if open < 0 {
			break
		}
		closeBracket := strings.Index(s[open:], "]")
		if closeBracket < 0 {
			break
		}
		closeBracket += open
		closeParen := strings.Index(s[closeBracket:], ")")
		if closeParen < 0 {
			break
		}
		closeParen += closeBracket
		s = s[:open] + s[open+1:closeBracket] + s[closeParen+1:]
	}
	s = strings.Join(strings.Fields(s), " ")
	if max > 0 {
		runes := []rune(s)
		if len(runes) > max {
			s = string(runes[:max-1]) + "…"
		}
	}
	return s
}
