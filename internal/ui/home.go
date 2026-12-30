package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

// buildHomeTab is the landing page: the ARK brand emblem (wordmark
// included), centered on a fixed black backdrop. The backdrop is
// deliberately NOT theme-driven -- the source artwork is flattened onto
// black, so pinning the page itself to black is what makes it look right.
func (s *appState) buildHomeTab() fyne.CanvasObject {
	bg := canvas.NewRectangle(color.Black)

	logo := canvas.NewImageFromResource(fyne.NewStaticResource("ark-logo.png", arkLogoPNG))
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(280, 280))

	subtitle := canvas.NewText("Part of The ARK Toolbox, built for ARK Engineers.", color.NRGBA{R: 0xc0, G: 0xc8, B: 0xe0, A: 0xff})
	subtitle.Alignment = fyne.TextAlignCenter

	content := container.NewCenter(container.NewVBox(
		container.NewCenter(logo),
		subtitle,
	))

	return container.NewStack(bg, content)
}
