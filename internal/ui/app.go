// Package ui implements the ARK Drive Inspector's desktop window: a
// two-tab app, Health (SMART/NVMe status per physical drive) and Space
// (what's taking up room on a drive).
package ui

import (
	_ "embed"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/leethomson75/ark-drive-inspector/internal/smart"
	"github.com/leethomson75/ark-drive-inspector/internal/space"
)

//go:embed assets/ark-icon.png
var arkIconPNG []byte

const appVersion = "1.6.0"
const appTitle = "ARK Drive Inspector"

// appState holds everything both tabs' widgets and handlers need. It's
// one struct covering both tabs (rather than two separate ones) because
// both need the shared fyneApp/window for dialogs and file-save, and
// splitting it in two would just mean passing that pair around twice.
type appState struct {
	fyneApp fyne.App
	window  fyne.Window

	// Theme (light/dark), chosen in Settings and persisted across launches.
	lightMode bool

	// Health tab
	healthMu       sync.Mutex
	drives         []smart.Drive
	healthScanning bool
	healthTable    *widget.Table
	healthStatus   *widget.Label
	healthScanBtn  *widget.Button

	// Space tab
	spaceMu         sync.Mutex
	spaceResult     *space.ScanResult
	spaceTree       *space.Tree // full per-directory rollup from the last real disk walk; drilling within it is a cached lookup, not a re-scan
	spaceScanning   bool
	spaceHistory    []string // back-stack of previously viewed paths
	spaceForward    []string // forward-stack: paths you've gone Back from, so Forward can return to them
	spaceChildTable *widget.Table
	spaceLargeTable *widget.Table
	spaceTreemap    *spaceTreemapView
	spaceStatusText string // last "real" status line (totals/errors), restored after a treemap-tile hover ends
	spacePathEntry  *widget.Entry
	spaceVolumeSel  *widget.Select
	spaceVolumeInfo *widget.Label // "Total: X   Used: Y (Z%)   Free: W (V%)" for whatever volume was last scanned
	spaceStatus     *widget.Label
	spaceProgress   *widget.ProgressBarInfinite
	spaceBackBtn    *widget.Button
	spaceForwardBtn *widget.Button
	spaceScanBtn    *widget.Button
	spaceRescanBtn  *widget.Button
	spaceActionsBtn *widget.Button
	spaceSelPath    string // currently selected row's path, from either table; "" if nothing selected
	spaceSelIsDir   bool
}

// lightModePreferenceKey is where the user's light/dark choice is
// persisted (Fyne's Preferences API, backed by a per-app-ID file/registry
// entry -- the same mechanism used for any other app setting).
const lightModePreferenceKey = "lightMode"

// Run builds and shows the main window, blocking until it is closed.
func Run() {
	a := app.NewWithID("com.rcstechnologies.ark-drive-inspector")
	lightMode := a.Preferences().BoolWithFallback(lightModePreferenceKey, false)
	a.Settings().SetTheme(arkTheme{light: lightMode})
	icon := fyne.NewStaticResource("ark-icon.png", arkIconPNG)
	a.SetIcon(icon)

	w := a.NewWindow(appTitle + " v" + appVersion)
	w.SetIcon(icon)
	w.Resize(fyne.NewSize(980, 620))

	s := &appState{fyneApp: a, window: w, lightMode: lightMode}

	tabs := container.NewAppTabs(
		container.NewTabItem("Health", s.buildHealthTab()),
		container.NewTabItem("Space", s.buildSpaceTab()),
		container.NewTabItem("Settings", s.buildSettingsTab()),
	)
	w.SetContent(tabs)
	w.ShowAndRun()
}

// setLightMode switches the app's theme live (no restart needed) and
// persists the choice for next launch.
func (s *appState) setLightMode(light bool) {
	s.lightMode = light
	s.fyneApp.Preferences().SetBool(lightModePreferenceKey, light)
	s.fyneApp.Settings().SetTheme(arkTheme{light: light})
}
