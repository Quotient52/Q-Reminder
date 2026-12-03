package ui

import (
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/assets"
	"github.com/quotient52/q-reminder/internal/model"
	"github.com/quotient52/q-reminder/internal/store"
	"github.com/quotient52/q-reminder/internal/version"
)

func padSides(obj fyne.CanvasObject, h, v float32) fyne.CanvasObject {
	return container.NewBorder(gap(0, v), gap(0, v), gap(h, 0), gap(h, 0), obj)
}

func (a *Controller) buildRoot() fyne.CanvasObject {
	a.contentHost = container.NewStack()
	a.sidebarHost = container.NewStack()
	a.toastHost = container.NewVBox()

	split := container.NewHSplit(a.sidebarHost, a.contentHost)
	split.SetOffset(0.24)

	top := a.buildTopBar()
	main := container.NewBorder(top, nil, nil, nil, split)

	toastLayer := container.NewVBox(
		container.NewPadded(container.NewHBox(layout.NewSpacer(), a.toastHost)),
	)
	return container.NewStack(main, toastLayer)
}

func (a *Controller) buildTopBar() fyne.CanvasObject {
	logo := iconImage(assets.Scaled(64), 34)
	name := text("Q-Reminder", 20, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground))
	tag := text("quietly on time", 11, fyne.TextStyle{}, Col(ColorMuted))
	brand := container.NewHBox(logo, container.NewVBox(name, tag))

	search := widget.NewEntry()
	search.SetPlaceHolder("Search reminders…")
	search.SetText(a.state.Search)
	search.OnChanged = func(q string) {
		if a.searchTimer != nil {
			a.searchTimer.Stop()
		}
		a.searchTimer = time.AfterFunc(220*time.Millisecond, func() {
			fyne.Do(func() {
				if a.state.Search == q {
					return
				}
				a.state.Search = q
				a.refresh()
			})
		})
	}
	search.OnSubmitted = func(q string) {
		if a.searchTimer != nil {
			a.searchTimer.Stop()
		}
		a.state.Search = q
		a.refresh()
	}
	a.search = search

	themeLabel := "Dark mode"
	if a.dark {
		themeLabel = "Light mode"
	}
	themeBtn := widget.NewButton(themeLabel, a.toggleTheme)
	themeBtn.Importance = widget.LowImportance

	settingsBtn := widget.NewButtonWithIcon("Settings", theme.SettingsIcon(), a.openSettings)
	settingsBtn.Importance = widget.LowImportance

	newBtn := primaryButton("New reminder", theme.ContentAddIcon(), func() { a.openEditor(0) })

	actions := container.NewHBox(
		container.NewGridWrap(fyne.NewSize(300, 40), search),
		themeBtn,
		settingsBtn,
		newBtn,
	)

	row := container.NewHBox(brand, layout.NewSpacer(), actions)

	bg := canvas.NewRectangle(Col(ColorSurface))
	bg.SetMinSize(fyne.NewSize(0, 66))
	bar := container.NewStack(bg, padSides(row, 18, 10))
	return container.NewBorder(nil, divider(), nil, nil, bar)
}

func (a *Controller) buildSidebar() fyne.CanvasObject {
	items := container.NewVBox(
		sectionLabel("REMINDERS"),
		gap(0, 4),
		a.navItem("All reminders", theme.HomeIcon(), a.stats.Open, a.isView(store.ViewAll, 0),
			func() { a.setView(store.ViewAll, 0) }),
		a.navItem("Today", theme.HistoryIcon(), a.stats.Today, a.isView(store.ViewToday, 0),
			func() { a.setView(store.ViewToday, 0) }),
		a.navItem("Upcoming", theme.NavigateNextIcon(), a.stats.Upcoming, a.isView(store.ViewUpcoming, 0),
			func() { a.setView(store.ViewUpcoming, 0) }),
		a.navItem("Overdue", theme.WarningIcon(), a.stats.Overdue, a.isView(store.ViewOverdue, 0),
			func() { a.setView(store.ViewOverdue, 0) }),
		a.navItem("Completed", theme.ConfirmIcon(), a.stats.Done, a.isView(store.ViewDone, 0),
			func() { a.setView(store.ViewDone, 0) }),
		gap(0, 8),
		divider(),
		gap(0, 8),
		container.NewHBox(
			sectionLabel("CATEGORIES"),
			layout.NewSpacer(),
			iconButton(theme.ContentAddIcon(), a.promptNewCategory),
		),
	)

	if len(a.categories) == 0 {
		items.Add(mutedRich("No categories yet"))
	}
	for _, cat := range a.categories {
		cat := cat
		selected := a.state.CategoryID == cat.ID
		items.Add(a.categoryItem(cat, a.stats.ByCategory[cat.ID], selected, func() {
			a.setView(store.ViewAll, cat.ID)
		}))
	}

	scroll := container.NewVScroll(items)
	scroll.SetMinSize(fyne.NewSize(220, 240))

	themeLabel := "Dark mode"
	if a.dark {
		themeLabel = "Light mode"
	}
	footerButtons := container.NewHBox(
		smallButton(themeLabel, a.toggleTheme),
		smallButton("Settings", a.openSettings),
		layout.NewSpacer(),
		text("v"+version.Version, 10, fyne.TextStyle{}, Col(ColorMuted)),
	)
	footer := container.NewVBox(divider(), footerButtons)

	body := container.NewBorder(nil, footer, nil, nil, scroll)
	bg := canvas.NewRectangle(Col(ColorSurfaceAlt))
	return container.NewStack(bg, padSides(body, 8, 10))
}

func (a *Controller) navItem(label string, icon fyne.Resource, count int, selected bool, tap func()) fyne.CanvasObject {
	labelColor := Col(theme.ColorNameForeground)
	if selected {
		labelColor = Col(theme.ColorNamePrimary)
	}
	name := text(label, 13, fyne.TextStyle{Bold: selected}, labelColor)
	iconObj := container.NewGridWrap(fyne.NewSize(18, 18), widget.NewIcon(icon))
	var right fyne.CanvasObject = gap(0, 0)
	if count > 0 {
		right = pill(fmt.Sprintf("%d", count), Col(theme.ColorNameForeground), Col(ColorSurface))
	}
	row := container.NewBorder(nil, nil, iconObj, right, name)
	card := NewCard(row)
	card.Padding = 9
	card.Radius = 10
	card.Selected = selected
	card.OnTapped = tap
	return card
}

func (a *Controller) categoryItem(cat model.Category, count int, selected bool, tap func()) fyne.CanvasObject {
	col := hexOr(cat.Color, Col(theme.ColorNamePrimary))
	labelColor := Col(theme.ColorNameForeground)
	if selected {
		labelColor = col
	}
	var right fyne.CanvasObject = gap(0, 0)
	if count > 0 {
		right = text(fmt.Sprintf("%d", count), 12, fyne.TextStyle{}, Col(ColorMuted))
	}
	row := container.NewBorder(nil, nil,
		colorDot(cat.Color, 12),
		right,
		text(cat.Name, 13, fyne.TextStyle{Bold: selected}, labelColor),
	)
	card := NewCard(row)
	card.Padding = 8
	card.Radius = 9
	card.Selected = selected
	card.OnTapped = tap
	return card
}

func (a *Controller) isView(v store.View, categoryID int64) bool {
	return a.state.View == v && a.state.CategoryID == categoryID
}

func (a *Controller) renderSidebar() {
	if a.sidebarHost == nil {
		return
	}
	a.sidebarHost.Objects = []fyne.CanvasObject{a.buildSidebar()}
	a.sidebarHost.Refresh()
}
