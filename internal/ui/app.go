// Package ui implements the ARK Drive Inspector's desktop window: a
// two-tab app, Health (SMART/NVMe status per physical drive) and Space
// (what's taking up room on a drive).
package ui

import (
	_ "embed"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"

	"github.com/leethomson75/ark-drive-inspector/internal/selfupdate"
	"github.com/leethomson75/ark-drive-inspector/internal/smart"
	"github.com/leethomson75/ark-drive-inspector/internal/space"
)

//go:embed assets/ark-icon.png
var arkIconPNG []byte

//go:embed assets/ark-logo.png
var arkLogoPNG []byte

const appVersion = "1.8.1"
const appTitle = "ARK Drive Inspector"

// manifestURL is where this app's own version.json is published --
// Settings > Updates checks it to see if a newer build is available.
const manifestURL = "https://ark-toolbox.netlify.app/version-ark-drive-inspector.json"

// appState holds everything both tabs' widgets and handlers need. It's
// one struct covering both tabs (rather than two separate ones) because
// both need the shared fyneApp/window for dialogs and file-save, and
// splitting it in two would just mean passing that pair around twice.
type appState struct {
	fyneApp fyne.App
	window  fyne.Window

	// Sidebar navigation
	content   *fyne.Container
	navByKey  map[string]*navEntry
	activeKey string

	// Theme (Dark/Light/Auto), chosen in Settings and persisted across
	// launches.
	themeMode string

	// Settings > Updates
	updatesStatus    *widget.Label
	updatesApplyBtn  *widget.Button
	updatesFound     *selfupdate.Info
	autoCheckUpdates bool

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

// Preference keys, persisted via Fyne's Preferences API (a per-app-ID
// file/registry entry -- the same mechanism used for every setting below).
const (
	lightModePreferenceKey  = "lightMode" // legacy bool, from before the Dark/Light/Auto picker existed
	themeModePreferenceKey  = "themeMode" // "dark", "light" or "auto"
	autoUpdatePreferenceKey = "autoCheckForUpdates"
)

// Run builds and shows the main window, blocking until it is closed.
func Run() {
	a := app.NewWithID("com.rcstechnologies.ark-drive-inspector")
	themeMode := a.Preferences().StringWithFallback(themeModePreferenceKey, legacyThemeMode(a))
	a.Settings().SetTheme(newArkTheme(themeMode))
	icon := fyne.NewStaticResource("ark-icon.png", arkIconPNG)
	a.SetIcon(icon)

	w := a.NewWindow(appTitle + " v" + appVersion)
	w.SetIcon(icon)
	w.Resize(fyne.NewSize(980, 620))

	s := &appState{
		fyneApp:          a,
		window:           w,
		navByKey:         map[string]*navEntry{},
		themeMode:        themeMode,
		autoCheckUpdates: a.Preferences().BoolWithFallback(autoUpdatePreferenceKey, true),
	}

	w.SetContent(s.buildRootLayout())
	s.selectPage("home")

	if s.autoCheckUpdates {
		go s.checkForUpdatesInBackground()
	}

	w.ShowAndRun()
}

// legacyThemeMode reads the old boolean lightMode preference (from before
// the Dark/Light/Auto picker existed) so upgrading doesn't reset anyone's
// choice back to Dark.
func legacyThemeMode(a fyne.App) string {
	if a.Preferences().BoolWithFallback(lightModePreferenceKey, false) {
		return themeModeLight
	}
	return themeModeDark
}

// setThemeMode switches the app's theme live (no restart needed) and
// persists the choice for next launch.
func (s *appState) setThemeMode(mode string) {
	s.themeMode = mode
	s.fyneApp.Preferences().SetString(themeModePreferenceKey, mode)
	s.fyneApp.Settings().SetTheme(newArkTheme(mode))
}

// setAutoCheckUpdates persists the "Automatically check for updates on
// launch" preference.
func (s *appState) setAutoCheckUpdates(on bool) {
	s.autoCheckUpdates = on
	s.fyneApp.Preferences().SetBool(autoUpdatePreferenceKey, on)
}
