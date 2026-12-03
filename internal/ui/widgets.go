package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Card is a rounded, hoverable surface used throughout the interface.
type Card struct {
	widget.BaseWidget

	Content  fyne.CanvasObject
	Padding  float32
	Radius   float32
	Selected bool
	Accent   color.Color
	Tone     fyne.ThemeColorName
	OnTapped func()

	bg      *canvas.Rectangle
	hovered bool
}

// NewCard wraps content in a rounded surface.
func NewCard(content fyne.CanvasObject) *Card {
	c := &Card{Content: content, Padding: 14, Radius: 14}
	c.ExtendBaseWidget(c)
	return c
}

// CreateRenderer implements fyne.Widget.
func (c *Card) CreateRenderer() fyne.WidgetRenderer {
	c.bg = canvas.NewRectangle(Col(ColorSurface))
	c.bg.CornerRadius = c.Radius
	c.bg.StrokeWidth = 1
	c.bg.StrokeColor = Col(ColorBorder)
	r := &cardRenderer{card: c, objects: []fyne.CanvasObject{c.bg, c.Content}}
	r.Refresh()
	return r
}

// Tapped implements fyne.Tappable.
func (c *Card) Tapped(*fyne.PointEvent) {
	if c.OnTapped != nil {
		c.OnTapped()
	}
}

// Cursor implements desktop.Cursorable.
func (c *Card) Cursor() desktop.Cursor {
	if c.OnTapped != nil {
		return desktop.PointerCursor
	}
	return desktop.DefaultCursor
}

// MouseIn implements desktop.Hoverable.
func (c *Card) MouseIn(*desktop.MouseEvent) {
	if c.OnTapped == nil {
		return
	}
	c.hovered = true
	c.Refresh()
}

// MouseMoved implements desktop.Hoverable.
func (c *Card) MouseMoved(*desktop.MouseEvent) {}

// MouseOut implements desktop.Hoverable.
func (c *Card) MouseOut() {
	if !c.hovered {
		return
	}
	c.hovered = false
	c.Refresh()
}

// SetSelected updates the selected state and repaints the card.
func (c *Card) SetSelected(v bool) {
	c.Selected = v
	c.Refresh()
}

// SetAccent sets a coloured border and repaints the card.
func (c *Card) SetAccent(col color.Color) {
	c.Accent = col
	c.Refresh()
}

type cardRenderer struct {
	card    *Card
	objects []fyne.CanvasObject
}

func (r *cardRenderer) Layout(size fyne.Size) {
	r.card.bg.Resize(size)
	pad := r.card.Padding
	inner := fyne.NewSize(size.Width-pad*2, size.Height-pad*2)
	if inner.Width < 0 {
		inner.Width = 0
	}
	if inner.Height < 0 {
		inner.Height = 0
	}
	r.card.Content.Move(fyne.NewPos(pad, pad))
	r.card.Content.Resize(inner)
}

func (r *cardRenderer) MinSize() fyne.Size {
	inner := r.card.Content.MinSize()
	pad := r.card.Padding
	return fyne.NewSize(inner.Width+pad*2, inner.Height+pad*2)
}

func (r *cardRenderer) Refresh() {
	p := PaletteNow()
	fill := p.Surface
	switch {
	case r.card.Selected:
		fill = p.PrimarySoft
	case r.card.hovered:
		fill = p.Hover
	case r.card.Tone != "":
		fill = Col(r.card.Tone)
	}
	stroke := p.Border
	width := float32(1)
	if r.card.Selected {
		stroke = p.Primary
	}
	if r.card.Accent != nil {
		stroke = r.card.Accent
		width = 1.5
	}
	r.card.bg.FillColor = fill
	r.card.bg.StrokeColor = stroke
	r.card.bg.StrokeWidth = width
	r.card.bg.CornerRadius = r.card.Radius
	r.card.bg.Refresh()
}

func (r *cardRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *cardRenderer) Destroy()                     {}

// CheckCircle is a circular completion toggle in the style of Samsung
// Reminder's checklist controls.
type CheckCircle struct {
	widget.BaseWidget

	Checked   bool
	OnChanged func(bool)

	hovered bool
}

// NewCheckCircle creates a circular checkbox.
func NewCheckCircle(checked bool, onChanged func(bool)) *CheckCircle {
	c := &CheckCircle{Checked: checked, OnChanged: onChanged}
	c.ExtendBaseWidget(c)
	return c
}

// CreateRenderer implements fyne.Widget.
func (c *CheckCircle) CreateRenderer() fyne.WidgetRenderer {
	circle := canvas.NewCircle(color.Transparent)
	circle.StrokeWidth = 1.5
	icon := widget.NewIcon(theme.ConfirmIcon())
	r := &checkRenderer{check: c, circle: circle, icon: icon, objects: []fyne.CanvasObject{circle, icon}}
	r.Refresh()
	return r
}

// Tapped implements fyne.Tappable.
func (c *CheckCircle) Tapped(*fyne.PointEvent) {
	c.Checked = !c.Checked
	c.Refresh()
	if c.OnChanged != nil {
		c.OnChanged(c.Checked)
	}
}

// Cursor implements desktop.Cursorable.
func (c *CheckCircle) Cursor() desktop.Cursor { return desktop.PointerCursor }

// MouseIn implements desktop.Hoverable.
func (c *CheckCircle) MouseIn(*desktop.MouseEvent) { c.hovered = true; c.Refresh() }

// MouseMoved implements desktop.Hoverable.
func (c *CheckCircle) MouseMoved(*desktop.MouseEvent) {}

// MouseOut implements desktop.Hoverable.
func (c *CheckCircle) MouseOut() { c.hovered = false; c.Refresh() }

// SetChecked updates the checked state without firing the callback.
func (c *CheckCircle) SetChecked(v bool) {
	c.Checked = v
	c.Refresh()
}

type checkRenderer struct {
	check   *CheckCircle
	circle  *canvas.Circle
	icon    *widget.Icon
	objects []fyne.CanvasObject
}

func (r *checkRenderer) Layout(size fyne.Size) {
	r.circle.Move(fyne.NewPos(1, 1))
	r.circle.Resize(fyne.NewSize(size.Width-2, size.Height-2))
	r.icon.Resize(fyne.NewSize(14, 14))
	r.icon.Move(fyne.NewPos((size.Width-14)/2, (size.Height-14)/2))
}

func (r *checkRenderer) MinSize() fyne.Size { return fyne.NewSize(24, 24) }

func (r *checkRenderer) Refresh() {
	p := PaletteNow()
	if r.check.Checked {
		r.circle.FillColor = p.Primary
		r.circle.StrokeColor = p.Primary
	} else {
		r.circle.FillColor = color.Transparent
		stroke := p.Border
		if r.check.hovered {
			stroke = p.Primary
		}
		r.circle.StrokeColor = stroke
	}
	r.icon.Hidden = !r.check.Checked
	r.icon.Refresh()
	r.circle.Refresh()
}

func (r *checkRenderer) Objects() []fyne.CanvasObject { return r.objects }
func (r *checkRenderer) Destroy()                     {}
