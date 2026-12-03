package ui

import (
	"testing"
	"time"

	"github.com/quotient52/q-reminder/internal/model"
)

func TestParseHex(t *testing.T) {
	c, err := ParseHex("#7C5CFF")
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, a := c.RGBA()
	if uint8(r>>8) != 0x7C || uint8(g>>8) != 0x5C || uint8(b>>8) != 0xFF || uint8(a>>8) != 0xFF {
		t.Fatalf("unexpected colour: %v", c)
	}
	if _, err := ParseHex("not-a-colour"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestFormatDue(t *testing.T) {
	now := time.Date(2026, time.March, 12, 10, 0, 0, 0, time.Local)
	today := now.Add(2 * time.Hour)
	tomorrow := time.Date(2026, time.March, 13, 9, 0, 0, 0, time.Local)
	yesterday := time.Date(2026, time.March, 11, 18, 0, 0, 0, time.Local)

	if got := FormatDue(&today, now); got != "Today, 12:00" {
		t.Fatalf("today = %q", got)
	}
	if got := FormatDue(&tomorrow, now); got != "Tomorrow, 09:00" {
		t.Fatalf("tomorrow = %q", got)
	}
	if got := FormatDue(&yesterday, now); got != "Yesterday, 18:00" {
		t.Fatalf("yesterday = %q", got)
	}
	if got := FormatDue(nil, now); got != "No date" {
		t.Fatalf("nil = %q", got)
	}
}

func TestGroupTasks(t *testing.T) {
	now := time.Date(2026, time.March, 12, 10, 0, 0, 0, time.Local)
	overdue := now.Add(-time.Hour)
	later := now.Add(4 * time.Hour)
	someday := time.Date(2026, time.March, 20, 9, 0, 0, 0, time.Local)

	tasks := []model.Task{
		{ID: 1, Title: "Overdue", DueAt: &overdue},
		{ID: 2, Title: "Today", DueAt: &later},
		{ID: 3, Title: "Upcoming", DueAt: &someday},
		{ID: 4, Title: "No date"},
		{ID: 5, Title: "Done", Done: true},
	}
	groups := GroupTasks(tasks, now, false)
	if len(groups) != 4 {
		t.Fatalf("got %d groups, want 4", len(groups))
	}
	want := []string{"Overdue", "Today", "Upcoming", "No date"}
	for i, g := range groups {
		if g.Title != want[i] {
			t.Fatalf("group %d = %q, want %q", i, g.Title, want[i])
		}
	}
	if groups[0].Tasks[0].ID != 1 || groups[1].Tasks[0].ID != 2 {
		t.Fatal("tasks grouped incorrectly")
	}

	done := GroupTasks(tasks, now, true)
	if len(done) != 1 || done[0].Title != "Completed" || len(done[0].Tasks) != 1 || done[0].Tasks[0].ID != 5 {
		t.Fatalf("done grouping = %+v", done)
	}
}

func TestPlainPreview(t *testing.T) {
	got := PlainPreview("**Remember** to read [the docs](https://example.com) # later", 80)
	if got != "Remember to read the docs later" {
		t.Fatalf("preview = %q", got)
	}
	got = PlainPreview("> Bring the quotes\n- [x] Flights\n- [ ] Hotel\nFocus on *retention* workstream", 120)
	if got != "Bring the quotes Flights Hotel Focus on retention workstream" {
		t.Fatalf("checklist preview = %q", got)
	}
	if len([]rune(PlainPreview("abcdefghij", 5))) != 5 {
		t.Fatal("preview should be truncated to the requested rune count")
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("Hello", 10); got != "Hello" {
		t.Fatalf("got %q", got)
	}
	if got := truncate("Hello world", 6); got != "Hello…" {
		t.Fatalf("got %q", got)
	}
}
