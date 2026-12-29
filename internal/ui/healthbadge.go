package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"

	"github.com/leethomson75/ark-drive-inspector/internal/smart"
)

var healthBadgeColors = map[smart.HealthStatus]color.Color{
	smart.HealthGood:    color.NRGBA{R: 0x43, G: 0xa0, B: 0x47, A: 0xff}, // green
	smart.HealthCaution: color.NRGBA{R: 0xfb, G: 0x8c, B: 0x00, A: 0xff}, // amber
	smart.HealthBad:     color.NRGBA{R: 0xe5, G: 0x39, B: 0x35, A: 0xff}, // red
	smart.HealthUnknown: color.NRGBA{R: 0x75, G: 0x75, B: 0x75, A: 0xff}, // grey
}

// NewHealthBadge renders a drive's health verdict the same way
// ark-ip-scanner renders device types: a small, fixed-size coloured
// rectangle with a short label, so it always renders identically
// regardless of which fonts/emoji the engineer's Windows machine happens
// to have installed.
func NewHealthBadge(status smart.HealthStatus) fyne.CanvasObject {
	bg := healthBadgeColors[status]
	if bg == nil {
		bg = healthBadgeColors[smart.HealthUnknown]
	}
	rect := canvas.NewRectangle(bg)
	rect.CornerRadius = 6
	rect.SetMinSize(fyne.NewSize(64, 24))

	text := canvas.NewText(string(status), color.White)
	text.TextStyle = fyne.TextStyle{Bold: true}
	text.Alignment = fyne.TextAlignCenter
	text.TextSize = 11

	return container.NewStack(rect, container.NewCenter(text))
}
