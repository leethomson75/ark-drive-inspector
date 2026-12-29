package treemap

import (
	"math"
	"testing"
)

func TestLayoutNestedChildTilesFitInsideParentInset(t *testing.T) {
	nodes := []Node{
		{
			Name: "Users", Path: "/Users", Size: 1000, IsDir: true,
			Children: []Node{
				{Name: "AppData", Path: "/Users/AppData", Size: 700, IsDir: true, Children: []Node{
					{Name: "Local", Path: "/Users/AppData/Local", Size: 700, IsDir: false},
				}},
				{Name: "loose.txt", Path: "/Users/loose.txt", Size: 300, IsDir: false},
			},
		},
		{Name: "Windows", Path: "/Windows", Size: 500, IsDir: true, Children: []Node{
			{Name: "z.sys", Path: "/Windows/z.sys", Size: 500, IsDir: false},
		}},
	}
	const headerHeight, margin = 16.0, 4.0
	tiles := LayoutNested(nodes, 1000, 1000, headerHeight, margin)

	var users *NestedTile
	for i := range tiles {
		if tiles[i].Name == "Users" {
			users = &tiles[i]
		}
	}
	if users == nil {
		t.Fatal("Users tile not found")
	}
	if len(users.Children) == 0 {
		t.Fatal("expected Users to have nested children laid out")
	}
	// Children's X/Y are LOCAL to the parent's own inset content area
	// (0,0 = that area's top-left), not offset by the parent's own
	// position -- that's what lets the UI attach them as genuine nested
	// Fyne widgets, each positioned relative to its own parent.
	innerW := users.W - margin*2
	innerH := users.H - headerHeight - margin
	for _, c := range users.Children {
		if c.X < -epsilon || c.Y < -epsilon {
			t.Errorf("child %s has a negative local position: %+v", c.Name, c)
		}
		if c.X+c.W > innerW+epsilon {
			t.Errorf("child %s right edge %v exceeds inset width %v", c.Name, c.X+c.W, innerW)
		}
		if c.Y+c.H > innerH+epsilon {
			t.Errorf("child %s bottom edge %v exceeds inset height %v", c.Name, c.Y+c.H, innerH)
		}
	}
}

func TestLayoutNestedChildrenCoverInsetAreaNoOverlap(t *testing.T) {
	nodes := []Node{
		{Name: "a", Path: "/a", Size: 400, IsDir: true, Children: []Node{
			{Name: "x", Path: "/a/x", Size: 250, IsDir: false},
			{Name: "y", Path: "/a/y", Size: 150, IsDir: false},
		}},
	}
	const headerHeight, margin = 16.0, 4.0
	tiles := LayoutNested(nodes, 500, 500, headerHeight, margin)
	if len(tiles) != 1 {
		t.Fatalf("got %d top-level tiles, want 1", len(tiles))
	}
	a := tiles[0]
	innerW := a.W - margin*2
	innerH := a.H - headerHeight - margin

	var childArea float64
	for _, c := range a.Children {
		childArea += c.W * c.H
	}
	if math.Abs(childArea-innerW*innerH) > 1e-3 {
		t.Errorf("children cover area %v, want %v (the full inset)", childArea, innerW*innerH)
	}
	for i := 0; i < len(a.Children); i++ {
		for j := i + 1; j < len(a.Children); j++ {
			c1, c2 := a.Children[i], a.Children[j]
			overlapW := math.Min(c1.X+c1.W, c2.X+c2.W) - math.Max(c1.X, c2.X)
			overlapH := math.Min(c1.Y+c1.H, c2.Y+c2.H) - math.Max(c1.Y, c2.Y)
			if overlapW > epsilon && overlapH > epsilon {
				t.Errorf("children %s and %s overlap: %+v vs %+v", c1.Name, c2.Name, c1, c2)
			}
		}
	}
}

func TestLayoutNestedTopLevelCoversWholeAreaNoOverlap(t *testing.T) {
	nodes := []Node{
		{Name: "a", Path: "/a", Size: 400, IsDir: true, Children: []Node{{Name: "x", Path: "/a/x", Size: 400}}},
		{Name: "b", Path: "/b", Size: 300, IsDir: false},
		{Name: "c", Path: "/c", Size: 300, IsDir: false},
	}
	tiles := LayoutNested(nodes, 500, 500, 16, 4)
	var totalArea float64
	for _, tl := range tiles {
		totalArea += tl.W * tl.H
	}
	if math.Abs(totalArea-500*500) > 1e-3 {
		t.Errorf("top-level tiles cover area %v, want %v", totalArea, 500.0*500.0)
	}
	for i := 0; i < len(tiles); i++ {
		for j := i + 1; j < len(tiles); j++ {
			a, b := tiles[i], tiles[j]
			overlapW := math.Min(a.X+a.W, b.X+b.W) - math.Max(a.X, b.X)
			overlapH := math.Min(a.Y+a.H, b.Y+b.H) - math.Max(a.Y, b.Y)
			if overlapW > epsilon && overlapH > epsilon {
				t.Errorf("top-level tiles %s and %s overlap: %+v vs %+v", a.Name, b.Name, a, b)
			}
		}
	}
}

func TestLayoutNestedNoChildrenWhenNodeHasNone(t *testing.T) {
	nodes := []Node{
		{Name: "file.txt", Path: "/file.txt", Size: 100, IsDir: false},
		{Name: "emptydir", Path: "/emptydir", Size: 0, IsDir: true}, // IsDir true but no Children resolved
	}
	tiles := LayoutNested(nodes, 200, 200, 16, 4)
	for _, tl := range tiles {
		if tl.Children != nil {
			t.Errorf("tile %s unexpectedly has nested children: %+v", tl.Name, tl.Children)
		}
	}
}

func TestLayoutNestedTooSmallForInsetGetsNoChildren(t *testing.T) {
	// A directory with real children, but laid out into a bounding box
	// too small to fit even the header+margin inset -- should fall back
	// to a plain block rather than producing degenerate/negative-size
	// nested tiles.
	nodes := []Node{
		{Name: "tiny", Path: "/tiny", Size: 1, IsDir: true, Children: []Node{
			{Name: "inside", Path: "/tiny/inside", Size: 1, IsDir: false},
		}},
	}
	tiles := LayoutNested(nodes, 5, 5, 16, 4) // 5x5 total area, smaller than one header+margin inset
	if len(tiles) != 1 {
		t.Fatalf("got %d tiles, want 1", len(tiles))
	}
	if tiles[0].Children != nil {
		t.Errorf("expected no nested children for a tile too small to inset, got %+v", tiles[0].Children)
	}
}

func TestLayoutNestedRecursesMultipleLevels(t *testing.T) {
	nodes := []Node{
		{Name: "parent", Path: "/parent", Size: 100, IsDir: true, Children: []Node{
			{Name: "child", Path: "/parent/child", Size: 100, IsDir: true, Children: []Node{
				{Name: "grandchild", Path: "/parent/child/grandchild", Size: 100, IsDir: false},
			}},
		}},
	}
	tiles := LayoutNested(nodes, 1000, 1000, 16, 4)
	if len(tiles) != 1 || tiles[0].Name != "parent" {
		t.Fatalf("top level = %+v, want just 'parent'", tiles)
	}
	parent := tiles[0]
	if len(parent.Children) != 1 || parent.Children[0].Name != "child" {
		t.Fatalf("parent.Children = %+v, want just 'child'", parent.Children)
	}
	child := parent.Children[0]
	if len(child.Children) != 1 || child.Children[0].Name != "grandchild" {
		t.Fatalf("child.Children = %+v, want just 'grandchild'", child.Children)
	}
	grandchild := child.Children[0]
	if grandchild.Children != nil {
		t.Errorf("grandchild (a file) should have no children, got %+v", grandchild.Children)
	}
	// Sanity: grandchild's local position is within child's inset, same
	// check as the two-level case above, one level further down.
	innerW := child.W - 4*2
	innerH := child.H - 16 - 4
	if grandchild.X+grandchild.W > innerW+epsilon || grandchild.Y+grandchild.H > innerH+epsilon {
		t.Errorf("grandchild %+v doesn't fit within child's inset (%vx%v)", grandchild, innerW, innerH)
	}
}
