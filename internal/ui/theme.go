package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Theme is Q-Reminder's custom Fyne theme. The chosen variant is fixed so the
// app looks identical regardless of the operating system theme.
type Theme struct {
	dark bool
	base fyne.Theme
}

// NewTheme creates a dark or light app theme.
func NewTheme(dark bool) *Theme {
	base := theme.LightTheme()
	if dark {
		base = theme.DarkTheme()
	}
	return &Theme{dark: dark, base: base}
}

// Dark reports whether this theme is the dark variant.
func (t *Theme) Dark() bool { return t != nil && t.dark }

// Palette returns the concrete colours for the theme.
func (t *Theme) Palette() Palette {
	if t != nil && t.dark {
		return darkPalette
	}
	return lightPalette
}

// Color implements fyne.Theme.
func (t *Theme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	p := t.Palette()
	switch name {
	case ColorSurface:
		return p.Surface
	case ColorSurfaceAlt:
		return p.SurfaceAlt
	case ColorMuted:
		return p.Muted
	case ColorPrimarySoft:
		return p.PrimarySoft
	case ColorBorder:
		return p.Border
	case ColorOnPrimary:
		return p.OnPrimary
	case ColorDanger:
		return p.Danger
	case ColorSuccess:
		return p.Success
	case ColorWarning:
		return p.Warning

	case theme.ColorNameBackground:
		return p.Bg
	case theme.ColorNameForeground:
		return p.Text
	case theme.ColorNameDisabled, theme.ColorNamePlaceHolder:
		return p.Muted
	case theme.ColorNameButton:
		return p.SurfaceAlt
	case theme.ColorNameDisabledButton:
		return p.Surface
	case theme.ColorNamePrimary, theme.ColorNameHyperlink, theme.ColorNameFocus:
		return p.Primary
	case theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnError,
		theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning:
		return p.OnPrimary
	case theme.ColorNameError:
		return p.Danger
	case theme.ColorNameSuccess:
		return p.Success
	case theme.ColorNameWarning:
		return p.Warning
	case theme.ColorNameHover, theme.ColorNamePressed:
		return p.Hover
	case theme.ColorNameHeaderBackground, theme.ColorNameMenuBackground,
		theme.ColorNameOverlayBackground:
		return p.Surface
	case theme.ColorNameInputBackground:
		return p.SurfaceAlt
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return p.Border
	case theme.ColorNameSelection:
		return withAlpha(p.Primary, 60)
	case theme.ColorNameScrollBar:
		return withAlpha(p.Muted, 150)
	case theme.ColorNameScrollBarBackground:
		return withAlpha(p.Border, 80)
	case theme.ColorNameShadow:
		return color.NRGBA{A: 70}
	}
	return t.base.Color(name, variant)
}

// Font implements fyne.Theme.
func (t *Theme) Font(style fyne.TextStyle) fyne.Resource { return t.base.Font(style) }

// Icon implements fyne.Theme.
func (t *Theme) Icon(name fyne.ThemeIconName) fyne.Resource { return t.base.Icon(name) }

// Size implements fyne.Theme.
func (t *Theme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		return 8
	case theme.SizeNameCaptionText:
		return 12
	case theme.SizeNameText:
		return 14
	case theme.SizeNameSubHeadingText:
		return 17
	case theme.SizeNameHeadingText:
		return 22
	case theme.SizeNameSeparatorThickness:
		return 1
	case theme.SizeNameScrollBar:
		return 10
	}
	return t.base.Size(name)
}

// Col reads a colour from the current theme.
func Col(name fyne.ThemeColorName) color.Color {
	app := fyne.CurrentApp()
	if app == nil {
		return lightPalette.Text
	}
	return app.Settings().Theme().Color(name, theme.VariantDark)
}

// PaletteNow returns the palette of the active theme, falling back to the
// light palette during tests or very early startup.
func PaletteNow() Palette {
	app := fyne.CurrentApp()
	if app == nil {
		return lightPalette
	}
	if th, ok := app.Settings().Theme().(*Theme); ok {
		return th.Palette()
	}
	return lightPalette
}
