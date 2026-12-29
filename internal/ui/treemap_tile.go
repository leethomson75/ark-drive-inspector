package ui

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/leethomson75/ark-drive-inspector/internal/treemap"
)

// treemapTile is one rectangle in the Space tab's treemap view: a single
// child folder or file, sized by the layout algorithm in internal/treemap
// to be proportional to how much space it uses. Left-clicking it does
// exactly what clicking the same row in the folder-list table does
// (activateChild) -- drill into a folder, or just select a file.
//
// Unlike widget.Table, a custom widget like this one genuinely supports
// fyne.SecondaryTappable, so right-click here is the real thing, not the
// button-triggered stand-in the folder-list table needed.
type treemapTile struct {
	widget.BaseWidget
	s     *appState
	item  treemap.Item
	bg    *canvas.Rectangle
	label *canvas.Text
}

func newTreemapTile(s *appState, item treemap.Item) *treemapTile {
	t := &treemapTile{s: s, item: item}
	t.bg = canvas.NewRectangle(tileFillColor(item))
	t.bg.StrokeColor = theme.Color(theme.ColorNameBackground)
	t.bg.StrokeWidth = 1
	t.label = canvas.NewText(tileLabelText(item), theme.Color(theme.ColorNameForeground))
	t.label.TextSize = 12
	t.ExtendBaseWidget(t)
	return t
}

func (t *treemapTile) CreateRenderer() fyne.WidgetRenderer {
	return &treemapTileRenderer{t: t}
}

// Tapped drills into a folder tile or selects a file tile, same as a
// click on the matching row in the folder-list table.
func (t *treemapTile) Tapped(*fyne.PointEvent) {
	t.s.activateChild(t.item.Path, t.item.IsDir)
}

// TappedSecondary is a genuine right-click (Fyne dispatches it to
// whichever object under the pointer implements fyne.SecondaryTappable),
// unlike the folder-list table, which has no per-row hook for this.
func (t *treemapTile) TappedSecondary(*fyne.PointEvent) {
	t.s.setSpaceSelection(t.item.Path, t.item.IsDir)
	t.s.showSpaceActionsMenu(t)
}

// MouseIn/MouseMoved/MouseOut (desktop.Hoverable) put the full name, kind
// and size in the status line while hovering -- useful since a small
// tile's own label is often truncated or hidden entirely.
func (t *treemapTile) MouseIn(*desktop.MouseEvent) {
	kind := "File"
	if t.item.IsDir {
		kind = "Folder"
	}
	text := fmt.Sprintf("%s: %s (%s)", kind, t.item.Path, formatBytes(t.item.Size))
	fyne.Do(func() {
		t.s.spaceStatus.SetText(text)
	})
}

func (t *treemapTile) MouseMoved(*desktop.MouseEvent) {}

func (t *treemapTile) MouseOut() {
	t.s.restoreSpaceStatus()
}

func tileLabelText(item treemap.Item) string {
	name := item.Name
	if item.IsDir {
		name += "/"
	}
	return fmt.Sprintf("%s\n%s", name, formatBytes(item.Size))
}

func tileFillColor(item treemap.Item) color.Color {
	rgb := treemap.ColorFor(item.Name, item.IsDir)
	return color.NRGBA{R: rgb.R, G: rgb.G, B: rgb.B, A: 255}
}

type treemapTileRenderer struct {
	t *treemapTile
}

func (r *treemapTileRenderer) Layout(size fyne.Size) {
	r.t.bg.Resize(size)
	// A sliver too small to hold readable text just shows as a plain
	// colored block -- the same thing WizTree does for its smallest
	// items, rather than overlapping text spilling out of a tiny tile.
	if size.Width > 36 && size.Height > 16 {
		r.t.label.Show()
		r.t.label.Move(fyne.NewPos(4, 2))
		r.t.label.Resize(fyne.NewSize(size.Width-8, size.Height-4))
	} else {
		r.t.label.Hide()
	}
}

func (r *treemapTileRenderer) MinSize() fyne.Size {
	return fyne.NewSize(1, 1)
}

func (r *treemapTileRenderer) Refresh() {
	r.t.bg.FillColor = tileFillColor(r.t.item)
	r.t.bg.Refresh()
	r.t.label.Text = tileLabelText(r.t.item)
	r.t.label.Refresh()
	r.Layout(r.t.Size())
}

func (r *treemapTileRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.t.bg, r.t.label}
}

func (r *treemapTileRenderer) Destroy() {}
