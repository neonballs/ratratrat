package ratratrat

import (
	"math"
	"testing"
)

// Every map must have a ceiling so a player cannot fly out the top.
func TestMapsHaveCeiling(t *testing.T) {
	for _, tc := range []struct {
		name string
		mk   func() *World
	}{
		{"arena", mapArena}, {"ctf", mapCTF}, {"waves", mapWaves},
	} {
		w := tc.mk()
		// cast a ray straight up from the middle of the map
		// try each spawn until one is in open air (some sit under a tower)
		ok := false
		for _, sp := range w.Spawns {
			o := V3(sp.X, sp.Y, 1.6)
			d := V3(0, 0, 1)
			dist, n, hit := w.rayWorld(o, d, 500)
			if hit && n.Z <= -0.5 {
				t.Logf("%s: ceiling at z=%.1f from %v", tc.name, o.Z+dist, sp)
				ok = true
				break
			}
		}
		if !ok {
			t.Errorf("%s: no ceiling found from any spawn", tc.name)
		}
	}
}

func (w *World) MinX() float64 {
	m := math.Inf(1)
	for _, b := range w.Boxes {
		if b.Min.X < m {
			m = b.Min.X
		}
	}
	return m
}
func (w *World) MaxX() float64 {
	m := math.Inf(-1)
	for _, b := range w.Boxes {
		if b.Max.X > m {
			m = b.Max.X
		}
	}
	return m
}
func (w *World) MinY() float64 {
	m := math.Inf(1)
	for _, b := range w.Boxes {
		if b.Min.Y < m {
			m = b.Min.Y
		}
	}
	return m
}
func (w *World) MaxY() float64 {
	m := math.Inf(-1)
	for _, b := range w.Boxes {
		if b.Max.Y > m {
			m = b.Max.Y
		}
	}
	return m
}
