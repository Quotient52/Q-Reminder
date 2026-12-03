package ui

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"

	"github.com/quotient52/q-reminder/internal/store"
)

const (
	settingTheme         = "theme"
	settingNotifications = "notifications"
	settingCloseToTray   = "close_to_tray"
	settingAutoCheck     = "auto_check"
	settingAutoDownload  = "auto_download"
)

// toggleTheme switches between the dark and light palettes and rebuilds the UI.
func (a *Controller) toggleTheme() {
	a.dark = !a.dark
	a.app.Settings().SetTheme(NewTheme(a.dark))
	value := "light"
	if a.dark {
		value = "dark"
	}
	_ = a.store.SetSetting(context.Background(), settingTheme, value)
	if a.win != nil {
		a.win.SetContent(a.buildRoot())
		a.refresh()
	}
}

func (a *Controller) toggleDone(id int64, done bool) {
	now := time.Now()
	next, err := a.store.CompleteTask(context.Background(), id, done, now)
	if err != nil {
		a.showError("Could not update reminder", err)
		return
	}
	a.refresh()
	if done && next != nil {
		a.showToast("Repeating reminder", "Next reminder: "+FormatDue(next, now),
			ToastAction{Label: "OK", Action: a.clearToast})
		return
	}
	if done {
		a.showToast("Completed", "Nice work. The reminder was moved to Completed.",
			ToastAction{Label: "Undo", Action: func() { a.toggleDone(id, false) }},
			ToastAction{Label: "Close", Action: a.clearToast})
	}
}

func (a *Controller) snoozeTask(id int64, d time.Duration) {
	until := time.Now().Add(d)
	if err := a.store.SnoozeTask(context.Background(), id, until); err != nil {
		a.showError("Could not snooze reminder", err)
		return
	}
	a.refresh()
	a.showToast("Snoozed", "We will remind you at "+until.Format("15:04")+".",
		ToastAction{Label: "Close", Action: a.clearToast})
}

func (a *Controller) clearCompleted() {
	a.confirm("Clear completed", "Delete all completed reminders? This cannot be undone.", func() {
		n, err := a.store.ClearCompleted(context.Background())
		if err != nil {
			a.showError("Could not clear completed reminders", err)
			return
		}
		a.refresh()
		a.showToast("All tidy", fmt.Sprintf("%d completed reminder(s) removed.", n),
			ToastAction{Label: "Close", Action: a.clearToast})
	})
}

func (a *Controller) setView(view store.View, categoryID int64) {
	a.state.View = view
	a.state.CategoryID = categoryID
	a.refresh()
}

func (a *Controller) confirm(title, message string, action func()) {
	dialog.ShowConfirm(title, message, func(ok bool) {
		if ok {
			action()
		}
	}, a.win)
}

func (a *Controller) showError(title string, err error) {
	fyne.LogError(title, err)
	if a.win != nil {
		dialog.ShowError(errors.New(title+": "+err.Error()), a.win)
	}
}

func notificationSummary(events []store.DueEvent) string {
	if len(events) == 1 {
		return events[0].Task.Title + " · " + FormatDue(&events[0].DueAt, time.Now())
	}
	return fmt.Sprintf("%d reminders became due. Open Q-Reminder to review them.", len(events))
}
