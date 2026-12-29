package treemap

import "testing"

func within(t *testing.T, name string, got, want uint8, tol int) {
	t.Helper()
	d := int(got) - int(want)
	if d < 0 {
		d = -d
	}
	if d > tol {
		t.Errorf("%s = %d, want %d (+/- %d)", name, got, want, tol)
	}
}

func TestHSLToRGBPrimaries(t *testing.T) {
	// Full saturation, 50% lightness at hue 0/120/240 degrees should
	// land close to pure red/green/blue -- the textbook HSL check.
	cases := []struct {
		h       float64
		r, g, b uint8
	}{
		{0.0, 255, 0, 0},
		{1.0 / 3.0, 0, 255, 0},
		{2.0 / 3.0, 0, 0, 255},
	}
	for _, c := range cases {
		r, g, b := hslToRGB(c.h, 1.0, 0.5)
		within(t, "r", to8(r), c.r, 2)
		within(t, "g", to8(g), c.g, 2)
		within(t, "b", to8(b), c.b, 2)
	}
}

func TestHSLToRGBGrayscaleWhenUnsaturated(t *testing.T) {
	for _, l := range []float64{0, 0.25, 0.5, 0.75, 1} {
		r, g, b := hslToRGB(0.37, 0, l)
		if r != g || g != b {
			t.Errorf("l=%v: expected gray (r=g=b), got r=%v g=%v b=%v", l, r, g, b)
		}
		want := to8(l)
		within(t, "gray channel", to8(r), want, 1)
	}
}

func TestColorForIsDeterministic(t *testing.T) {
	a := ColorFor("Program Files", true)
	b := ColorFor("Program Files", true)
	if a != b {
		t.Errorf("ColorFor not deterministic: %+v vs %+v", a, b)
	}
}

func TestColorForFoldersAndFilesDiffer(t *testing.T) {
	// Same name, different kind, should not produce the exact same
	// color -- folders and files use different sat/lightness so they
	// read as different "kinds" of tile at a glance.
	folder := ColorFor("data", true)
	file := ColorFor("data", false)
	if folder == file {
		t.Errorf("folder and file with the same name got identical colors: %+v", folder)
	}
}

func TestColorForDifferentNamesUsuallyDiffer(t *testing.T) {
	names := []string{"Users", "Windows", "Program Files", "ProgramData", "Temp", "Downloads"}
	seen := make(map[RGB]int)
	for _, n := range names {
		seen[ColorFor(n, true)]++
	}
	if len(seen) < len(names)-1 { // allow at most one incidental hash collision
		t.Errorf("too many color collisions across distinct names: %d distinct colors for %d names", len(seen), len(names))
	}
}

func TestColorForChannelsInRange(t *testing.T) {
	names := []string{"a", "bb", "ccc", "dddd", "", "with spaces", "Ünïcödé"}
	for _, n := range names {
		for _, isDir := range []bool{true, false} {
			c := ColorFor(n, isDir)
			// uint8 is always in [0,255] by type, so this is really
			// checking to8() never panics or misbehaves on edge input --
			// the meaningful assertion is just that it ran without
			// producing a zero-value RGB{} for non-degenerate input,
			// which would indicate a broken conversion.
			if c == (RGB{}) && n != "" {
				t.Errorf("ColorFor(%q, %v) produced all-black, suspiciously degenerate", n, isDir)
			}
		}
	}
}
