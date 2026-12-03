package ui

import (
	"context"
	"fmt"
	"net/url"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/updater"
	"github.com/quotient52/q-reminder/internal/version"
)

const settingDismissedVersion = "dismissed_version"

func (a *Controller) checkForUpdates(manual bool) {
	if a.win == nil {
		return
	}
	if !a.updateLock.CompareAndSwap(false, true) {
		if manual {
			a.setUpdateStatus("An update check is already running…")
		}
		return
	}
	a.setUpdateStatus("Checking GitHub for updates…")

	go func() {
		defer a.updateLock.Store(false)
		info, err := updater.NewChecker().Check(context.Background(), updater.Repo, version.Version)
		fyne.Do(func() { a.handleUpdateCheck(info, err, manual) })
	}()
}

func (a *Controller) handleUpdateCheck(info *updater.UpdateInfo, err error, manual bool) {
	if err != nil {
		a.setUpdateStatus("Update check failed: " + err.Error())
		if manual {
			dialog.ShowError(fmt.Errorf("Could not check for updates: %w", err), a.win)
		}
		return
	}
	if info == nil || !info.Available {
		msg := "You are running the latest version."
		if info != nil && info.LatestVersion != "" {
			msg = fmt.Sprintf("You are up to date. Latest release: %s.", info.LatestVersion)
		}
		a.setUpdateStatus(msg)
		if manual {
			dialog.ShowInformation("No updates", msg, a.win)
		}
		return
	}

	msg := fmt.Sprintf("Version %s is available.", info.LatestVersion)
	a.setUpdateStatus(msg)
	if !manual {
		dismissed := a.store.Setting(context.Background(), settingDismissedVersion, "")
		if dismissed == info.LatestVersion {
			return
		}
	}

	// A release with no Windows .exe can still be opened in the browser.
	if info.DownloadURL == "" {
		if manual {
			a.promptUpdateAvailable(info)
		} else if a.store.BoolSetting(context.Background(), settingNotifications, true) {
			a.app.SendNotification(fyne.NewNotification("Q-Reminder update available",
				msg+" Open the release page for details."))
		}
		return
	}

	autoDownload := a.store.BoolSetting(context.Background(), settingAutoDownload, true)
	if autoDownload {
		a.downloadUpdate(info, manual)
		return
	}
	if manual {
		a.promptUpdateAvailable(info)
		return
	}
	a.showToast("Update available", msg,
		ToastAction{Label: "Details", Action: func() { a.promptUpdateAvailable(info) }},
		ToastAction{Label: "Later", Action: a.clearToast},
	)
	if a.store.BoolSetting(context.Background(), settingNotifications, true) {
		a.app.SendNotification(fyne.NewNotification("Q-Reminder update available", msg))
	}
}

func (a *Controller) promptUpdateAvailable(info *updater.UpdateInfo) {
	if a.win == nil || info == nil {
		return
	}
	header := text(fmt.Sprintf("Q-Reminder %s is available", info.LatestVersion), 18, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground))
	body := container.NewVBox(
		header,
		mutedRich(fmt.Sprintf("You are running %s. Downloads are verified with SHA-256 before installation.", version.Version)),
		gap(0, 6),
	)
	if info.Notes != "" {
		rt := widget.NewRichTextFromMarkdown(info.Notes)
		rt.Wrapping = fyne.TextWrapWord
		scroll := container.NewVScroll(rt)
		scroll.SetMinSize(fyne.NewSize(520, 220))
		body.Add(sectionLabel("WHAT'S NEW"))
		body.Add(scroll)
	}

	releaseURL, _ := url.Parse(info.ReleaseURL)
	releaseLink := widget.NewHyperlink("Open release page", releaseURL)

	var download *widget.Button
	if info.DownloadURL != "" {
		download = primaryButton("Download & install", theme.DownloadIcon(), func() {})
	} else {
		download = primaryButton("Open release page", theme.DownloadIcon(), func() {
			if releaseURL != nil {
				_ = a.app.OpenURL(releaseURL)
			}
		})
	}
	later := widget.NewButton("Later", func() {})
	footer := container.NewHBox(releaseLink, layout.NewSpacer(), later, download)

	content := container.NewBorder(nil, container.NewVBox(gap(0, 8), footer), nil, nil, body)
	d := dialog.NewCustomWithoutButtons("Update available", content, a.win)
	d.Resize(fyne.NewSize(620, 520))
	d.Show()
	later.OnTapped = func() {
		_ = a.store.SetSetting(context.Background(), settingDismissedVersion, info.LatestVersion)
		d.Hide()
	}
	if info.DownloadURL != "" {
		download.OnTapped = func() {
			d.Hide()
			a.downloadUpdate(info, true)
		}
	}
}
