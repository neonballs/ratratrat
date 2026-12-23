package ratratrat

import (
	"math/rand"
	"testing"
)

// Each of the 16 maps must be playable in its mode (bots move, spawns work).
func TestAllMapsPlayable(t *testing.T) {
	for _, mi := range Maps {
		g := NewSoloGame(Config{Mode: mi.Mode, Map: mi.Name, Bots: 4, Difficulty: DIFF_NORMAL, FragLim: 15}, rand.New(rand.NewSource(5)))
		for i := 0; i < 60*8; i++ {
			g.Update(1.0 / 60.0)
		}
		// nobody should be stuck inside geometry or fallen out of the world
		for _, a := range g.Actors {
			if a.Pos.Z < -2 {
				t.Errorf("%s: actor %s fell out of the world (z=%.1f)", mi.Name, a.Name, a.Pos.Z)
			}
			if !a.Alive {
				continue
			}
			if !a.canFit(g.World, a.Pos.X, a.Pos.Y, a.Pos.Z+0.01) {
				t.Errorf("%s: actor %s ended inside geometry at %v", mi.Name, a.Name, a.Pos)
			}
		}
	}
}
