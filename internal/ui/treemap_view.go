package ui

import (
	"fmt"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"github.com/leethomson75/ark-drive-inspector/internal/space"
	"github.com/leethomson75/ark-drive-inspector/internal/treemap"
)

// Depth/width bounds for what the treemap actually renders. A real
// folder tree can fan out far enough (hundreds of thousands of files
// under one root) that materializing it without limits would mean
// building as many Fyne widgets -- fine for the layout math (it's just
// map lookups against the already-cached Tree) but not for a GUI toolkit
// asked to draw all of them at once. treemapMaxTotalNodes is the real
// backstop: it bounds the widget count regardless of how deep or wide
// the tree actually is, by refusing to keep expanding once the budget
// runs out (those nodes still show, just as plain non-expandable
// blocks, rather than being dropped).
const (
	treemapMaxDepth        = 4
	treemapMaxChildrenEach = 24
	treemapMaxTotalNodes   = 400
)

// spaceTreemapView is the WizTree-style block view of the Space tab's
// current folder: nested rectangles for the folder's children, their
// children, and so on down to treemapMaxDepth levels, each sized
// proportionally to how much space it uses. It reads from the same
// cached space.Tree the folder-list table and drill-down navigation
// use -- this is an alternate view of that data, not a separate scan.
type spaceTreemapView struct {
	widget.BaseWidget
	s    *appState
	mu   sync.Mutex
	root *treemap.Node // nil if nothing scanned yet, or the path wasn't in the cached tree
}

func newSpaceTreemapView(s *appState) *spaceTreemapView {
	v := &spaceTreemapView{s: s}
	v.ExtendBaseWidget(v)
	return v
}

// SetRoot replaces what the treemap displays with path's cached subtree
// (several levels deep, from the last real scan) and redraws it. Safe to
// call from any goroutine; call this from within a fyne.Do block, same
// as the rest of the Space tab's update pattern.
func (v *spaceTreemapView) SetRoot(path string) {
	v.s.spaceMu.Lock()
	tree := v.s.spaceTree
	v.s.spaceMu.Unlock()

	var root *treemap.Node
	if tree != nil {
		if n, err := tree.Subtree(path, treemapMaxDepth); err == nil {
			budget := treemapMaxTotalNodes
			converted := convertTreemapNode(*n, &budget)
			root = &converted
		}
	}

	v.mu.Lock()
	v.root = root
	v.mu.Unlock()
	v.Refresh()
}

// convertTreemapNode turns a space.Node into this package's own
// treemap.Node, capping both how many children of any one node are kept
// (the rest are folded into a single "+N more" placeholder, which is
// still an honest representation of their combined size, just not
// individually broken out) and how many nodes get converted in total.
// Once the total budget runs out, further nodes are kept as plain,
// non-expandable blocks rather than silently dropped.
func convertTreemapNode(n space.Node, budget *int) treemap.Node {
	out := treemap.Node{Name: n.Name, Path: n.Path, Size: n.SizeBytes, IsDir: n.IsDir}
	if len(n.Children) == 0 {
		return out
	}

	children := n.Children // already sorted largest-first by Tree.Subtree
	shown := children
	var lumped *treemap.Node
	if len(shown) > treemapMaxChildrenEach {
		shown = children[:treemapMaxChildrenEach-1]
		rest := children[treemapMaxChildrenEach-1:]
		var restSize int64
		for _, c := range rest {
			restSize += c.SizeBytes
		}
		lumped = &treemap.Node{Name: fmt.Sprintf("+%d more item(s)", len(rest)), Size: restSize}
	}

	for _, c := range shown {
		if *budget <= 0 {
			// Budget's gone: still show this child so nothing just
			// vanishes, but stop recursing into it even if it has its
			// own children -- a plain block from here down.
			out.Children = append(out.Children, treemap.Node{Name: c.Name, Path: c.Path, Size: c.SizeBytes, IsDir: c.IsDir})
			continue
		}
		*budget--
		out.Children = append(out.Children, convertTreemapNode(c, budget))
	}
	if lumped != nil {
		out.Children = append(out.Children, *lumped)
	}
	return out
}

func (v *spaceTreemapView) currentRoot() *treemap.Node {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.root
}

func (v *spaceTreemapView) CreateRenderer() fyne.WidgetRenderer {
	return &spaceTreemapRenderer{v: v}
}

type spaceTreemapRenderer struct {
	v       *spaceTreemapView
	objects []fyne.CanvasObject
}

// treemapHeaderHeight/treemapMargin control the nested-block look: a
// directory's own name/size label sits in a band treemapHeaderHeight
// tall at the top of its tile, and its children are laid out in the
// remaining space, inset by treemapMargin on every other side -- this
// inset is what makes a nested folder read as visibly "inside" its
// parent rather than overlapping it edge to edge.
const (
	treemapHeaderHeight = 18.0
	treemapMargin       = 3.0
)

func (r *spaceTreemapRenderer) Layout(size fyne.Size) {
	root := r.v.currentRoot()
	if root == nil {
		r.objects = nil
		return
	}
	nested := treemap.LayoutNested(root.Children, float64(size.Width), float64(size.Height), treemapHeaderHeight, treemapMargin)
	flat := treemap.Flatten(nested)

	objs := make([]fyne.CanvasObject, len(flat))
	for i, tl := range flat {
		tile := newTreemapTile(r.v.s, treemap.Item{Name: tl.Name, Path: tl.Path, Size: tl.Size, IsDir: tl.IsDir})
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
