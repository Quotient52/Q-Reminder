package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func layoutSpacer() fyne.CanvasObject { return layout.NewSpacer() }

func text(s string, size float32, style fyne.TextStyle, col color.Color) *canvas.Text {
	t := canvas.NewText(s, col)
	t.TextSize = size
	t.TextStyle = style
	return t
}

func strongText(s string) *canvas.Text {
	return text(s, 15, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground))
}

func mutedRich(s string) *widget.RichText {
	rt := widget.NewRichText(&widget.TextSegment{
		Text:  s,
		Style: widget.RichTextStyle{ColorName: ColorMuted, SizeName: theme.SizeNameCaptionText},
	})
	rt.Wrapping = fyne.TextWrapWord
	return rt
}

func sectionLabel(s string) *canvas.Text {
	return text(s, 11, fyne.TextStyle{Bold: true}, Col(ColorMuted))
}

func headingText(s string) *canvas.Text {
	return text(s, 26, fyne.TextStyle{Bold: true}, Col(theme.ColorNameForeground))
}

func dot(col color.Color, size float32) fyne.CanvasObject {
	c := canvas.NewCircle(col)
	return container.NewGridWrap(fyne.NewSize(size, size), c)
}

func colorDot(hex string, size float32) fyne.CanvasObject {
	c, err := ParseHex(hex)
	if err != nil {
		c = Col(theme.ColorNamePrimary)
	}
	return dot(c, size)
}

func pill(label string, fg, bg color.Color) fyne.CanvasObject {
	rect := canvas.NewRectangle(bg)
	rect.CornerRadius = 8
	t := text(label, 11, fyne.TextStyle{Bold: true}, fg)
	return container.NewStack(rect, container.NewPadded(t))
}

func divider() fyne.CanvasObject {
	r := canvas.NewRectangle(Col(ColorBorder))
	r.SetMinSize(fyne.NewSize(0, 1))
	return r
}

func gap(w, h float32) fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(w, h))
	return r
}

func iconImage(res fyne.Resource, size float32) fyne.CanvasObject {
	img := canvas.NewImageFromResource(res)
	img.FillMode = canvas.ImageFillContain
	img.SetMinSize(fyne.NewSize(size, size))
	return container.NewGridWrap(fyne.NewSize(size, size), img)
}

func primaryButton(label string, icon fyne.Resource, tapped func()) *widget.Button {
	b := widget.NewButtonWithIcon(label, icon, tapped)
	b.Importance = widget.HighImportance
	return b
}

func ghostButton(label string, icon fyne.Resource, tapped func()) *widget.Button {
	b := widget.NewButtonWithIcon(label, icon, tapped)
	b.Importance = widget.LowImportance
	return b
}

func iconButton(icon fyne.Resource, tapped func()) *widget.Button {
	b := widget.NewButtonWithIcon("", icon, tapped)
	b.Importance = widget.LowImportance
	return b
}

func priorityPill(p modelPriority) fyne.CanvasObject {
	col := hexOr(p.HexColor(), Col(ColorMuted))
	return pill(p.Label(), col, withAlpha(col, 36))
}

// modelPriority keeps the helper signature readable without importing model
// into every tiny UI helper.
type modelPriority interface {
	Label() string
	HexColor() string
}

func hexOr(hex string, fallback color.Color) color.Color {
	if c, err := ParseHex(hex); err == nil {
		return c
	}
	return fallback
}

func dueColor(overdue, today bool) color.Color {
	p := PaletteNow()
	switch {
	case overdue:
		return p.Danger
	case today:
		return p.Primary
	default:
		return p.Muted
	}
}

func center(obj fyne.CanvasObject) fyne.CanvasObject {
	return container.NewCenter(obj)
}
