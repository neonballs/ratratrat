package ratratrat

import (
	"math/rand"
	"testing"
)

func TestBotActions(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 6, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(5)))
	jumps, dashes, orbs, shots := 0, 0, 0, 0
	prevDash := map[int]float64{}
	prevOrb := map[int]float64{}
	prevCool := map[int][NUMW]float64{}
	air := map[int]bool{}
	for i := 0; i < 60*30; i++ {
		g.Update(1.0 / 60.0)
		for _, a := range g.Actors {
			if !a.IsBot {
				continue
			}
			if a.DashCD > prevDash[a.ID] {
				dashes++
			}
			prevDash[a.ID] = a.DashCD
			if a.OrbCD > prevOrb[a.ID] {
				orbs++
			}
			prevOrb[a.ID] = a.OrbCD
			for w := 0; w < NUMW; w++ {
				if a.Cool[w] > prevCool[a.ID][w] {
					shots++
				}
			}
			prevCool[a.ID] = a.Cool
			if !a.OnGround && !air[a.ID] && a.Vel.Z > 4 {
				jumps++
			}
			air[a.ID] = !a.OnGround
		}
	}
	t.Logf("30s: jumps=%d dashes=%d orbs=%d shots=%d", jumps, dashes, orbs, shots)
}
