package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// How conservative are the defuse bots in practice? Measure engagement
// distance, retreats, and whether snipers keep range.
func TestDefuseConservativeStats(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 8, Difficulty: DIFF_NORMAL, FragLim: 50},
		rand.New(rand.NewSource(3)))
	dt := 1.0 / 60.0
	engaged, sumDist := 0, 0.0
	sniperEng, sniperSum := 0, 0.0
	plants, atkW, defW, counted := 0, 0, 0, false
	lastState := g.Def.Bomb.State
	for i := 0; i < 60*400; i++ {
		g.Update(dt)
		for _, b := range g.Actors {
			if !b.Alive || !b.IsBot {
				continue
			}
			var tgt *Actor
			for _, o := range g.Actors {
				if o != b && o.Alive && o.Team != b.Team && g.botCanSee(b, o) {
					tgt = o
					break
				}
			}
			if tgt == nil {
				continue
			}
			d := b.Pos.Dist(tgt.Pos)
			engaged++
			sumDist += d
			if g.abilityOf(b) == ABIL_SPOT {
				sniperEng++
				sniperSum += d
			}
		}
		if g.Def.Bomb.State == BOMB_PLANTED && lastState != BOMB_PLANTED {
			plants++
		}
		lastState = g.Def.Bomb.State
		if g.Def.Phase == DEF_OVER && !counted {
			counted = true
			if g.Def.RoundWin == DEF_ATK {
				atkW++
			} else {
				defW++
			}
		}
		if g.Def.Phase != DEF_OVER {
			counted = false
		}
	}
	avg := sumDist / math.Max(1, float64(engaged))
	savg := sniperSum / math.Max(1, float64(sniperEng))
	t.Logf("avg engagement distance %.1f  sniper %.1f  plants=%d atk=%d def=%d rounds=%d",
		avg, savg, plants, atkW, defW, g.Def.Round)
	if avg < 12 {
		t.Errorf("bots fight too close on average (%.1f)", avg)
	}
}
