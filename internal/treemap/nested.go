package treemap

// Node is one entry in a tree to lay out at more than one level at
// once: a file (no children) or a directory, whose children may
// themselves have children already resolved -- mirrors space.Node, kept
// as this package's own type so treemap stays dependency-free.
type Node struct {
	Name     string
	Path     string
	Size     int64
	IsDir    bool
	Children []Node
}

// NestedTile is one positioned rectangle in a multi-level layout: the
// same fields Tile has, plus this node's own children, already laid out
// among themselves. A child's X/Y are LOCAL to its parent's own inset
// content area (i.e. (0,0) is that area's top-left corner), not
// accumulated into one global coordinate space -- this is deliberate:
// the intended caller attaches each level as genuine nested Fyne
// widgets (a child tile positioned relative to its parent, exactly the
// way any ordinary Fyne container nests its children), so Fyne's own
// hit-testing can recurse to the most specific tile under the pointer.
// A flattened, globally-positioned list of siblings was tried first and
// turned out to break exactly that: with every tile a sibling at one
// level, clicking a small nested tile resolved to whichever large
// ancestor tile happened to come first in the list instead.
type NestedTile struct {
	Name       string
	Path       string
	Size       int64
	IsDir      bool
	X, Y, W, H float64
	Children   []NestedTile
}

// LayoutNested lays out nodes to fill width x height (compressed-area,
// the same sqrt(size) weighting LayoutCompressed uses, for the same
// reason: a treemap mixing a few huge items with many small ones needs
// it at every level, not just the top one). Any directory node that
// itself has Children is recursively laid out again inside its own
// tile's inset content area -- headerHeight at the top (room for that
// folder's own name/size label, drawn by the caller) and margin on the
// other three sides, so nested folders read as visibly "inside" their
// parent rather than overlapping it edge to edge. A tile too small to
// usefully hold that inset (or a node with no children, or a file)
// simply gets no nested Children; the caller draws it as a single plain
// block.
func LayoutNested(nodes []Node, width, height, headerHeight, margin float64) []NestedTile {
	items := make([]Item, len(nodes))
	byPath := make(map[string]Node, len(nodes))
	for i, n := range nodes {
		items[i] = Item{Name: n.Name, Path: n.Path, Size: n.Size, IsDir: n.IsDir}
		byPath[n.Path] = n
	}
	tiles := layout(items, width, height, sqrtWeight)

	out := make([]NestedTile, len(tiles))
	for i, tl := range tiles {
		n := byPath[tl.Path]
		nt := NestedTile{
			Name:  n.Name,
			Path:  n.Path,
			Size:  n.Size,
			IsDir: n.IsDir,
			X:     tl.X,
			Y:     tl.Y,
			W:     tl.W,
			H:     tl.H,
		}
		if n.IsDir && len(n.Children) > 0 {
			innerW := tl.W - margin*2
			innerH := tl.H - headerHeight - margin
			if innerW > 0 && innerH > 0 {
				nt.Children = LayoutNested(n.Children, innerW, innerH, headerHeight, margin)
			}
		}
		out[i] = nt
	}
	return out
}
