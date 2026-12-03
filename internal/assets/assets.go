// Package assets embeds the Q-Reminder artwork so the compiled executable is
// completely self-contained.
package assets

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"strconv"
	"sync"

	"fyne.io/fyne/v2"
	"golang.org/x/image/draw"
)

//go:embed icon.png
var iconPNG []byte

//go:embed tray.png
var trayPNG []byte

var (
	iconOnce sync.Once
	iconRes  fyne.Resource

	trayOnce sync.Once
	trayRes  fyne.Resource

	scaleMu    sync.Mutex
	scaleCache = map[int]fyne.Resource{}
)

// Icon returns the application icon as a Fyne resource.
func Icon() fyne.Resource {
	iconOnce.Do(func() {
		iconRes = fyne.NewStaticResource("q-reminder.png", iconPNG)
	})
	return iconRes
}

// TrayIcon returns the small icon used by the system tray.
func TrayIcon() fyne.Resource {
	trayOnce.Do(func() {
		trayRes = fyne.NewStaticResource("q-reminder-tray.png", trayPNG)
	})
	return trayRes
}

// Scaled returns an icon resized to size x size pixels. Results are cached so
// repeated window/theme rebuilds do not re-encode the image.
func Scaled(size int) fyne.Resource {
	if size <= 0 {
		return Icon()
	}
	scaleMu.Lock()
	defer scaleMu.Unlock()
	if r, ok := scaleCache[size]; ok {
		return r
	}

	src, _, err := image.Decode(bytes.NewReader(iconPNG))
	if err != nil {
		scaleCache[size] = Icon()
		return scaleCache[size]
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		scaleCache[size] = Icon()
		return scaleCache[size]
	}
	res := fyne.NewStaticResource("q-reminder-"+strconv.Itoa(size)+".png", buf.Bytes())
	scaleCache[size] = res
	return res
}
