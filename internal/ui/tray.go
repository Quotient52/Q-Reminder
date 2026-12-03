package ui

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/quotient52/q-reminder/internal/assets"
	"github.com/quotient52/q-reminder/internal/store"
)

// SetupTray installs the system tray icon and menu. It is safe to call on
// platforms without tray support; the app then behaves like a normal windowed
// application.
func (a *Controller) SetupTray() {
	desk, ok := a.app.(desktop.App)
	if !ok {
		return
	}
	menu := fyne.NewMenu("Q-Reminder",
		fyne.NewMenuItem("Open Q-Reminder", func() {
			fyne.Do(func() { a.showWindow() })
		}),
		fyne.NewMenuItem("New reminder", func() {
			fyne.Do(func() {
				a.showWindow()
				a.openEditor(0)
			})
		}),
		fyne.NewMenuItem("Today", func() {
			fyne.Do(func() {
				a.showWindow()
				a.setView(store.ViewToday, 0)
			})
		}),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Check for updates", func() {
			fyne.Do(func() {
				a.showWindow()
				a.checkForUpdates(true)
			})
		}),
		fyne.NewMenuItem("Quit Q-Reminder", func() {
			fyne.Do(func() { a.quit() })
		}),
	)
	desk.SetSystemTrayMenu(menu)
	desk.SetSystemTrayIcon(assets.TrayIcon())
	a.trayEnabled = true
}

func (a *Controller) showWindow() {
	if a.win == nil {
		return
	}
	a.win.Show()
	a.win.RequestFocus()
}

func (a *Controller) onClose() {
	if a.quitting.Load() {
		a.win.Close()
		return
	}
	closeToTray := a.store.BoolSetting(context.Background(), settingCloseToTray, true)
	if a.trayEnabled && closeToTray {
		a.win.Hide()
		if !a.store.BoolSetting(context.Background(), "tray_hint_shown", false) {
			_ = a.store.SetBoolSetting(context.Background(), "tray_hint_shown", true)
			if a.store.BoolSetting(context.Background(), settingNotifications, true) {
				a.app.SendNotification(fyne.NewNotification("Q-Reminder",
					"Still running in the system tray. Use the tray icon to reopen or quit."))
			}
		}
		return
	}
	a.quit()
}

func (a *Controller) quit() {
	if a.quitting.Swap(true) {
		return
	}
	select {
	case <-a.stopCh:
	default:
		close(a.stopCh)
	}
	if a.win != nil {
		a.win.Close()
	}
	a.app.Quit()
}

func (a *Controller) applyShortcuts() {
	canvas := a.win.Canvas()
	canvas.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyN, Modifier: fyne.KeyModifierControl},
		func(fyne.Shortcut) { a.openEditor(0) })
	canvas.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierControl},
		func(fyne.Shortcut) {
			if a.search != nil {
				a.win.Canvas().Focus(a.search)
			}
		})
	canvas.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyComma, Modifier: fyne.KeyModifierControl},
		func(fyne.Shortcut) { a.openSettings() })
}
