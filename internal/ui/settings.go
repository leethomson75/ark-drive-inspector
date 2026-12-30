package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// buildSettingsTab is the Settings tab: app info and the theme toggle.
func (s *appState) buildSettingsTab() fyne.CanvasObject {
	themeSelect := widget.NewRadioGroup([]string{"Dark", "Light"}, func(choice string) {
		s.setLightMode(choice == "Light")
	})
	themeSelect.Horizontal = true
	if s.lightMode {
		themeSelect.SetSelected("Light")
	} else {
		themeSelect.SetSelected("Dark")
	}

	return container.NewPadded(container.NewVBox(
		widget.NewLabelWithStyle("Settings", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("ARK Drive Inspector v"+appVersion),
		widget.NewLabel("Part of The ARK Toolbox, built for ARK Engineers."),
		widget.NewSeparator(),
		widget.NewLabelWithStyle("Theme", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		themeSelect,
	))
}
