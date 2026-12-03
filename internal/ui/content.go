package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/store"
)

func (a *Controller) buildContent() fyne.CanvasObject {
	header := a.buildListHeader()
	now := time.Now()

	list := container.NewVBox()
	if len(a.tasks) == 0 {
		list.Add(a.emptyState())
	} else {
		for _, g := range GroupTasks(a.tasks, now, a.state.View == store.ViewDone) {
			list.Add(container.NewHBox(
				sectionLabel(fmt.Sprintf("%s  ·  %d", strings.ToUpper(g.Title), len(g.Tasks))),
				layout.NewSpacer(),
			))
			for _, task := range g.Tasks {
				list.Add(a.taskCard(task, now))
				list.Add(gap(0, 8))
			}
			list.Add(gap(0, 8))
		}
	}

	a.listScroll = container.NewVScroll(list)
	a.listScroll.SetMinSize(fyne.NewSize(400, 300))
	body := padSides(a.listScroll, 22, 8)
	return container.NewBorder(header, nil, nil, nil, body)
}

func (a *Controller) buildListHeader() fyne.CanvasObject {
	title := headingText(a.viewTitle())
	subtitle := fmt.Sprintf("%d reminder", len(a.tasks))
	if len(a.tasks) != 1 {
		subtitle += "s"
	}
	if a.state.Search != "" {
		subtitle = fmt.Sprintf("%s matching “%s”", subtitle, a.state.Search)
	}
	left := container.NewVBox(title, text(subtitle, 12, fyne.TextStyle{}, Col(ColorMuted)))

	var button *widget.Button
	if a.state.View == store.ViewDone {
		button = widget.NewButtonWithIcon("Clear completed", theme.DeleteIcon(), a.clearCompleted)
	} else {
		button = widget.NewButtonWithIcon("New", theme.ContentAddIcon(), func() { a.openEditor(0) })
	}
	button.Importance = widget.LowImportance
	actions := container.NewHBox(button)

	row := container.NewBorder(nil, nil, left, actions, gap(1, 1))
	return container.NewVBox(padSides(row, 22, 12), divider())
}

func (a *Controller) emptyState() fyne.CanvasObject {
	msg := "Nothing here yet. Create your first reminder to get started."
	action := func() { a.openEditor(0) }
	switch {
	case a.state.Search != "":
		msg = "No reminders match your search."
		action = func() {
			a.state.Search = ""
			if a.search != nil {
				a.search.SetText("")
			}
			a.refresh()
		}
	case a.state.View == store.ViewDone:
		msg = "Completed reminders will appear here."
	case a.state.View == store.ViewOverdue:
		msg = "You are all caught up — no overdue reminders."
	case a.state.View == store.ViewToday:
		msg = "Nothing due today. Enjoy the quiet."
	}
	content := container.NewVBox(
		gap(300, 0),
		container.NewGridWrap(fyne.NewSize(40, 40), widget.NewIcon(theme.InfoIcon())),
		gap(0, 4),
		text("All clear", 19, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground)),
		mutedRich(msg),
		gap(0, 8),
		primaryButton("New reminder", theme.ContentAddIcon(), action),
	)
	card := NewCard(content)
	card.Padding = 28
	card.Radius = 16
	card.OnTapped = action
	return container.NewCenter(card)
}

func (a *Controller) viewTitle() string {
	if a.state.CategoryID > 0 {
		for _, c := range a.categories {
			if c.ID == a.state.CategoryID {
				return c.Name
			}
		}
	}
	switch a.state.View {
	case store.ViewToday:
		return "Today"
	case store.ViewUpcoming:
		return "Upcoming"
	case store.ViewOverdue:
		return "Overdue"
	case store.ViewDone:
		return "Completed"
	default:
		return "All reminders"
	}
}

func (a *Controller) renderContent() {
	if a.contentHost == nil {
		return
	}
	var offset fyne.Position
	if a.listScroll != nil {
		offset = a.listScroll.Offset
	}
	a.contentHost.Objects = []fyne.CanvasObject{a.buildContent()}
	a.contentHost.Refresh()
	if a.listScroll != nil {
		a.listScroll.Offset = offset
		a.listScroll.Refresh()
	}
}

// refresh reloads tasks, categories and counters from SQLite.
func (a *Controller) refresh() {
	if a.store == nil {
		return
	}
	ctx := context.Background()
	now := time.Now()

	tasks, err := a.store.ListTasks(ctx, store.Filter{
		View:       a.state.View,
		CategoryID: a.state.CategoryID,
		Search:     a.state.Search,
		Now:        now,
	})
	if err != nil {
		fyne.LogError("list reminders", err)
		return
	}
	categories, err := a.store.Categories(ctx)
	if err != nil {
		fyne.LogError("list categories", err)
		return
	}
	stats, err := a.store.Stats(ctx, now)
	if err != nil {
		fyne.LogError("load stats", err)
		return
	}

	a.tasks = tasks
	a.categories = categories
	a.stats = stats
	if a.state.CategoryID > 0 {
		found := false
		for _, c := range categories {
			if c.ID == a.state.CategoryID {
				found = true
				break
			}
		}
		if !found {
			a.state.CategoryID = 0
		}
	}
	a.renderSidebar()
	a.renderContent()
}
