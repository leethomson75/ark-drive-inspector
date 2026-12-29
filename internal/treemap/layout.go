// Package treemap computes squarified treemap layouts: given a list of
// sized items and a bounding rectangle, it produces one tile per item
// whose area is proportional to its size and whose aspect ratio is kept
// as close to square as the algorithm allows -- the layout WizTree,
// SpaceSniffer and similar disk-usage tools use, as opposed to a naive
// slice-and-dice that produces long thin slivers for small items.
//
// This package is pure layout math with no UI dependency, deliberately:
// it's the one part of the whole treemap feature that can be fully
// unit-tested in an environment that cannot run or see the actual
// desktop GUI. The rendering layer that turns Tiles into on-screen
// rectangles is kept as thin as possible so as little as possible rests
// on code this package's tests can't reach.
package treemap

import (
	"math"
	"sort"
)

// Item is one thing to place in the treemap.
type Item struct {
	Name  string
	Path  string
	Size  int64
	IsDir bool
}

// Tile is one laid-out rectangle, in the same coordinate space as the
// width/height passed to Layout (X,Y is the top-left corner).
type Tile struct {
	Item
	X, Y, W, H float64
}

// Layout computes a squarified treemap for items within a width x height
// rectangle rooted at (0,0), with each tile's area strictly proportional
// to its Size. Items with Size <= 0 are dropped entirely -- there's no
// meaningful rectangle to draw for them, and giving them a sliver would
// distort every other tile's proportions. The returned tiles are not
// necessarily in the same order as items (they come out largest-first,
// row by row).
//
// Strict proportionality is the textbook definition of a treemap, but
// it means a handful of items many times larger than the rest will
// swamp the layout, squeezing everything else into slivers too thin to
// see or click -- a real folder full of a couple of huge videos next to
// hundreds of small files is exactly this case. LayoutCompressed trades
// strict proportionality for usability in that situation.
func Layout(items []Item, width, height float64) []Tile {
	return layout(items, width, height, identityWeight)
}

// LayoutCompressed computes a squarified treemap the same way Layout
// does, but weights each item's area by the square root of its Size
// instead of its Size directly. This compresses the size range a
// layout has to represent: a file 100x bigger than another gets only
// ~10x the area instead of 100x, so small items stay visible and
// clickable instead of disappearing next to a few huge ones. Returned
// tiles keep each item's true Size (for labels/tooltips); only the
// on-screen area is affected.
func LayoutCompressed(items []Item, width, height float64) []Tile {
	return layout(items, width, height, sqrtWeight)
}

func identityWeight(size int64) float64 { return float64(size) }
func sqrtWeight(size int64) float64     { return math.Sqrt(float64(size)) }

func layout(items []Item, width, height float64, weight func(int64) float64) []Tile {
	filtered := make([]Item, 0, len(items))
	var total float64
	for _, it := range items {
		if it.Size > 0 {
			filtered = append(filtered, it)
			total += weight(it.Size)
		}
	}
	if len(filtered) == 0 || total <= 0 || width <= 0 || height <= 0 {
		return nil
	}
	sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].Size > filtered[j].Size })

	totalArea := width * height
	sizes := make([]float64, len(filtered))
	for i, it := range filtered {
		sizes[i] = weight(it.Size) / total * totalArea
	}

	rects := squarify(sizes, 0, 0, width, height)
	tiles := make([]Tile, len(filtered))
	for i, it := range filtered {
		r := rects[i]
		tiles[i] = Tile{Item: it, X: r.x, Y: r.y, W: r.w, H: r.h}
	}
	return tiles
}

type rect struct{ x, y, w, h float64 }

// squarify is the Bruls/Huizing/van Wijk algorithm: repeatedly grow a
// "row" of items laid along the shorter side of whatever rectangle is
// still free, for as long as doing so keeps improving (or at least not
// worsening) the worst aspect ratio in that row, then lay that row out
// as a strip and recurse on the remainder.
func squarify(sizes []float64, x, y, w, h float64) []rect {
	rects := make([]rect, 0, len(sizes))
	i := 0
	for i < len(sizes) {
		length := math.Min(w, h)

		rowEnd := i + 1
		bestWorst := worstRatio(sizes[i:rowEnd], length)
		for rowEnd < len(sizes) {
			candidate := worstRatio(sizes[i:rowEnd+1], length)
			if candidate > bestWorst {
				break
			}
			bestWorst = candidate
			rowEnd++
		}

		row := sizes[i:rowEnd]
		var rowArea float64
		for _, s := range row {
			rowArea += s
		}
		thickness := 0.0
		if length > 0 {
			thickness = rowArea / length
		}

		if w >= h {
			// Lay the row out as a column of the given thickness, full
			// remaining height, then consume that column from the left.
			offset := y
			for _, s := range row {
				rh := 0.0
				if thickness > 0 {
					rh = s / thickness
				}
				rects = append(rects, rect{x, offset, thickness, rh})
				offset += rh
			}
			x += thickness
			w -= thickness
		} else {
			// Lay the row out as a strip of the given thickness, full
			// remaining width, then consume that strip from the top.
			offset := x
			for _, s := range row {
				rw := 0.0
				if thickness > 0 {
					rw = s / thickness
				}
				rects = append(rects, rect{offset, y, rw, thickness})
				offset += rw
			}
			y += thickness
			h -= thickness
		}

		i = rowEnd
	}
	return rects
}

// worstRatio returns the worst (largest, i.e. furthest from 1:1) aspect
// ratio any rectangle in row would have if that row were laid out as a
// strip of the given fixed side length. Lower is better (more square).
func worstRatio(row []float64, length float64) float64 {
	if length <= 0 || len(row) == 0 {
		return math.Inf(1)
	}
	sum, max, min := 0.0, row[0], row[0]
	for _, s := range row {
		sum += s
		if s > max {
			max = s
		}
		if s < min {
			min = s
		}
	}
	if sum <= 0 || min <= 0 {
		return math.Inf(1)
	}
	sqLen := length * length
	sqSum := sum * sum
	return math.Max(sqLen*max/sqSum, sqSum/(sqLen*min))
}
