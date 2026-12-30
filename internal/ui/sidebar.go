package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// navEntry is one sidebar destination: its page key, nav button, builder
// and (once visited) its built, cached page.
type navEntry struct {
	key    string
	button *widget.Button
	build  func() fyne.CanvasObject
	built  fyne.CanvasObject
}

// sidebarItem is one nav entry's definition, in display order.
type sidebarItem struct {
	key   string
	label string
	build func() fyne.CanvasObject
}

// sidebarItems returns every sidebar destination, Home first, matching
// ARK Cleaner's left-hand nav layout.
func (s *appState) sidebarItems() []sidebarItem {
	return []sidebarItem{
		{"home", "Home", func() fyne.CanvasObject { return s.buildHomeTab() }},
		{"health", "Health", func() fyne.CanvasObject { return s.buildHealthTab() }},
		{"space", "Space", func() fyne.CanvasObject { return s.buildSpaceTab() }},
		{"settings", "Settings", func() fyne.CanvasObject { return s.buildSettingsTab() }},
	}
}

// buildRootLayout lays out the sidebar on the left and a single content
// area on the right that selectPage swaps the contents of.
func (s *appState) buildRootLayout() fyne.CanvasObject {
	s.content = container.NewStack()
	sidebar := s.buildSidebar()
	return container.NewBorder(nil, nil, sidebar, nil, s.content)
}

// buildSidebar builds the left nav's scroll container.
func (s *appState) buildSidebar() fyne.CanvasObject {
	var rows []fyne.CanvasObject
	for i, item := range s.sidebarItems() {
		rows = append(rows, s.navLink(item.key, item.label, item.build))
		if i == 0 {
			rows = append(rows, widget.NewSeparator())
		}
	}
	box := container.NewVBox(rows...)
	scroll := container.NewVScroll(box)
	scroll.SetMinSize(fyne.NewSize(180, 0))
	return scroll
}

// navLink registers the nav entry for key and returns its sidebar button.
func (s *appState) navLink(key, label string, build func() fyne.CanvasObject) fyne.CanvasObject {
	entry := &navEntry{key: key, build: build}
	s.navByKey[key] = entry

	btn := widget.NewButton(label, func() { s.selectPage(key) })
	btn.Alignment = widget.ButtonAlignLeading
	btn.Importance = widget.LowImportance
	entry.button = btn
	return btn
}

// selectPage swaps the content area to the page for key (building it on
// first visit and reusing it after), and updates which sidebar button is
// highlighted.
func (s *appState) selectPage(key string) {
	entry, ok := s.navByKey[key]
	if !ok {
		return
	}
	if entry.built == nil {
		entry.built = entry.build()
	}
	if prev, ok := s.navByKey[s.activeKey]; ok {
		prev.button.Importance = widget.LowImportance
		prev.button.Refresh()
	}
	entry.button.Importance = widget.HighImportance
	entry.button.Refresh()
	s.activeKey = key

	s.content.Objects = []fyne.CanvasObject{container.NewPadded(entry.built)}
	s.content.Refresh()
}
