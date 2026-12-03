package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/model"
	"github.com/quotient52/q-reminder/internal/store"
)

type subtaskRow struct {
	Title string
	Done  bool
}

type taskEditor struct {
	ctrl    *Controller
	dialog  *dialog.CustomDialog
	task    model.Task
	isNew   bool
	due     *widget.Entry
	notes   *widget.Entry
	title   *widget.Entry
	prio    *widget.Select
	cats    *widget.Select
	repeat  *widget.Select
	catIDs  []int64
	rows    []subtaskRow
	rowsBox *fyne.Container
	addSub  *widget.Entry
	error   *canvas.Text
	preview *fyne.Container
	count   *canvas.Text
}

func (a *Controller) openEditor(id int64) {
	// Make sure the window is raised and focused before showing the modal
	// editor. This also covers invocation from the tray or a global shortcut.
	if a.win != nil {
		a.win.Show()
		a.win.RequestFocus()
	}
	ed := &taskEditor{ctrl: a, isNew: id == 0}
	if id > 0 {
		task, err := a.store.GetTask(context.Background(), id)
		if err != nil {
			a.showError("Could not open reminder", err)
			return
		}
		ed.task = task
		for _, st := range task.Subtasks {
			ed.rows = append(ed.rows, subtaskRow{Title: st.Title, Done: st.Done})
		}
	} else {
		ed.task = model.Task{Priority: model.PriorityNormal, Recurrence: model.RecurrenceNone}
		if a.state.CategoryID > 0 {
			cid := a.state.CategoryID
			ed.task.CategoryID = &cid
		}
	}

	title := "New reminder"
	if !ed.isNew {
		title = "Edit reminder"
	}
	body := ed.buildForm()
	scroll := container.NewVScroll(body)
	scroll.SetMinSize(fyne.NewSize(620, 440))
	footer := container.NewVBox(gap(0, 8), divider(), padSides(ed.buildFooter(), 4, 8))
	content := container.NewBorder(nil, footer, nil, nil, scroll)
	ed.dialog = dialog.NewCustomWithoutButtons(title, content, a.win)
	ed.dialog.Resize(fyne.NewSize(720, 660))
	ed.dialog.Show()
	time.AfterFunc(80*time.Millisecond, func() {
		fyne.Do(func() {
			if ed.dialog != nil {
				a.win.Canvas().Focus(ed.title)
			}
		})
	})
}

func editorField(label string, obj fyne.CanvasObject) fyne.CanvasObject {
	return container.NewVBox(sectionLabel(strings.ToUpper(label)), obj)
}

func (ed *taskEditor) buildForm() fyne.CanvasObject {
	a := ed.ctrl
	ed.title = widget.NewEntry()
	ed.title.SetPlaceHolder("What do you need to remember?")
	ed.title.SetText(ed.task.Title)
	ed.title.TextStyle = fyne.TextStyle{Bold: true}

	ed.error = text("", 12, fyne.TextStyle{}, Col(ColorDanger))

	catNames := []string{"No category"}
	ed.catIDs = []int64{0}
	catIndex := 0
	for _, c := range a.categories {
		ed.catIDs = append(ed.catIDs, c.ID)
		catNames = append(catNames, c.Name)
		if ed.task.CategoryID != nil && *ed.task.CategoryID == c.ID {
			catIndex = len(catNames) - 1
		}
	}
	ed.cats = widget.NewSelect(catNames, nil)
	ed.cats.SetSelectedIndex(catIndex)

	priorityNames := []string{"Low", "Normal", "High", "Urgent"}
	ed.prio = widget.NewSelect(priorityNames, nil)
	ed.prio.SetSelected(ed.task.Priority.Label())
	if ed.prio.Selected == "" {
		ed.prio.SetSelected("Normal")
	}

	repeatNames := []string{"Does not repeat", "Every day", "Every week"}
	ed.repeat = widget.NewSelect(repeatNames, nil)
	ed.repeat.SetSelected(ed.task.Recurrence.Label())

	ed.due = widget.NewEntry()
	ed.due.SetPlaceHolder("YYYY-MM-DD HH:MM")
	if ed.task.DueAt != nil {
		ed.due.SetText(ed.task.DueAt.Format("2006-01-02 15:04"))
	}
	quick := container.NewHBox(
		smallButton("Today", func() {
			ed.due.SetText(time.Now().Add(time.Hour).Format("2006-01-02 15:04"))
		}),
		smallButton("Tomorrow", func() {
			t := time.Now().AddDate(0, 0, 1)
			ed.due.SetText(time.Date(t.Year(), t.Month(), t.Day(), 9, 0, 0, 0, time.Local).Format("2006-01-02 15:04"))
		}),
		smallButton("No date", func() { ed.due.SetText("") }),
	)
	dueBox := container.NewVBox(ed.due, quick)

	details := container.NewGridWithColumns(2,
		editorField("Category", ed.cats),
		editorField("Priority", ed.prio),
		editorField("Repeats", ed.repeat),
		editorField("Due", dueBox),
	)

	ed.notes = widget.NewMultiLineEntry()
	ed.notes.SetPlaceHolder("Add notes… Markdown works: **bold**, *italic*, # heading, - list, [link](https://…)")
	ed.notes.SetText(ed.task.Notes)
	ed.notes.SetMinRowsVisible(5)

	ed.preview = container.NewStack()
	ed.preview.Hide()
	previewToggle := widget.NewCheck("Preview", func(on bool) {
		if on {
			ed.renderPreview()
			ed.preview.Show()
			ed.notes.Hide()
		} else {
			ed.preview.Hide()
			ed.notes.Show()
		}
	})
	notesHeader := container.NewHBox(sectionLabel("NOTES · MARKDOWN"), layoutSpacer(), previewToggle)
	notesBox := container.NewVBox(ed.notes, ed.preview)

	ed.rowsBox = container.NewVBox()
	ed.rebuildRows()
	ed.addSub = widget.NewEntry()
	ed.addSub.SetPlaceHolder("Add a checklist item and press Enter")
	ed.addSub.OnSubmitted = func(string) { ed.addSubtask() }
	addRow := container.NewBorder(nil, nil, nil,
		iconButton(theme.ContentAddIcon(), ed.addSubtask), ed.addSub)
	ed.count = text(fmt.Sprintf("%d items", len(ed.rows)), 11, fyne.TextStyle{}, Col(ColorMuted))
	checklistHeader := container.NewHBox(sectionLabel("CHECKLIST"), layoutSpacer(), ed.count)

	form := container.NewVBox(
		text("REMINDER", 11, fyne.TextStyle{Bold: true}, Col(ColorMuted)),
		ed.title,
		ed.error,
		gap(0, 6),
		details,
		gap(0, 8),
		notesHeader,
		notesBox,
		gap(0, 8),
		checklistHeader,
		ed.rowsBox,
		addRow,
	)
	return padSides(form, 10, 6)
}

func smallButton(label string, tap func()) *widget.Button {
	b := widget.NewButton(label, tap)
	b.Importance = widget.LowImportance
	return b
}

func (ed *taskEditor) rebuildRows() {
	ed.rowsBox.Objects = nil
	if len(ed.rows) == 0 {
		ed.rowsBox.Add(mutedRich("No checklist items yet. Add small steps to make this reminder easier."))
	}
	for i := range ed.rows {
		i := i
		check := NewCheckCircle(ed.rows[i].Done, func(v bool) {
			ed.rows[i].Done = v
		})
		entry := widget.NewEntry()
		entry.SetPlaceHolder("Checklist item")
		entry.SetText(ed.rows[i].Title)
		entry.OnChanged = func(s string) { ed.rows[i].Title = s }
		del := iconButton(theme.DeleteIcon(), func() {
			ed.rows = append(ed.rows[:i], ed.rows[i+1:]...)
			ed.rebuildRows()
		})
		row := container.NewBorder(nil, nil,
			container.NewGridWrap(fyne.NewSize(24, 24), check), del, entry)
		ed.rowsBox.Add(row)
	}
	if ed.count != nil {
		ed.count.Text = fmt.Sprintf("%d items", len(ed.rows))
		ed.count.Refresh()
	}
	ed.rowsBox.Refresh()
}

func (ed *taskEditor) addSubtask() {
	title := strings.TrimSpace(ed.addSub.Text)
	if title == "" {
		return
	}
	ed.rows = append(ed.rows, subtaskRow{Title: title})
	ed.addSub.SetText("")
	ed.rebuildRows()
}

func (ed *taskEditor) renderPreview() {
	markdown := strings.TrimSpace(ed.notes.Text)
	if markdown == "" {
		ed.preview.Objects = []fyne.CanvasObject{mutedRich("Nothing to preview yet.")}
		ed.preview.Refresh()
		return
	}
	rt := widget.NewRichTextFromMarkdown(markdown)
	rt.Wrapping = fyne.TextWrapWord
	card := NewCard(rt)
	card.Padding = 14
	card.Radius = 12
	card.Tone = ColorSurfaceAlt
	ed.preview.Objects = []fyne.CanvasObject{card}
	ed.preview.Refresh()
}

func (ed *taskEditor) buildFooter() fyne.CanvasObject {
	save := primaryButton("Save reminder", theme.DocumentSaveIcon(), ed.save)
	cancel := widget.NewButton("Cancel", func() { ed.dialog.Hide() })
	left := container.NewHBox()
	if !ed.isNew {
		del := widget.NewButtonWithIcon("Delete", theme.DeleteIcon(), ed.deleteTask)
		del.Importance = widget.DangerImportance
		left.Add(del)
		if !ed.task.Done {
			left.Add(smallButton("Snooze 10m", func() {
				ed.dialog.Hide()
				ed.ctrl.snoozeTask(ed.task.ID, 10*time.Minute)
			}))
			left.Add(smallButton("Snooze 1h", func() {
				ed.dialog.Hide()
				ed.ctrl.snoozeTask(ed.task.ID, time.Hour)
			}))
		}
	}
	return container.NewBorder(nil, nil, left, container.NewHBox(cancel, save), gap(1, 1))
}

func (ed *taskEditor) setError(msg string) {
	if ed.error == nil {
		return
	}
	ed.error.Text = msg
	ed.error.Refresh()
}

func (ed *taskEditor) save() {
	title := strings.TrimSpace(ed.title.Text)
	if title == "" {
		ed.setError("Please enter a reminder title.")
		return
	}
	now := time.Now()
	due, err := parseDue(ed.due.Text, now)
	if err != nil {
		ed.setError(err.Error())
		return
	}
	recurrence := recurrenceFromLabel(ed.repeat.Selected)
	if recurrence != model.RecurrenceNone && due == nil {
		ed.setError("Repeating reminders need a due date and time.")
		return
	}

	t := ed.task
	t.Title = title
	t.Notes = ed.notes.Text
	t.Priority = priorityFromLabel(ed.prio.Selected)
	t.Recurrence = recurrence
	t.DueAt = due
	t.CategoryID = nil
	if idx := ed.cats.SelectedIndex(); idx > 0 && idx < len(ed.catIDs) {
		id := ed.catIDs[idx]
		t.CategoryID = &id
	}

	t.Subtasks = nil
	for _, row := range ed.rows {
		if strings.TrimSpace(row.Title) == "" {
			continue
		}
		t.Subtasks = append(t.Subtasks, model.Subtask{Title: strings.TrimSpace(row.Title), Done: row.Done})
	}

	ctx := context.Background()
	if ed.isNew {
		err = ed.ctrl.store.CreateTask(ctx, &t)
	} else {
		err = ed.ctrl.store.UpdateTask(ctx, &t)
	}
	if err != nil {
		ed.setError("Could not save: " + err.Error())
		return
	}
	if ed.isNew && ed.ctrl.state.View == store.ViewDone {
		ed.ctrl.state.View = store.ViewAll
		ed.ctrl.state.CategoryID = 0
	}
	ed.dialog.Hide()
	ed.ctrl.refresh()
}

func (ed *taskEditor) deleteTask() {
	if ed.isNew {
		return
	}
	ed.ctrl.confirm("Delete reminder", "Delete this reminder and its checklist? This cannot be undone.", func() {
		if err := ed.ctrl.store.DeleteTask(context.Background(), ed.task.ID); err != nil {
			ed.ctrl.showError("Could not delete reminder", err)
			return
		}
		ed.dialog.Hide()
		ed.ctrl.refresh()
	})
}

func priorityFromLabel(s string) model.Priority {
	switch s {
	case "Low":
		return model.PriorityLow
	case "High":
		return model.PriorityHigh
	case "Urgent":
		return model.PriorityUrgent
	default:
		return model.PriorityNormal
	}
}

func recurrenceFromLabel(s string) model.Recurrence {
	switch s {
	case "Every day":
		return model.RecurrenceDaily
	case "Every week":
		return model.RecurrenceWeekly
	default:
		return model.RecurrenceNone
	}
}

// parseDue accepts several human-friendly date formats and interprets them in
// the local timezone. An empty value clears the due date.
func parseDue(value string, now time.Time) (*time.Time, error) {
	s := strings.TrimSpace(value)
	if s == "" {
		return nil, nil
	}
	loc := now.Location()
	for _, layout := range []string{
		"2006-01-02 15:04", "2006-01-02 15:04:05", "2006-01-02T15:04",
		"02/01/2006 15:04", "2/1/2006 15:04",
	} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return &t, nil
		}
	}
	for _, layout := range []string{"2006-01-02", "02/01/2006", "2/1/2006"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			t = time.Date(t.Year(), t.Month(), t.Day(), 9, 0, 0, 0, loc)
			return &t, nil
		}
	}
	if t, err := time.ParseInLocation("15:04", s, loc); err == nil {
		result := time.Date(now.Year(), now.Month(), now.Day(), t.Hour(), t.Minute(), 0, 0, loc)
		return &result, nil
	}
	return nil, fmt.Errorf("Could not read the due date. Use YYYY-MM-DD HH:MM.")
}
