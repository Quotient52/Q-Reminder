package ui

import (
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/model"
)

func (a *Controller) taskCard(t model.Task, now time.Time) fyne.CanvasObject {
	titleColor := theme.ColorNameForeground
	if t.Done {
		titleColor = ColorMuted
	}
	title := widget.NewRichText(&widget.TextSegment{
		Text: t.Title,
		Style: widget.RichTextStyle{
			ColorName: titleColor,
			SizeName:  theme.SizeNameSubHeadingText,
			TextStyle: fyne.TextStyle{Bold: true},
		},
	})
	title.Wrapping = fyne.TextWrapWord

	meta := a.taskMeta(t, now)
	body := container.NewVBox(title, meta)
	if t.Notes != "" {
		preview := PlainPreview(t.Notes, 88)
		if preview != "" {
			body.Add(mutedRich(preview))
		}
	}

	check := NewCheckCircle(t.Done, func(v bool) {
		a.toggleDone(t.ID, v)
	})

	right := container.NewVBox()
	if t.Done {
		right.Add(text("Done", 11, fyne.TextStyle{}, Col(ColorMuted)))
	} else if t.Priority == model.PriorityHigh || t.Priority == model.PriorityUrgent {
		right.Add(priorityPill(t.Priority))
	}
	right.Add(container.NewGridWrap(fyne.NewSize(18, 18), widget.NewIcon(theme.NavigateNextIcon())))

	row := container.NewBorder(nil, nil,
		container.NewGridWrap(fyne.NewSize(26, 26), check), right, body)

	accent := t.Priority.HexColor()
	if t.IsOverdue(now) {
		accent = "#EF4444"
	}
	if t.Done {
		accent = "#8B95A9"
	}
	stripeColor, err := ParseHex(accent)
	if err != nil {
		stripeColor = Col(ColorMuted)
	}
	stripe := canvas.NewRectangle(stripeColor)
	stripe.SetMinSize(fyne.NewSize(3, 0))
	stripe.CornerRadius = 2

	content := container.NewBorder(nil, nil, stripe, nil, row)

	card := NewCard(content)
	card.Padding = 13
	card.Radius = 14
	card.OnTapped = func() { a.openEditor(t.ID) }
	if t.IsOverdue(now) {
		card.SetAccent(withAlpha(Col(ColorDanger), 90))
	}
	return card
}

func (a *Controller) taskMeta(t model.Task, now time.Time) fyne.CanvasObject {
	items := container.NewHBox()

	if t.DueAt != nil {
		due := text(FormatDue(t.DueAt, now), 12, fyne.TextStyle{}, dueColor(t.IsOverdue(now), t.DueToday(now)))
		items.Add(due)
	}
	if t.CategoryName != "" {
		if len(items.Objects) > 0 {
			items.Add(text("·", 12, fyne.TextStyle{}, Col(ColorMuted)))
		}
		items.Add(colorDot(t.CategoryColor, 7))
		items.Add(text(truncate(t.CategoryName, 18), 12, fyne.TextStyle{}, Col(ColorMuted)))
	}
	if t.IsRecurring() {
		if len(items.Objects) > 0 {
			items.Add(text("·", 12, fyne.TextStyle{}, Col(ColorMuted)))
		}
		items.Add(text(t.Recurrence.Short(), 12, fyne.TextStyle{Bold: true}, Col(theme.ColorNamePrimary)))
	}
	if done, total := t.SubtaskProgress(); total > 0 {
		if len(items.Objects) > 0 {
			items.Add(text("·", 12, fyne.TextStyle{}, Col(ColorMuted)))
		}
		items.Add(text(fmt.Sprintf("%d/%d subtasks", done, total), 12, fyne.TextStyle{}, Col(ColorMuted)))
	}
	if t.MissedCount > 0 && !t.Done {
		items.Add(text(fmt.Sprintf("· missed %d×", t.MissedCount), 12, fyne.TextStyle{}, Col(ColorDanger)))
	}
	if len(items.Objects) == 0 {
		items.Add(text("No date", 12, fyne.TextStyle{}, Col(ColorMuted)))
	}
	return items
}

func truncate(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}

// priorityStripeColor is shared by cards and the editor.
func priorityStripeColor(p model.Priority) color.Color {
	if c, err := ParseHex(p.HexColor()); err == nil {
		return c
	}
	return Col(ColorMuted)
}
