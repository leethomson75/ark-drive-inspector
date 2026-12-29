package ui

import (
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/leethomson75/ark-drive-inspector/internal/space"
	"github.com/leethomson75/ark-drive-inspector/internal/treemap"
)

// spaceTreemapView is the WizTree-style block view of the Space tab's
// current folder: one rectangle per child (file or subfolder), sized
// proportionally to how much space it uses. It shows exactly the same
// children as the folder-list table, from the same ScanResult -- this is
// an alternate view of that data, not a separate scan or a separate
// source of truth.
type spaceTreemapView struct {
	widget.BaseWidget
	s  *appState
	mu sync.Mutex
	// children is kept rather than []treemap.Item directly so SetChildren
	// can be called straight from a space.ScanResult without the caller
	// having to convert it first.
	children []space.ChildSummary
}

func newSpaceTreemapView(s *appState) *spaceTreemapView {
	v := &spaceTreemapView{s: s}
	v.ExtendBaseWidget(v)
	return v
}

// SetChildren replaces what the treemap displays and redraws it. Safe to
// call from any goroutine (matches the rest of the Space tab's
// fyne.Do-wrapped update pattern); call this from within a fyne.Do block.
func (v *spaceTreemapView) SetChildren(children []space.ChildSummary) {
	v.mu.Lock()
	v.children = children
	v.mu.Unlock()
	v.Refresh()
}

func (v *spaceTreemapView) items() []treemap.Item {
	v.mu.Lock()
	defer v.mu.Unlock()
	out := make([]treemap.Item, len(v.children))
	for i, c := range v.children {
		out[i] = treemap.Item{Name: c.Name, Path: c.Path, Size: c.SizeBytes, IsDir: c.IsDir}
	}
	return out
}

func (v *spaceTreemapView) CreateRenderer() fyne.WidgetRenderer {
	return &spaceTreemapRenderer{v: v}
}

type spaceTreemapRenderer struct {
	v       *spaceTreemapView
	objects []fyne.CanvasObject
}

func (r *spaceTreemapRenderer) Layout(size fyne.Size) {
	// LayoutCompressed (sqrt-weighted area), not Layout (strict
	// proportionality): a real folder's sizes often span several orders
	// of magnitude, e.g. a couple of multi-GB videos next to hundreds of
	// small files, and strict proportionality would squeeze everything
	// but the few largest items into unreadable, unclickable slivers.
	tiles := treemap.LayoutCompressed(r.v.items(), float64(size.Width), float64(size.Height))
	objs := make([]fyne.CanvasObject, len(tiles))
	for i, tl := range tiles {
		tile := newTreemapTile(r.v.s, tl.Item)
		tile.Move(fyne.NewPos(float32(tl.X), float32(tl.Y)))
		tile.Resize(fyne.NewSize(float32(tl.W), float32(tl.H)))
		objs[i] = tile
	}
	r.objects = objs
}

func (r *spaceTreemapRenderer) MinSize() fyne.Size {
	return fyne.NewSize(200, 200)
}

func (r *spaceTreemapRenderer) Refresh() {
	// Rebuild the tile objects from the current data/size -- called by
	// the framework whenever the widget's own Refresh() is invoked (new
	// scan data) as well as on resize via Layout.
	r.Layout(r.v.Size())
}

func (r *spaceTreemapRenderer) Objects() []fyne.CanvasObject {
	return r.objects
}

func (r *spaceTreemapRenderer) Destroy() {}
