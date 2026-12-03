package ui

import (
	"context"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/store"
)

func (a *Controller) showDueEvents(events []store.DueEvent) {
	now := time.Now()
	if a.store.BoolSetting(context.Background(), settingNotifications, true) {
		for i, ev := range events {
			if i >= 3 {
				break
			}
			msg := "Due " + FormatDue(&ev.DueAt, now)
			if ev.Occurrences > 1 {
				msg = fmt.Sprintf("Missed %d times · due %s", ev.Occurrences, FormatDue(&ev.DueAt, now))
			}
			a.app.SendNotification(fyne.NewNotification(ev.Task.Title, msg))
		}
		if len(events) > 3 {
			a.app.SendNotification(fyne.NewNotification("Q-Reminder",
				fmt.Sprintf("%d reminders are due", len(events))))
		}
	}

	if len(events) == 1 {
		ev := events[0]
		msg := "Due " + FormatDue(&ev.DueAt, now)
		if ev.Occurrences > 1 {
			msg = fmt.Sprintf("Missed %d times · due %s", ev.Occurrences, FormatDue(&ev.DueAt, now))
		}
		a.showToast(ev.Task.Title, msg,
			ToastAction{Label: "Done", Action: func() { a.toggleDone(ev.Task.ID, true) }},
			ToastAction{Label: "Snooze 10m", Action: func() { a.snoozeTask(ev.Task.ID, 10*time.Minute) }},
			ToastAction{Label: "View", Action: func() { a.setView(store.ViewOverdue, 0) }},
		)
		return
	}

	a.showToast(fmt.Sprintf("%d reminders are due", len(events)), notificationSummary(events),
		ToastAction{Label: "View", Action: func() { a.setView(store.ViewOverdue, 0) }},
		ToastAction{Label: "Dismiss", Action: a.clearToast},
	)
}

func (a *Controller) showMissedDialog(events []store.DueEvent) {
	if a.win == nil || len(events) == 0 {
		return
	}
	now := time.Now()
	intro := fmt.Sprintf("Q-Reminder was closed while %d reminder(s) became due.", len(events))

	rows := container.NewVBox()
	limit := len(events)
	if limit > 8 {
		limit = 8
	}
	for _, ev := range events[:limit] {
		due := "Due " + FormatDue(&ev.DueAt, now)
		if ev.Occurrences > 1 {
			due = fmt.Sprintf("Missed %d times · due %s", ev.Occurrences, FormatDue(&ev.DueAt, now))
		}
		row := container.NewVBox(
			text(ev.Task.Title, 14, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground)),
			text(due, 12, fyne.TextStyle{}, Col(ColorDanger)),
		)
		card := NewCard(row)
		card.Padding = 10
		card.Radius = 10
		rows.Add(card)
		rows.Add(gap(0, 6))
	}
	if len(events) > limit {
		rows.Add(mutedRich(fmt.Sprintf("…and %d more", len(events)-limit)))
	}

	viewBtn := primaryButton("View overdue", theme.WarningIcon(), func() {})
	dismissBtn := widget.NewButton("Dismiss", func() {})
	footer := container.NewHBox(layout.NewSpacer(), dismissBtn, viewBtn)

	scroll := container.NewVScroll(rows)
	scroll.SetMinSize(fyne.NewSize(540, 280))
	content := container.NewBorder(
		container.NewVBox(mutedRich(intro), gap(0, 8)),
		container.NewVBox(gap(0, 8), footer),
		nil, nil, scroll,
	)

	d := dialog.NewCustomWithoutButtons("While you were away", content, a.win)
	d.Resize(fyne.NewSize(640, 520))
	dismissBtn.OnTapped = d.Hide
	viewBtn.OnTapped = func() {
		d.Hide()
		a.setView(store.ViewOverdue, 0)
	}
	d.Show()
}
