package ui

import (
	"context"
	"net/url"
	"os/exec"
	"path/filepath"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/assets"
	"github.com/quotient52/q-reminder/internal/updater"
	"github.com/quotient52/q-reminder/internal/version"
)

func (a *Controller) openSettings() {
	status := text("Updates are checked automatically at startup.", 12, fyne.TextStyle{}, Col(ColorMuted))
	a.updateStatus = func(msg string) {
		status.Text = msg
		status.Refresh()
	}

	themeSel := widget.NewSelect([]string{"Dark", "Light"}, nil)
	themeSel.SetSelected("Light")
	if a.dark {
		themeSel.SetSelected("Dark")
	}

	notif := widget.NewCheck("Desktop notifications", nil)
	notif.SetChecked(a.store.BoolSetting(context.Background(), settingNotifications, true))
	notif.OnChanged = func(v bool) {
		_ = a.store.SetBoolSetting(context.Background(), settingNotifications, v)
	}

	closeTray := widget.NewCheck("Close to system tray", nil)
	closeTray.SetChecked(a.store.BoolSetting(context.Background(), settingCloseToTray, true))
	closeTray.OnChanged = func(v bool) {
		_ = a.store.SetBoolSetting(context.Background(), settingCloseToTray, v)
	}

	autoCheck := widget.NewCheck("Check for updates at startup", nil)
	autoCheck.SetChecked(a.store.BoolSetting(context.Background(), settingAutoCheck, true))
	autoCheck.OnChanged = func(v bool) {
		_ = a.store.SetBoolSetting(context.Background(), settingAutoCheck, v)
	}

	autoDownload := widget.NewCheck("Download updates automatically", nil)
	autoDownload.SetChecked(a.store.BoolSetting(context.Background(), settingAutoDownload, true))
	autoDownload.OnChanged = func(v bool) {
		_ = a.store.SetBoolSetting(context.Background(), settingAutoDownload, v)
	}

	checkBtn := widget.NewButtonWithIcon("Check for updates", theme.ViewRefreshIcon(), func() {
		a.setUpdateStatus("Checking GitHub…")
		a.checkForUpdates(true)
	})
	releaseLinkURL, _ := url.Parse(updater.ReleasesPage)
	releaseLink := widget.NewHyperlink("View latest release", releaseLinkURL)

	supportURL, _ := url.Parse(updater.SupportURL)
	star := widget.NewHyperlinkWithStyle("Star on GitHub", supportURL, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	icon := iconImage(assets.Scaled(128), 62)
	about := container.NewBorder(nil, nil, icon, nil,
		container.NewVBox(
			text("Q-Reminder", 23, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground)),
			text("Version "+version.String(), 12, fyne.TextStyle{}, Col(ColorMuted)),
			mutedRich("An ultra-light, offline-first reminder app for Windows. Your data never leaves this computer."),
		),
	)

	categoriesBtn := widget.NewButtonWithIcon("Manage categories", theme.FolderIcon(), a.openCategoryManager)
	categoriesBtn.Importance = widget.LowImportance

	dataPath := a.dbPath
	if abs, err := filepath.Abs(a.dbPath); err == nil {
		dataPath = abs
	}
	openFolderBtn := widget.NewButtonWithIcon("Open data folder", theme.FolderOpenIcon(), a.openDataFolder)
	openFolderBtn.Importance = widget.LowImportance

	appearance := sectionCard("APPEARANCE",
		editorField("Theme", themeSel),
	)
	behaviour := sectionCard("BEHAVIOUR",
		notif,
		closeTray,
		categoriesBtn,
	)
	updates := sectionCard("UPDATES",
		container.NewHBox(checkBtn, layoutSpacer(), releaseLink),
		status,
		autoCheck,
		autoDownload,
	)
	data := sectionCard("DATA",
		mutedRich("Stored locally in SQLite:"),
		mutedRich(dataPath),
		openFolderBtn,
	)
	support := sectionCard("SUPPORT",
		mutedRich("If Q-Reminder helps you stay on time, a star means a lot."),
		star,
		text("github.com/Quotient52/Q-Reminder", 11, fyne.TextStyle{}, Col(ColorMuted)),
	)

	content := container.NewVBox(
		padSides(about, 6, 10),
		appearance,
		gap(0, 8),
		behaviour,
		gap(0, 8),
		updates,
		gap(0, 8),
		data,
		gap(0, 8),
		support,
		gap(0, 12),
		container.NewCenter(text("Made for calm, quiet productivity.", 11, fyne.TextStyle{}, Col(ColorMuted))),
	)

	scroll := container.NewVScroll(content)
	scroll.SetMinSize(fyne.NewSize(540, 470))
	d := dialog.NewCustom("Settings", "Close", scroll, a.win)
	d.Resize(fyne.NewSize(640, 640))

	themeSel.OnChanged = func(value string) {
		dark := value == "Dark"
		if dark == a.dark {
			return
		}
		d.Hide()
		a.toggleTheme()
		a.openSettings()
	}
	d.Show()
}

func sectionCard(title string, objects ...fyne.CanvasObject) fyne.CanvasObject {
	body := container.NewVBox(sectionLabel(title), gap(0, 4))
	for _, obj := range objects {
		body.Add(obj)
	}
	card := NewCard(body)
	card.Padding = 14
	card.Radius = 12
	return card
}

func (a *Controller) setUpdateStatus(msg string) {
	if a.updateStatus != nil {
		a.updateStatus(msg)
	}
}

func (a *Controller) openDataFolder() {
	a.openFolder(filepath.Dir(a.dbPath))
}

func (a *Controller) openFolder(dir string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		a.showError("Could not open the folder", err)
	}
}
