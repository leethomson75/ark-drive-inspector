package treemap

import "hash/fnv"

// RGB is a plain 8-bit-per-channel color, kept independent of any GUI
// toolkit's color type so this package stays dependency-free and
// testable without a display.
type RGB struct{ R, G, B uint8 }

// ColorFor deterministically assigns a color to an item by name: the
// same name always gets the same color within a view, so colors don't
// reshuffle on every rescan, while different names spread across hues
// and so read as visually distinct, the way WizTree's blocks do.
// Folders and files use different saturation/lightness so the two read
// as different "kinds" of tile even on a similar hue.
func ColorFor(name string, isDir bool) RGB {
	h := fnv.New32a()
	_, _ = h.Write([]byte(name))
	hue := float64(h.Sum32()%360) / 360.0
	sat, light := 0.45, 0.42
	if !isDir {
		sat, light = 0.35, 0.58
	}
	r, g, b := hslToRGB(hue, sat, light)
	return RGB{R: to8(r), G: to8(g), B: to8(b)}
}

func to8(v float64) uint8 {
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	return uint8(v*255 + 0.5)
}

// hslToRGB is the standard CSS-spec HSL-to-RGB conversion: h, s, l all
// in [0,1], output r, g, b each in [0,1].
func hslToRGB(h, s, l float64) (r, g, b float64) {
	if s == 0 {
		return l, l, l
	}
	var q float64
	if l < 0.5 {
		q = l * (1 + s)
	} else {
		q = l + s - l*s
	}
	p := 2*l - q
	r = hueToRGB(p, q, h+1.0/3.0)
	g = hueToRGB(p, q, h)
	b = hueToRGB(p, q, h-1.0/3.0)
	return
}

func hueToRGB(p, q, t float64) float64 {
	if t < 0 {
		t += 1
	}
	if t > 1 {
		t -= 1
	}
	switch {
	case t < 1.0/6.0:
		return p + (q-p)*6*t
	case t < 1.0/2.0:
		return q
	case t < 2.0/3.0:
		return p + (q-p)*(2.0/3.0-t)*6
	default:
		return p
	}
}
