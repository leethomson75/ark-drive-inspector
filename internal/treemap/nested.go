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
// and positioned in the same (absolute, top-level) coordinate space --
// not relative to this tile -- so a renderer can draw the whole result
// as one flat list without doing any coordinate math of its own.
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
// tile, inset by headerHeight at the top (room for that folder's own
// name/size label, drawn by the caller) and margin on the other three
// sides -- this is what makes nested folders read as visibly "inside"
// their parent rather than overlapping it edge-to-edge. A tile too
// small to usefully hold that inset (or a node with no children, or a
// file) simply gets no nested Children; the caller draws it as a single
// plain block.
func LayoutNested(nodes []Node, width, height, headerHeight, margin float64) []NestedTile {
	return layoutNestedAt(nodes, 0, 0, width, height, headerHeight, margin)
}

func layoutNestedAt(nodes []Node, originX, originY, width, height, headerHeight, margin float64) []NestedTile {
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
			X:     originX + tl.X,
			Y:     originY + tl.Y,
			W:     tl.W,
			H:     tl.H,
		}
		if n.IsDir && len(n.Children) > 0 {
			innerW := tl.W - margin*2
			innerH := tl.H - headerHeight - margin
			if innerW > 0 && innerH > 0 {
				nt.Children = layoutNestedAt(n.Children, nt.X+margin, nt.Y+headerHeight, innerW, innerH, headerHeight, margin)
			}
		}
		out[i] = nt
	}
	return out
}

// Flatten walks tiles depth-first, pre-order (a tile before its own
// children), and returns every tile at every level as one flat slice.
// A renderer that draws in this order naturally draws parents before
// their children, which is what makes nested blocks appear visually "on
// top of" the region they're inside rather than hidden beneath it.
func Flatten(tiles []NestedTile) []NestedTile {
	out := make([]NestedTile, 0, len(tiles))
	for _, t := range tiles {
		children := t.Children
		t.Children = nil
		out = append(out, t)
		if len(children) > 0 {
			out = append(out, Flatten(children)...)
		}
	}
	return out
}
