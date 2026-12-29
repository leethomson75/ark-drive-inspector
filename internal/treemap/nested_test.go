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
	for _, c := range users.Children {
		if c.X < users.X+margin-epsilon {
			t.Errorf("child %s.X=%v is left of parent's inset left edge %v", c.Name, c.X, users.X+margin)
		}
		if c.Y < users.Y+headerHeight-epsilon {
			t.Errorf("child %s.Y=%v is above parent's header-inset top edge %v", c.Name, c.Y, users.Y+headerHeight)
		}
		if c.X+c.W > users.X+users.W-margin+epsilon {
			t.Errorf("child %s right edge %v exceeds parent's inset right edge %v", c.Name, c.X+c.W, users.X+users.W-margin)
		}
		if c.Y+c.H > users.Y+users.H-margin+epsilon {
			t.Errorf("child %s bottom edge %v exceeds parent's inset bottom edge %v", c.Name, c.Y+c.H, users.Y+users.H-margin)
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

func TestFlattenIsPreOrderParentBeforeChildren(t *testing.T) {
	nodes := []Node{
		{Name: "parent", Path: "/parent", Size: 100, IsDir: true, Children: []Node{
			{Name: "child", Path: "/parent/child", Size: 100, IsDir: true, Children: []Node{
				{Name: "grandchild", Path: "/parent/child/grandchild", Size: 100, IsDir: false},
			}},
		}},
	}
	tiles := LayoutNested(nodes, 1000, 1000, 16, 4)
	flat := Flatten(tiles)

	order := make([]string, len(flat))
	for i, tl := range flat {
		order[i] = tl.Name
	}
	if len(order) != 3 {
		t.Fatalf("Flatten returned %v, want 3 entries (parent, child, grandchild)", order)
	}
	if order[0] != "parent" || order[1] != "child" || order[2] != "grandchild" {
		t.Errorf("Flatten order = %v, want [parent child grandchild] (pre-order: parent drawn before its nested children)", order)
	}
	// Flatten's returned tiles should have their Children cleared -- the
	// hierarchy is now expressed purely by list order, not by nesting,
	// so a renderer doesn't need to recurse.
	for _, tl := range flat {
		if tl.Children != nil {
			t.Errorf("tile %s: Flatten should clear Children, got %+v", tl.Name, tl.Children)
		}
	}
}

func TestFlattenPreservesPositionsUnchanged(t *testing.T) {
	nodes := []Node{
		{Name: "a", Path: "/a", Size: 100, IsDir: true, Children: []Node{
			{Name: "b", Path: "/a/b", Size: 100, IsDir: false},
		}},
	}
	nested := LayoutNested(nodes, 400, 400, 16, 4)
	flat := Flatten(nested)
	var aTile, bTile *NestedTile
	for i := range flat {
		switch flat[i].Name {
		case "a":
			aTile = &flat[i]
		case "b":
			bTile = &flat[i]
		}
	}
	if aTile == nil || bTile == nil {
		t.Fatal("expected both a and b tiles after flattening")
	}
	// b should be positioned inside a's inset, same check as the nested
	// case above, just confirming Flatten didn't lose or shift anything.
	if bTile.X < aTile.X || bTile.Y < aTile.Y+16-epsilon {
		t.Errorf("b position %+v not inside a's inset (a=%+v)", bTile, aTile)
	}
}
