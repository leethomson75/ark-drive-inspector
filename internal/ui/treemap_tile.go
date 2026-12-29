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
//
// A tile with nested contents holds its own children as real child
// widgets (in its renderer's Objects(), positioned relative to this
// tile, not as siblings of this tile somewhere else). That's what lets
// a click on a deeply-nested small tile resolve to that tile and not to
// whichever large ancestor happens to also contain the point: Fyne's
// hit-testing recurses through the actual widget tree to find the most
// specific match, the same way it does for any ordinary nested
// container. An earlier version flattened every level into one sibling
// list with manually-computed absolute positions, which rendered
// correctly but broke exactly this -- overlapping siblings at one level
// aren't guaranteed to resolve to the topmost/smallest one.
type treemapTile struct {
	widget.BaseWidget
	s         *appState
	item      treemap.Item
	bg        *canvas.Rectangle
	nameLabel *canvas.Text
	sizeLabel *canvas.Text
	children  []*treemapTile
}

// newTreemapTile builds a tile from a laid-out treemap.NestedTile,
// recursively building its nested Children as real child tiles
// positioned relative to this one (tl.Children's X/Y are already local
// to this tile's own inset content area -- see treemap.LayoutNested).
func newTreemapTile(s *appState, tl treemap.NestedTile) *treemapTile {
	item := treemap.Item{Name: tl.Name, Path: tl.Path, Size: tl.Size, IsDir: tl.IsDir}
	t := &treemapTile{s: s, item: item}
	t.bg = canvas.NewRectangle(tileFillColor(item))
	t.bg.StrokeColor = theme.Color(theme.ColorNameBackground)
	t.bg.StrokeWidth = 1
	// Two separate canvas.Text objects, not one with an embedded "\n" --
	// canvas.Text is a single-line primitive ("No formatting or text
	// parsing will be performed", per Fyne's own docs), so a literal
	// newline character doesn't break the line, it just renders as a
	// stray replacement-character glyph between the two halves.
	t.nameLabel = canvas.NewText(tileNameText(item), theme.Color(theme.ColorNameForeground))
	t.nameLabel.TextSize = 12
	t.sizeLabel = canvas.NewText(formatBytes(item.Size), theme.Color(theme.ColorNameForeground))
	t.sizeLabel.TextSize = 11
	for _, c := range tl.Children {
		child := newTreemapTile(s, c)
		child.Move(fyne.NewPos(float32(c.X), float32(c.Y)))
		child.Resize(fyne.NewSize(float32(c.W), float32(c.H)))
		t.children = append(t.children, child)
	}
	t.ExtendBaseWidget(t)
	return t
}

func (t *treemapTile) CreateRenderer() fyne.WidgetRenderer {
	return &treemapTileRenderer{t: t}
}

// isPlaceholder is true for the synthetic "+N more item(s)" tile the
// treemap substitutes when a folder has more children than are worth
// drawing individually (see convertTreemapNode): it stands in for
// several real items at once, not one path on disk, so there's nothing
// for a click, right-click or hover to sensibly act on.
func (t *treemapTile) isPlaceholder() bool {
	return t.item.Path == ""
}

// Tapped drills into a folder tile or selects a file tile, same as a
// click on the matching row in the folder-list table.
func (t *treemapTile) Tapped(*fyne.PointEvent) {
	if t.isPlaceholder() {
		return
	}
	t.s.activateChild(t.item.Path, t.item.IsDir)
}

// TappedSecondary is a genuine right-click (Fyne dispatches it to
// whichever object under the pointer implements fyne.SecondaryTappable),
// unlike the folder-list table, which has no per-row hook for this. The
// menu opens at the actual click position (ev.AbsolutePosition), not
// anchored to the tile itself -- a tile can be a large background region
// spanning most of the view, so anchoring to its own top-left corner
// would often show the menu far from where the pointer actually was.
func (t *treemapTile) TappedSecondary(ev *fyne.PointEvent) {
	if t.isPlaceholder() {
		return
	}
	t.s.setSpaceSelection(t.item.Path, t.item.IsDir)
	t.s.showSpaceActionsMenuAt(ev.AbsolutePosition, t.item.Path, t.item.IsDir)
}

// MouseIn/MouseMoved/MouseOut (desktop.Hoverable) put the full name, kind
// and size in the status line while hovering -- useful since a small
// tile's own label is often truncated or hidden entirely.
func (t *treemapTile) MouseIn(*desktop.MouseEvent) {
	var text string
	if t.isPlaceholder() {
		text = fmt.Sprintf("%s (%s, not broken out individually)", t.item.Name, formatBytes(t.item.Size))
	} else {
		kind := "File"
		if t.item.IsDir {
			kind = "Folder"
		}
		text = fmt.Sprintf("%s: %s (%s)", kind, t.item.Path, formatBytes(t.item.Size))
	}
	fyne.Do(func() {
		t.s.spaceStatus.SetText(text)
	})
}

func (t *treemapTile) MouseMoved(*desktop.MouseEvent) {}

func (t *treemapTile) MouseOut() {
	t.s.restoreSpaceStatus()
}

func tileNameText(item treemap.Item) string {
	if item.IsDir {
		return item.Name + "/"
	}
	return item.Name
}

func tileFillColor(item treemap.Item) color.Color {
	if item.Path == "" {
		// The synthetic "+N more item(s)" placeholder: a neutral gray
		// rather than a hash-of-name color, so it reads as "this isn't
		// one real item" rather than just another randomly-colored tile.
		return color.NRGBA{R: 90, G: 90, B: 90, A: 255}
	}
	rgb := treemap.ColorFor(item.Name, item.IsDir)
	return color.NRGBA{R: rgb.R, G: rgb.G, B: rgb.B, A: 255}
}

type treemapTileRenderer struct {
	t *treemapTile
}

func (r *treemapTileRenderer) Layout(size fyne.Size) {
	r.t.bg.Resize(size)
	// A sliver too small to hold even one readable line just shows as a
	// plain colored block -- the same thing WizTree does for its
	// smallest items, rather than text spilling out of a tiny tile.
	const nameLineHeight = 16
	const sizeLineHeight = 14
	if size.Width > 36 && size.Height > nameLineHeight {
		r.t.nameLabel.Show()
		r.t.nameLabel.Move(fyne.NewPos(4, 2))
		r.t.nameLabel.Resize(fyne.NewSize(size.Width-8, nameLineHeight))
	} else {
		r.t.nameLabel.Hide()
	}
	// The size line only appears when there's room below the name line
	// too -- otherwise it would overlap it or spill past the tile.
	if size.Width > 36 && size.Height > nameLineHeight+sizeLineHeight {
		r.t.sizeLabel.Show()
		r.t.sizeLabel.Move(fyne.NewPos(4, 2+nameLineHeight))
		r.t.sizeLabel.Resize(fyne.NewSize(size.Width-8, sizeLineHeight))
	} else {
		r.t.sizeLabel.Hide()
	}
}

func (r *treemapTileRenderer) MinSize() fyne.Size {
	return fyne.NewSize(1, 1)
}

func (r *treemapTileRenderer) Refresh() {
	r.t.bg.FillColor = tileFillColor(r.t.item)
	r.t.bg.Refresh()
	r.t.nameLabel.Text = tileNameText(r.t.item)
	r.t.nameLabel.Refresh()
	r.t.sizeLabel.Text = formatBytes(r.t.item.Size)
	r.t.sizeLabel.Refresh()
	r.Layout(r.t.Size())
}

func (r *treemapTileRenderer) Objects() []fyne.CanvasObject {
	objs := make([]fyne.CanvasObject, 0, 3+len(r.t.children))
	objs = append(objs, r.t.bg, r.t.nameLabel, r.t.sizeLabel)
	for _, c := range r.t.children {
		objs = append(objs, c)
	}
	return objs
}

func (r *treemapTileRenderer) Destroy() {}
