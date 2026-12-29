package treemap

import (
	"math"
	"testing"
)

const epsilon = 1e-6

func TestLayoutCoversWholeAreaWithNoOverlap(t *testing.T) {
	items := []Item{
		{Name: "a", Size: 6},
		{Name: "b", Size: 6},
		{Name: "c", Size: 4},
		{Name: "d", Size: 3},
		{Name: "e", Size: 2},
		{Name: "f", Size: 2},
		{Name: "g", Size: 1},
	}
	const w, h = 6.0, 4.0 // total area 24, matching the sum of sizes exactly
	tiles := Layout(items, w, h)
	if len(tiles) != len(items) {
		t.Fatalf("got %d tiles, want %d", len(tiles), len(items))
	}

	var totalArea float64
	for _, tl := range tiles {
		if tl.W <= 0 || tl.H <= 0 {
			t.Errorf("tile %s has non-positive dimension: W=%v H=%v", tl.Name, tl.W, tl.H)
		}
		if tl.X < -epsilon || tl.Y < -epsilon || tl.X+tl.W > w+epsilon || tl.Y+tl.H > h+epsilon {
			t.Errorf("tile %s out of bounds: X=%v Y=%v W=%v H=%v (bounds %vx%v)", tl.Name, tl.X, tl.Y, tl.W, tl.H, w, h)
		}
		totalArea += tl.W * tl.H
	}
	wantArea := w * h
	if math.Abs(totalArea-wantArea) > epsilon {
		t.Errorf("tiles cover area %v, want %v (bounding rect area)", totalArea, wantArea)
	}
	assertNoOverlaps(t, tiles)
}

func TestLayoutAreaProportionalToSize(t *testing.T) {
	items := []Item{
		{Name: "big", Size: 800},
		{Name: "small", Size: 200},
	}
	const w, h = 100.0, 50.0
	tiles := Layout(items, w, h)
	byName := make(map[string]Tile)
	for _, tl := range tiles {
		byName[tl.Name] = tl
	}
	bigArea := byName["big"].W * byName["big"].H
	smallArea := byName["small"].W * byName["small"].H
	totalArea := w * h
	// big is 800/1000 = 80% of total size, so should be ~80% of area.
	wantBig := 0.8 * totalArea
	wantSmall := 0.2 * totalArea
	if math.Abs(bigArea-wantBig) > epsilon {
		t.Errorf("big area = %v, want %v", bigArea, wantBig)
	}
	if math.Abs(smallArea-wantSmall) > epsilon {
		t.Errorf("small area = %v, want %v", smallArea, wantSmall)
	}
}

func TestLayoutEquallySizedItemsGetEqualArea(t *testing.T) {
	items := []Item{
		{Name: "a", Size: 10},
		{Name: "b", Size: 10},
		{Name: "c", Size: 10},
		{Name: "d", Size: 10},
	}
	const w, h = 200.0, 100.0
	tiles := Layout(items, w, h)
	wantArea := (w * h) / 4
	for _, tl := range tiles {
		area := tl.W * tl.H
		if math.Abs(area-wantArea) > 1e-3 {
			t.Errorf("tile %s area = %v, want %v (equal split of %v)", tl.Name, area, wantArea, w*h)
		}
	}
}

func TestLayoutSkipsZeroAndNegativeSizeItems(t *testing.T) {
	items := []Item{
		{Name: "real", Size: 100},
		{Name: "empty", Size: 0},
		{Name: "bogus", Size: -5},
	}
	tiles := Layout(items, 100, 100)
	if len(tiles) != 1 || tiles[0].Name != "real" {
		t.Fatalf("got %+v, want exactly the one positive-size item", tiles)
	}
}

func TestLayoutEmptyInput(t *testing.T) {
	if tiles := Layout(nil, 100, 100); tiles != nil {
		t.Errorf("Layout(nil, ...) = %+v, want nil", tiles)
	}
	if tiles := Layout([]Item{{Name: "x", Size: 0}}, 100, 100); tiles != nil {
		t.Errorf("Layout with only a zero-size item = %+v, want nil", tiles)
	}
}

func TestLayoutDegenerateBounds(t *testing.T) {
	items := []Item{{Name: "a", Size: 10}}
	if tiles := Layout(items, 0, 100); tiles != nil {
		t.Errorf("Layout with zero width = %+v, want nil", tiles)
	}
	if tiles := Layout(items, 100, 0); tiles != nil {
		t.Errorf("Layout with zero height = %+v, want nil", tiles)
	}
	if tiles := Layout(items, -5, 100); tiles != nil {
		t.Errorf("Layout with negative width = %+v, want nil", tiles)
	}
}

func TestLayoutSingleItemFillsBounds(t *testing.T) {
	items := []Item{{Name: "only", Size: 42}}
	const w, h = 73.0, 51.0
	tiles := Layout(items, w, h)
	if len(tiles) != 1 {
		t.Fatalf("got %d tiles, want 1", len(tiles))
	}
	tl := tiles[0]
	if math.Abs(tl.X) > epsilon || math.Abs(tl.Y) > epsilon || math.Abs(tl.W-w) > epsilon || math.Abs(tl.H-h) > epsilon {
		t.Errorf("single item = %+v, want it to exactly fill (0,0,%v,%v)", tl, w, h)
	}
}

func TestLayoutManyItemsStillCoversExactArea(t *testing.T) {
	// A more realistic case: lots of small files plus a few large ones,
	// the actual shape of a real folder's contents.
	items := make([]Item, 0, 50)
	var total int64
	for i := 0; i < 50; i++ {
		size := int64((i%7)*1000 + 37)
		items = append(items, Item{Name: itoa(i), Size: size})
		total += size
	}
	const w, h = 1000.0, 700.0
	tiles := Layout(items, w, h)
	if len(tiles) != len(items) {
		t.Fatalf("got %d tiles, want %d", len(tiles), len(items))
	}
	var totalArea float64
	for _, tl := range tiles {
		if tl.W <= 0 || tl.H <= 0 {
			t.Errorf("tile %s has non-positive dimension: %+v", tl.Name, tl)
		}
		totalArea += tl.W * tl.H
	}
	if math.Abs(totalArea-w*h) > 1e-3 {
		t.Errorf("total tile area = %v, want %v", totalArea, w*h)
	}
	assertNoOverlaps(t, tiles)
}

func TestLayoutPreservesItemFields(t *testing.T) {
	items := []Item{
		{Name: "docs", Path: "/root/docs", Size: 500, IsDir: true},
		{Name: "readme.txt", Path: "/root/readme.txt", Size: 10, IsDir: false},
	}
	tiles := Layout(items, 100, 100)
	byName := make(map[string]Tile)
	for _, tl := range tiles {
		byName[tl.Name] = tl
	}
	if byName["docs"].Path != "/root/docs" || !byName["docs"].IsDir {
		t.Errorf("docs tile lost its Path/IsDir: %+v", byName["docs"])
	}
	if byName["readme.txt"].Path != "/root/readme.txt" || byName["readme.txt"].IsDir {
		t.Errorf("readme.txt tile lost its Path/IsDir: %+v", byName["readme.txt"])
	}
}

// assertNoOverlaps checks that no two tiles' rectangles overlap in area
// (touching edges are fine; actual overlapping interiors are not).
func assertNoOverlaps(t *testing.T, tiles []Tile) {
	t.Helper()
	for i := 0; i < len(tiles); i++ {
		for j := i + 1; j < len(tiles); j++ {
			a, b := tiles[i], tiles[j]
			overlapW := math.Min(a.X+a.W, b.X+b.W) - math.Max(a.X, b.X)
			overlapH := math.Min(a.Y+a.H, b.Y+b.H) - math.Max(a.Y, b.Y)
			if overlapW > epsilon && overlapH > epsilon {
				t.Errorf("tiles %s and %s overlap: %+v vs %+v", a.Name, b.Name, a, b)
			}
		}
	}
}

func TestLayoutCompressedStillCoversAreaWithNoOverlap(t *testing.T) {
	items := []Item{
		{Name: "huge1", Size: 1_000_000},
		{Name: "huge2", Size: 800_000},
		{Name: "tiny1", Size: 100},
		{Name: "tiny2", Size: 90},
		{Name: "tiny3", Size: 80},
	}
	const w, h = 1000.0, 600.0
	tiles := LayoutCompressed(items, w, h)
	if len(tiles) != len(items) {
		t.Fatalf("got %d tiles, want %d", len(tiles), len(items))
	}
	var totalArea float64
	for _, tl := range tiles {
		if tl.W <= 0 || tl.H <= 0 {
			t.Errorf("tile %s has non-positive dimension: %+v", tl.Name, tl)
		}
		totalArea += tl.W * tl.H
	}
	if math.Abs(totalArea-w*h) > 1e-3 {
		t.Errorf("total tile area = %v, want %v", totalArea, w*h)
	}
	assertNoOverlaps(t, tiles)
}

func TestLayoutCompressedGivesSmallItemsMoreRelativeAreaThanLayout(t *testing.T) {
	// A ~10,000x size disparity: under strict Layout the small item is
	// all but invisible; under LayoutCompressed (sqrt-weighted) it should
	// claim a far larger share of the area.
	items := []Item{
		{Name: "big", Size: 10_000_000},
		{Name: "small", Size: 1_000},
	}
	const w, h = 1000.0, 1000.0

	strict := Layout(items, w, h)
	compressed := LayoutCompressed(items, w, h)

	var strictSmallArea, compressedSmallArea float64
	for _, tl := range strict {
		if tl.Name == "small" {
			strictSmallArea = tl.W * tl.H
		}
	}
	for _, tl := range compressed {
		if tl.Name == "small" {
			compressedSmallArea = tl.W * tl.H
		}
	}
	if strictSmallArea <= 0 || compressedSmallArea <= 0 {
		t.Fatalf("didn't find the 'small' tile in both layouts: strict=%v compressed=%v", strictSmallArea, compressedSmallArea)
	}
	if compressedSmallArea <= strictSmallArea*5 {
		t.Errorf("expected LayoutCompressed to give 'small' much more area than strict Layout: strict=%v compressed=%v", strictSmallArea, compressedSmallArea)
	}
}

func TestLayoutCompressedPreservesSizeOrdering(t *testing.T) {
	// Compression changes relative area, but a bigger item should still
	// end up with at least as much area as a smaller one -- it must not
	// invert the ordering.
	items := []Item{
		{Name: "a", Size: 500},
		{Name: "b", Size: 400},
		{Name: "c", Size: 300},
		{Name: "d", Size: 200},
		{Name: "e", Size: 100},
	}
	tiles := LayoutCompressed(items, 500, 500)
	areaByName := make(map[string]float64)
	for _, tl := range tiles {
		areaByName[tl.Name] = tl.W * tl.H
	}
	order := []string{"a", "b", "c", "d", "e"}
	for i := 0; i < len(order)-1; i++ {
		if areaByName[order[i]] < areaByName[order[i+1]]-epsilon {
			t.Errorf("%s (area %v) should be >= %s (area %v)", order[i], areaByName[order[i]], order[i+1], areaByName[order[i+1]])
		}
	}
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := i < 0
	if neg {
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}
