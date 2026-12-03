package ui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
)

// Custom colour names are queried by Q-Reminder's own widgets in addition to
// the standard names understood by Fyne.
const (
	ColorSurface     fyne.ThemeColorName = "qSurface"
	ColorSurfaceAlt  fyne.ThemeColorName = "qSurfaceAlt"
	ColorMuted       fyne.ThemeColorName = "qMuted"
	ColorPrimarySoft fyne.ThemeColorName = "qPrimarySoft"
	ColorBorder      fyne.ThemeColorName = "qBorder"
	ColorOnPrimary   fyne.ThemeColorName = "qOnPrimary"
	ColorDanger      fyne.ThemeColorName = "qDanger"
	ColorSuccess     fyne.ThemeColorName = "qSuccess"
	ColorWarning     fyne.ThemeColorName = "qWarning"
)

// Palette holds the concrete colours used by the custom widgets.
type Palette struct {
	Dark        bool
	Bg          color.Color
	Surface     color.Color
	SurfaceAlt  color.Color
	Border      color.Color
	Text        color.Color
	Muted       color.Color
	Primary     color.Color
	PrimarySoft color.Color
	Hover       color.Color
	OnPrimary   color.Color
	Success     color.Color
	Warning     color.Color
	Danger      color.Color
}

func hexColor(s string) color.Color {
	c, err := ParseHex(s)
	if err != nil {
		return color.NRGBA{R: 124, G: 92, B: 255, A: 255}
	}
	return c
}

// ParseHex converts #RGB, #RRGGBB or #RRGGBBAA into a colour.
func ParseHex(s string) (color.Color, error) {
	s = strings.TrimSpace(strings.TrimPrefix(s, "#"))
	switch len(s) {
	case 3:
		s = string([]byte{s[0], s[0], s[1], s[1], s[2], s[2]})
	case 6, 8:
	default:
		return nil, fmt.Errorf("invalid colour %q", s)
	}
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return nil, err
	}
	if len(s) == 6 {
		return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 255}, nil
	}
	return color.NRGBA{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}, nil
}

func withAlpha(c color.Color, a uint8) color.Color {
	r, g, b, _ := c.RGBA()
	return color.NRGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: a}
}

var darkPalette = Palette{
	Dark:        true,
	Bg:          hexColor("#0E1017"),
	Surface:     hexColor("#161923"),
	SurfaceAlt:  hexColor("#1C2030"),
	Border:      hexColor("#262B3B"),
	Text:        hexColor("#E9ECF5"),
	Muted:       hexColor("#98A1B6"),
	Primary:     hexColor("#7C5CFF"),
	PrimarySoft: hexColor("#272146"),
	Hover:       hexColor("#232838"),
	OnPrimary:   hexColor("#FFFFFF"),
	Success:     hexColor("#34D399"),
	Warning:     hexColor("#FBBF24"),
	Danger:      hexColor("#F87171"),
}

var lightPalette = Palette{
	Dark:        false,
	Bg:          hexColor("#F5F6FB"),
	Surface:     hexColor("#FFFFFF"),
	SurfaceAlt:  hexColor("#EEF0F8"),
	Border:      hexColor("#E1E4EF"),
	Text:        hexColor("#1A1D27"),
	Muted:       hexColor("#6C7488"),
	Primary:     hexColor("#6C4DF6"),
	PrimarySoft: hexColor("#EEE9FF"),
	Hover:       hexColor("#F2F3FA"),
	OnPrimary:   hexColor("#FFFFFF"),
	Success:     hexColor("#059669"),
	Warning:     hexColor("#D97706"),
	Danger:      hexColor("#DC2626"),
}
