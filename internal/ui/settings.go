package ui

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// buildSettingsTab is this app's Settings page: a tabbed layout
// mirroring CCleaner's own Settings (General / Updates / Privacy /
// About) -- Menu and Scheduling are left out, since this app has no
// sidebar to reorganize and no scheduled-task feature.
func (s *appState) buildSettingsTab() fyne.CanvasObject {
	return container.NewAppTabs(
		container.NewTabItem("General", container.NewPadded(s.buildSettingsGeneralTab())),
		container.NewTabItem("Updates", container.NewPadded(s.buildSettingsUpdatesTab())),
		container.NewTabItem("Privacy", container.NewPadded(buildSettingsPrivacyTab())),
		container.NewTabItem("About", container.NewPadded(buildSettingsAboutTab())),
	)
}

// buildSettingsGeneralTab holds the visual Theme picker: a small preview
// swatch for each of Dark / Light / Auto, with a shared radio row beneath
// them to make the actual selection.
func (s *appState) buildSettingsGeneralTab() fyne.CanvasObject {
	swatches := container.NewHBox(
		container.NewVBox(container.NewCenter(themeSwatch(arkSidebar, arkRaised, arkAction)), centeredLabel("Dark")),
		container.NewVBox(container.NewCenter(themeSwatch(arkBgLight, arkRaisedLight, arkAction)), centeredLabel("Light")),
		container.NewVBox(container.NewCenter(themeSwatch(arkBgLight, arkSidebar, arkAction)), centeredLabel("Auto")),
	)

	themeSelect := widget.NewRadioGroup([]string{"Dark", "Light", "Auto"}, func(choice string) {
		switch choice {
		case "Light":
			s.setThemeMode(themeModeLight)
		case "Auto":
			s.setThemeMode(themeModeAuto)
		default:
			s.setThemeMode(themeModeDark)
		}
	})
	themeSelect.Horizontal = true
	switch s.themeMode {
	case themeModeLight:
		themeSelect.SetSelected("Light")
	case themeModeAuto:
		themeSelect.SetSelected("Auto")
	default:
		themeSelect.SetSelected("Dark")
	}

	return container.NewVBox(
		widget.NewLabelWithStyle("Personalize your experience", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel("Theme"),
		widget.NewLabel("Choose how "+appTitle+" looks. Auto follows your Windows light/dark setting."),
		swatches,
		themeSelect,
	)
}

// buildSettingsUpdatesTab checks for and applies new builds of this app.
func (s *appState) buildSettingsUpdatesTab() fyne.CanvasObject {
	s.updatesStatus = widget.NewLabel("")
	s.updatesStatus.Wrapping = fyne.TextWrapWord
	s.refreshUpdatesStatusText()

	checkBtn := widget.NewButton("Check Now", func() { s.checkForUpdatesNow() })
	s.updatesApplyBtn = widget.NewButton("Download & Install Update", func() { s.downloadAndApplyUpdate() })
	if s.updatesFound == nil {
		s.updatesApplyBtn.Disable()
	}

	autoCheck := widget.NewCheck("Automatically check for updates on launch", func(on bool) {
		s.setAutoCheckUpdates(on)
	})
	autoCheck.SetChecked(s.autoCheckUpdates)

	return container.NewVBox(
		widget.NewLabelWithStyle("Updates", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		s.updatesStatus,
		container.NewHBox(checkBtn, s.updatesApplyBtn),
		autoCheck,
		widget.NewLabel("Updates are downloaded over HTTPS and checked against a published checksum before they're applied; nothing is installed until you confirm the restart."),
	)
}

// buildSettingsPrivacyTab states plainly what this app does and doesn't
// send over the network.
func buildSettingsPrivacyTab() fyne.CanvasObject {
	return container.NewVBox(
		widget.NewLabelWithStyle("Privacy", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(appTitle+" doesn't collect telemetry, and nothing it reads from your drives is sent anywhere."),
		widget.NewLabel("The only network call it makes is checking ark-toolbox.netlify.app for a newer version of this app."),
	)
}

// buildSettingsAboutTab replaces the old plain app-info block.
func buildSettingsAboutTab() fyne.CanvasObject {
	return container.NewVBox(
		widget.NewLabelWithStyle("About", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		widget.NewLabel(appTitle+" v"+appVersion),
		widget.NewLabel("Part of The ARK Toolbox, built for ARK Engineers."),
	)
}

// centeredLabel is a small helper for labeling a swatch underneath it.
func centeredLabel(text string) fyne.CanvasObject {
	l := widget.NewLabel(text)
	l.Alignment = fyne.TextAlignCenter
	return container.NewCenter(l)
}

// themeSwatch draws a small preview of a theme's look: a background
// panel, a sidebar strip down the left, and a few accent-colored bars
// standing in for nav rows -- enough to tell Dark/Light/Auto apart at a
// glance without needing real screenshots baked into the binary.
func themeSwatch(bg, sidebar, accent color.Color) fyne.CanvasObject {
	const w, h float32 = 120, 72

	base := canvas.NewRectangle(bg)
	base.StrokeColor = color.NRGBA{A: 0x55}
	base.StrokeWidth = 1
	base.Resize(fyne.NewSize(w, h))
	base.Move(fyne.NewPos(0, 0))
	// container.NewWithoutLayout below has no Layout, so its own MinSize()
	// is just the max of its children's MinSize -- a plain canvas.Rectangle
	// reports (1,1) regardless of the Resize call above. Without this, the
	// swatch reported almost no size to the HBox that lays out Dark/Light/
	// Auto side by side, so the three swatches ended up stacked on top of
	// each other instead of spaced out.
	base.SetMinSize(fyne.NewSize(w, h))

	side := canvas.NewRectangle(sidebar)
	side.Resize(fyne.NewSize(w*0.32, h))
	side.Move(fyne.NewPos(0, 0))

	rows := container.NewWithoutLayout(base, side)
	for i := 0; i < 4; i++ {
		lineW := w * 0.46
		if i == 2 {
			lineW = w * 0.30
		}
		line := canvas.NewRectangle(accent)
		line.Resize(fyne.NewSize(lineW, 5))
		line.Move(fyne.NewPos(w*0.42, 10+float32(i)*15))
		rows.Add(line)
	}
	rows.Resize(fyne.NewSize(w, h))
	return rows
}
