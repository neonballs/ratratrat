package ratratrat

import (
	"math/rand"
	"testing"
)

// Every spawn must be clear of geometry and standing on the floor; bases
// must be reachable (not inside a box); the map must have a ceiling.
func TestMapsValid(t *testing.T) {
	maps := []struct {
		n    string
		mk   func() *World
		mode int
	}{{"arena", mapArena, MODE_DM}, {"ctf", mapCTF, MODE_CTF}, {"waves", mapWaves, MODE_WAVES}, {"tdm", mapTDM, MODE_TDM}}
	for _, m := range maps {
		w := m.mk()
		for i, s := range w.Spawns {
			// a player-sized box at the spawn must be free
			a := &Actor{Pos: s}
			if !a.canFit(w, s.X, s.Y, s.Z+0.01) {
				t.Errorf("%s: spawn %d at %v is inside geometry", m.n, i, s)
			}
			// must have floor underneath (not floating)
			if a.Pos.Z > 1.5 {
				t.Errorf("%s: spawn %d at %v is not near the floor", m.n, i, s)
			}
		}
		// flag bases (ctf/tdm) must be clear and on the floor
		if m.mode == MODE_CTF || m.mode == MODE_TDM {
			for _, b := range []Vec3{w.RedBase, w.BluBase} {
				a := &Actor{Pos: b}
				if !a.canFit(w, b.X, b.Y, b.Z+0.01) {
					t.Errorf("%s: base %v is inside geometry", m.n, b)
				}
				if b.Z > 1.5 {
					t.Errorf("%s: base %v is not on the floor", m.n, b)
				}
			}
		}
		// ceiling
		sp := w.Spawns[0]
		_, n, hit := w.rayWorld(V3(sp.X, sp.Y, 1.6), V3(0, 0, 1), 500)
		if !hit || n.Z > -0.5 {
			t.Errorf("%s: no ceiling over spawn 0", m.n)
		}
	}
	_ = rand.New
}

// Map sizes: arena/ctf/waves are massive, tdm is smaller.
func TestMapSizes(t *testing.T) {
	bounds := func(w *World) (float64, float64) {
		mnx, mxx := 1e9, -1e9
		mny, mxy := 1e9, -1e9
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
		return mxx - mnx, mxy - mny
	}
	for _, m := range []struct {
		n string
		w *World
	}{{"arena", mapArena()}, {"ctf", mapCTF()}, {"waves", mapWaves()}, {"tdm", mapTDM()}} {
		dx, dy := bounds(m.w)
		t.Logf("%s: %.0f x %.0f (%.0f m2)", m.n, dx, dy, dx*dy)
		if m.n != "tdm" && dx < 150 {
			t.Errorf("%s should be massive (%.0f x %.0f)", m.n, dx, dy)
		}
		if m.n == "tdm" && dx > 140 {
			t.Errorf("tdm should be smaller (%.0f x %.0f)", dx, dy)
		}
	}
}
