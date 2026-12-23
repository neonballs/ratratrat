package ratratrat

import (
	"testing"
)

// Every registered map must build, have clear spawns/bases and a ceiling.
func TestAllMapsValid(t *testing.T) {
	for _, mi := range Maps {
		w := mi.Make()
		if w.Name != mi.Name {
			t.Errorf("map %s: World.Name = %q", mi.Name, w.Name)
		}
		if len(w.Spawns) < 6 {
			t.Errorf("%s: only %d spawns", mi.Name, len(w.Spawns))
		}
		for i, s := range w.Spawns {
			a := &Actor{Pos: s}
			if !a.canFit(w, s.X, s.Y, s.Z+0.01) {
				t.Errorf("%s: spawn %d at %v is inside geometry", mi.Name, i, s)
			}
			if s.Z > 1.5 {
				t.Errorf("%s: spawn %d at %v not near the floor", mi.Name, i, s)
			}
		}
		if mi.Mode == MODE_CTF || mi.Mode == MODE_TDM {
			for _, b := range []Vec3{w.RedBase, w.BluBase} {
				a := &Actor{Pos: b}
				if !a.canFit(w, b.X, b.Y, b.Z+0.01) {
					t.Errorf("%s: base %v is inside geometry", mi.Name, b)
				}
				if b.Z > 1.5 {
					t.Errorf("%s: base %v not on the floor", mi.Name, b)
				}
			}
			if w.RedBase.Dist(w.BluBase) < 40 {
				t.Errorf("%s: bases too close: %.0f", mi.Name, w.RedBase.Dist(w.BluBase))
			}
		}
		// ceiling over the first spawn
		sp := w.Spawns[0]
		_, n, hit := w.rayWorld(V3(sp.X, sp.Y, 1.6), V3(0, 0, 1), 500)
		if !hit || n.Z > -0.5 {
			t.Errorf("%s: no ceiling over spawn 0", mi.Name)
		}
		// bounding size
		mnx, mxx, mny, mxy := 1e9, -1e9, 1e9, -1e9
		for _, b := range w.Boxes {
			if b.Min.X < mnx {
				mnx = b.Min.X
			}
			if b.Max.X > mxx {
				mxx = b.Max.X
			}
			if b.Min.Y < mny {
				mny = b.Min.Y
			}
			if b.Max.Y > mxy {
				mxy = b.Max.Y
			}
		}
		t.Logf("%-13s mode=%d %3.0f x %3.0f  boxes=%d spawns=%d", mi.Name, mi.Mode, mxx-mnx, mxy-mny, len(w.Boxes), len(w.Spawns))
	}
}

// Each mode must have 4 maps.
func TestFourMapsPerMode(t *testing.T) {
	for _, mode := range []int{MODE_DM, MODE_CTF, MODE_WAVES, MODE_TDM} {
		n := len(MapsForMode(mode))
		if n != 4 {
			t.Errorf("mode %d has %d maps, want 4", mode, n)
		}
	}
}
