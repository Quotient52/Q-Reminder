package ui

import (
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/quotient52/q-reminder/internal/model"
)

var categoryPalette = []struct {
	Name string
	Hex  string
}{
	{"Purple", "#7C5CFF"},
	{"Blue", "#3B82F6"},
	{"Green", "#22C55E"},
	{"Amber", "#F59E0B"},
	{"Pink", "#EC4899"},
	{"Teal", "#14B8A6"},
}

func categoryColor(name string) string {
	for _, c := range categoryPalette {
		if c.Name == name {
			return c.Hex
		}
	}
	return categoryPalette[0].Hex
}

func categoryColorName(hex string) string {
	for _, c := range categoryPalette {
		if c.Hex == hex {
			return c.Name
		}
	}
	return categoryPalette[0].Name
}

func (a *Controller) promptNewCategory() { a.newCategoryDialog(nil) }

func (a *Controller) newCategoryDialog(done func()) {
	name := widget.NewEntry()
	name.SetPlaceHolder("Category name")
	names := make([]string, len(categoryPalette))
	for i, c := range categoryPalette {
		names[i] = c.Name
	}
	colorSel := widget.NewSelect(names, nil)
	colorSel.SetSelectedIndex(0)

	form := container.NewVBox(
		text("NEW CATEGORY", 11, fyne.TextStyle{Bold: true}, Col(ColorMuted)),
		gap(0, 6),
		name,
		gap(0, 8),
		text("Colour", 12, fyne.TextStyle{}, Col(ColorMuted)),
		colorSel,
	)

	d := dialog.NewCustomConfirm("New category", "Create", "Cancel", form, func(ok bool) {
		if !ok {
			return
		}
		if _, err := a.store.CreateCategory(context.Background(), name.Text, categoryColor(colorSel.Selected)); err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		a.refresh()
		if done != nil {
			done()
		}
	}, a.win)
	d.Resize(fyne.NewSize(380, 330))
	d.Show()
}

func (a *Controller) editCategory(cat model.Category, done func()) {
	name := widget.NewEntry()
	name.SetText(cat.Name)
	names := make([]string, len(categoryPalette))
	for i, c := range categoryPalette {
		names[i] = c.Name
	}
	colorSel := widget.NewSelect(names, nil)
	colorSel.SetSelected(categoryColorName(cat.Color))

	form := container.NewVBox(
		text("CATEGORY NAME", 11, fyne.TextStyle{Bold: true}, Col(ColorMuted)),
		name,
		gap(0, 8),
		text("Colour", 12, fyne.TextStyle{}, Col(ColorMuted)),
		colorSel,
	)
	d := dialog.NewCustomConfirm("Edit category", "Save", "Cancel", form, func(ok bool) {
		if !ok {
			return
		}
		if err := a.store.UpdateCategory(context.Background(), cat.ID, name.Text, categoryColor(colorSel.Selected)); err != nil {
			dialog.ShowError(err, a.win)
			return
		}
		a.refresh()
		if done != nil {
			done()
		}
	}, a.win)
	d.Resize(fyne.NewSize(380, 300))
	d.Show()
}

func (a *Controller) deleteCategory(cat model.Category, done func()) {
	a.confirm("Delete category", fmt.Sprintf(
		"Delete %q? Its reminders will be kept and become uncategorised.", cat.Name), func() {
		if err := a.store.DeleteCategory(context.Background(), cat.ID); err != nil {
			a.showError("Could not delete category", err)
			return
		}
		a.refresh()
		if done != nil {
			done()
		}
	})
}

func (a *Controller) openCategoryManager() {
	host := container.NewVBox()
	var d *dialog.CustomDialog

	var rebuild func()
	rebuild = func() {
		host.Objects = nil
		for _, cat := range a.categories {
			cat := cat
			row := container.NewBorder(nil, nil,
				colorDot(cat.Color, 12),
				container.NewHBox(
					iconButton(theme.DocumentCreateIcon(), func() { a.editCategory(cat, rebuild) }),
					iconButton(theme.DeleteIcon(), func() { a.deleteCategory(cat, rebuild) }),
				),
				container.NewVBox(
					text(cat.Name, 13, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground)),
					text(fmt.Sprintf("%d open", a.stats.ByCategory[cat.ID]), 11, fyne.TextStyle{}, Col(ColorMuted)),
				),
			)
			card := NewCard(row)
			card.Padding = 10
			card.Radius = 10
			host.Add(card)
			host.Add(gap(0, 6))
		}
		if len(a.categories) == 0 {
			host.Add(mutedRich("No categories yet."))
		}
		host.Refresh()
	}
	rebuild()

	addBtn := primaryButton("New category", theme.ContentAddIcon(), func() {
		a.newCategoryDialog(func() {
			rebuild()
			if d != nil {
				d.Resize(fyne.NewSize(480, 480))
			}
		})
	})
	scroll := container.NewVScroll(host)
	scroll.SetMinSize(fyne.NewSize(400, 300))
	content := container.NewBorder(nil, container.NewVBox(gap(0, 8), addBtn), nil, nil, scroll)
	d = dialog.NewCustom("Categories", "Done", content, a.win)
	d.Resize(fyne.NewSize(500, 480))
	d.Show()
}
