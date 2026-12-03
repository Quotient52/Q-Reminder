package ui

import (
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// ToastAction is a button shown inside a due-reminder toast.
type ToastAction struct {
	Label  string
	Action func()
}

// showToast displays a non-intrusive card at the top right of the window. It
// disappears automatically, and any action button dismisses it.
func (a *Controller) showToast(title, message string, actions ...ToastAction) {
	if a.toastHost == nil {
		return
	}
	if a.toastTimer != nil {
		a.toastTimer.Stop()
		a.toastTimer = nil
	}

	heading := text(title, 15, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground))
	body := mutedRich(message)
	content := container.NewVBox(heading, body)

	if len(actions) > 0 {
		row := container.NewHBox()
		for _, act := range actions {
			act := act
			btn := widget.NewButton(act.Label, func() {
				a.clearToast()
				if act.Action != nil {
					act.Action()
				}
			})
			btn.Importance = widget.LowImportance
			row.Add(btn)
		}
		content.Add(row)
	}

	card := NewCard(content)
	card.Padding = 12
	card.Radius = 14
	card.Tone = ColorSurface
	card.SetAccent(Col(theme.ColorNamePrimary))

	a.toastHost.Objects = []fyne.CanvasObject{
		container.NewGridWrap(fyne.NewSize(430, 152), card),
	}
	a.toastHost.Refresh()

	a.toastTimer = time.AfterFunc(9*time.Second, func() {
		fyne.Do(a.clearToast)
	})
}

// clearToast hides the current toast and cancels its timer.
func (a *Controller) clearToast() {
	if a.toastTimer != nil {
		a.toastTimer.Stop()
		a.toastTimer = nil
	}
	if a.toastHost == nil || len(a.toastHost.Objects) == 0 {
		return
	}
	a.toastHost.Objects = nil
	a.toastHost.Refresh()
}
