// Package ui implements the Fyne desktop interface for Q-Reminder.
package ui

import (
	"context"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/assets"
	"github.com/quotient52/q-reminder/internal/model"
	"github.com/quotient52/q-reminder/internal/store"
)

// State is the current sidebar filter and search query.
type State struct {
	View       store.View
	CategoryID int64
	Search     string
}

// Controller connects the SQLite store, the Fyne widgets and the scheduler.
type Controller struct {
	app    fyne.App
	win    fyne.Window
	store  *store.Store
	dbPath string
	dark   bool

	state      State
	tasks      []model.Task
	categories []model.Category
	stats      store.Stats

	contentHost  *fyne.Container
	sidebarHost  *fyne.Container
	toastHost    *fyne.Container
	listScroll   *container.Scroll
	search       *widget.Entry
	searchTimer  *time.Timer
	toastTimer   *time.Timer
	trayEnabled  bool
	quitting     atomic.Bool
	stopCh       chan struct{}
	updateLock   atomic.Bool
	downloadedTo string
	updateStatus func(string)
}

// NewController loads preferences and prepares the application state.
func NewController(app fyne.App, st *store.Store, dbPath string) *Controller {
	dark := st.Setting(context.Background(), "theme", "dark") != "light"
	app.Settings().SetTheme(NewTheme(dark))
	app.SetIcon(assets.Scaled(256))

	return &Controller{
		app:    app,
		store:  st,
		dbPath: dbPath,
		dark:   dark,
		state:  State{View: store.ViewAll},
		stats:  store.Stats{ByCategory: map[int64]int{}},
		stopCh: make(chan struct{}),
	}
}

// BuildWindow creates and configures the main window.
func (a *Controller) BuildWindow() {
	win := a.app.NewWindow("Q-Reminder")
	win.SetIcon(assets.Scaled(256))
	win.Resize(fyne.NewSize(1120, 700))
	win.CenterOnScreen()
	win.SetContent(a.buildRoot())
	win.SetCloseIntercept(a.onClose)
	a.win = win
	a.applyShortcuts()
	a.refresh()
}

// Run shows the main window and blocks until the app quits.
func (a *Controller) Run() {
	if a.win != nil {
		a.win.ShowAndRun()
	}
}

// Start launches the scheduler, offline catch-up and update check.
func (a *Controller) Start() {
	go a.scheduler()
	go func() {
		timer := time.NewTimer(1200 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-timer.C:
			fyne.Do(a.catchUp)
		case <-a.stopCh:
			return
		}

		if !a.store.BoolSetting(context.Background(), settingAutoCheck, true) {
			return
		}
		timer.Reset(4 * time.Second)
		select {
		case <-timer.C:
			a.checkForUpdates(false)
		case <-a.stopCh:
		}
	}()
}

func (a *Controller) scheduler() {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.stopCh:
			return
		case now := <-ticker.C:
			a.processDue(now, false)
		}
	}
}

func (a *Controller) processDue(now time.Time, startup bool) {
	events, err := a.store.CollectDue(context.Background(), now)
	if err != nil {
		fyne.LogError("collect due reminders", err)
		return
	}
	if len(events) == 0 {
		return
	}
	fyne.Do(func() {
		a.refresh()
		if startup {
			a.showMissedDialog(events)
		} else {
			a.showDueEvents(events)
		}
	})
}

// catchUp detects reminders that became due while the computer was off.
func (a *Controller) catchUp() {
	events, err := a.store.CollectDue(context.Background(), time.Now())
	if err != nil {
		fyne.LogError("offline catch-up", err)
		return
	}
	a.refresh()
	if len(events) == 0 {
		return
	}
	a.sendMissedNotification(events)
	a.showMissedDialog(events)
}

func (a *Controller) sendMissedNotification(events []store.DueEvent) {
	if !a.store.BoolSetting(context.Background(), settingNotifications, true) {
		return
	}
	a.app.SendNotification(fyne.NewNotification("Missed reminders", notificationSummary(events)))
}
