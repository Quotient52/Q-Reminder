package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"

	"github.com/quotient52/q-reminder/internal/store"
	"github.com/quotient52/q-reminder/internal/ui"
	"github.com/quotient52/q-reminder/internal/version"
)

func main() {
	dataDir := flag.String("data-dir", "", "directory for the SQLite database (default: user config directory)")
	showVersion := flag.Bool("version", false, "print the version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println("Q-Reminder " + version.String())
		return
	}

	dir := *dataDir
	if dir == "" {
		base, err := os.UserConfigDir()
		if err != nil || base == "" {
			base, _ = os.Executable()
			base = filepath.Dir(base)
		}
		dir = filepath.Join(base, "Q-Reminder")
	}
	dbPath := filepath.Join(dir, "q-reminder.db")

	fyneApp := app.NewWithID("com.quotient52.qreminder")

	st, err := store.Open(dbPath)
	if err != nil {
		showFatal(fyneApp, "Q-Reminder could not open its local database.", err)
		return
	}
	defer st.Close()

	controller := ui.NewController(fyneApp, st, dbPath)
	controller.BuildWindow()
	controller.SetupTray()
	controller.Start()
	controller.Run()
}

// showFatal presents a startup failure without relying on a console, which is
// hidden in release builds.
func showFatal(fyneApp fyne.App, message string, err error) {
	win := fyneApp.NewWindow("Q-Reminder")
	win.Resize(fyne.NewSize(520, 220))
	dialog.ShowError(fmt.Errorf("%s\n\n%v", message, err), win)
	win.ShowAndRun()
}
