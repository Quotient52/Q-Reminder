package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/updater"
)

func (a *Controller) downloadUpdate(info *updater.UpdateInfo, manual bool) {
	if info == nil || info.DownloadURL == "" {
		if manual && a.win != nil {
			dialog.ShowError(fmt.Errorf("this release does not include a Windows download"), a.win)
		}
		return
	}
	if !a.updateLock.CompareAndSwap(false, true) {
		return
	}

	go func() {
		defer a.updateLock.Store(false)
		var progressDialog *dialog.CustomDialog
		var bar *widget.ProgressBar
		if manual {
			fyne.DoAndWait(func() {
				bar = widget.NewProgressBar()
				body := container.NewVBox(
					text("Downloading "+info.LatestVersion, 15, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground)),
					mutedRich("The download is verified against the SHA-256 digest published by GitHub."),
					gap(0, 6),
					bar,
				)
				progressDialog = dialog.NewCustomWithoutButtons("Updating Q-Reminder", body, a.win)
				progressDialog.Resize(fyne.NewSize(460, 210))
				progressDialog.Show()
			})
		}

		a.setUpdateStatus("Downloading update…")
		dir := filepath.Join(os.TempDir(), "Q-Reminder-updates")
		path, err := updater.NewChecker().Download(context.Background(), info, dir, func(done, total int64) {
			percent := int64(-1)
			if total > 0 {
				percent = done * 100 / total
			}
			fyne.Do(func() {
				if bar != nil && total > 0 {
					bar.SetValue(float64(done) / float64(total))
				}
				if percent >= 0 {
					a.setUpdateStatus(fmt.Sprintf("Downloading %s… %d%%", info.LatestVersion, percent))
				}
			})
		})

		fyne.Do(func() {
			if progressDialog != nil {
				progressDialog.Hide()
			}
			if err != nil {
				a.setUpdateStatus("Update download failed.")
				if manual && a.win != nil {
					dialog.ShowError(fmt.Errorf("could not download the update: %w", err), a.win)
				}
				fyne.LogError("download update", err)
				return
			}
			a.downloadedTo = path
			a.setUpdateStatus("Update " + info.LatestVersion + " downloaded and verified.")
			a.showUpdateReady(info, path)
		})
	}()
}

func (a *Controller) showUpdateReady(info *updater.UpdateInfo, path string) {
	if a.win == nil {
		return
	}
	if a.store.BoolSetting(context.Background(), settingNotifications, true) {
		a.app.SendNotification(fyne.NewNotification("Q-Reminder update ready",
			"Version "+info.LatestVersion+" has been downloaded. Restart to install."))
	}

	notes := info.Notes
	if len(notes) > 12000 {
		notes = notes[:12000] + "\n\n…"
	}
	var notesObj fyne.CanvasObject = mutedRich("No release notes were provided.")
	if notes != "" {
		rt := widget.NewRichTextFromMarkdown(notes)
		rt.Wrapping = fyne.TextWrapWord
		scroll := container.NewVScroll(rt)
		scroll.SetMinSize(fyne.NewSize(520, 240))
		notesObj = scroll
	}

	header := container.NewVBox(
		text("Version "+info.LatestVersion+" is ready to install", 18, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground)),
		mutedRich("The download was verified. Q-Reminder will restart to finish the update."),
		gap(0, 6),
		sectionLabel("WHAT'S NEW"),
		notesObj,
	)

	install := primaryButton("Install & restart", theme.ViewRefreshIcon(), func() {})
	later := widget.NewButton("Later", func() {})
	showFile := widget.NewButtonWithIcon("Show file", theme.FolderOpenIcon(), func() {
		a.openFolder(filepath.Dir(path))
	})
	showFile.Importance = widget.LowImportance
	footer := container.NewHBox(showFile, layout.NewSpacer(), later, install)
	content := container.NewBorder(nil, container.NewVBox(gap(0, 8), footer), nil, nil, header)

	d := dialog.NewCustomWithoutButtons("Update downloaded", content, a.win)
	d.Resize(fyne.NewSize(620, 560))
	d.Show()

	later.OnTapped = func() {
		_ = a.store.SetSetting(context.Background(), settingDismissedVersion, info.LatestVersion)
		d.Hide()
	}
	d.SetOnClosed(func() {
		_ = a.store.SetSetting(context.Background(), settingDismissedVersion, info.LatestVersion)
	})

	if !updater.CanSelfUpdate() {
		install.SetText("Open folder")
		install.OnTapped = func() { a.openFolder(filepath.Dir(path)) }
		return
	}
	install.OnTapped = func() {
		if err := updater.ApplyAndRestart(path); err != nil {
			dialog.ShowError(fmt.Errorf("could not start the update: %w", err), a.win)
			return
		}
		d.Hide()
		a.quit()
	}
}
