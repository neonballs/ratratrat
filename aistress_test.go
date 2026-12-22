package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Aim error must grow with target speed, distance, own speed and stress.
func TestBotAimErrorScales(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(1)))
	b := g.AddBot(-1)
	b.Pos = V3(-20, -20, 0.1)
	tgt := g.AddPlayerID(9, "T", -1)
	tgt.Pos = V3(-12, -20, 0.1) // 8 units away
	sk := Skills[DIFF_NORMAL]

	calm := g.botAimError(b, tgt, sk)
	tgt.Vel = V3(7.5, 0, 0) // sprinting target
	fast := g.botAimError(b, tgt, sk)
	tgt.Vel = Vec3{}
	b.Vel = V3(7, 0, 0)
	moving := g.botAimError(b, tgt, sk)
	b.Vel = Vec3{}
	b.AI.Stress = 1
	stressed := g.botAimError(b, tgt, sk)
	t.Logf("calm=%.3f fastTarget=%.3f movingSelf=%.3f stressed=%.3f", calm, fast, moving, stressed)
	if fast <= calm {
		t.Error("faster target did not increase aim error")
	}
	if moving <= calm {
		t.Error("own movement did not increase aim error")
	}
	if stressed <= calm*1.5 {
		t.Error("stress did not increase aim error enough")
	}
	// distance
	tgt.Pos = V3(10, -20, 0.1) // 30 units
	b.AI.Stress = 0
	far := g.botAimError(b, tgt, sk)
	if far <= calm {
		t.Error("distance did not increase aim error")
	}
}

// Stress grows with a crowd, low health and recent damage.
func TestBotStress(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(2)))
	b := g.AddBot(-1)
	b.Pos = V3(-20, -20, 0.1)
	if s := g.botStress(b); s != 0 {
		t.Errorf("lone healthy bot has stress %.2f", s)
	}
	for i := 0; i < 4; i++ {
		o := g.AddPlayerID(100+i, "E", -1)
		o.Pos = V3(-20+float64(i+1)*2, -20, 0.1)
	}
	crowd := g.botStress(b)
	b.Health = 20
	hurt := g.botStress(b)
	t.Logf("crowd=%.2f crowd+lowhp=%.2f", crowd, hurt)
	if crowd <= 0.2 {
		t.Error("crowd did not raise stress")
	}
	if hurt <= crowd {
		t.Error("low health did not raise stress")
	}
	if hurt > 1 {
		t.Errorf("stress not clamped: %.2f", hurt)
	}
}

// Bots should actually use wall running and wall jumps over a long sim.
func TestBotsWallRun(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_TDM, Bots: 7, Difficulty: DIFF_HARD}, rand.New(rand.NewSource(3)))
	wallruns, walljumps := 0, 0
	wasWall := map[int]bool{}
	for i := 0; i < 60*120; i++ {
		g.Update(1.0 / 60.0)
		for _, a := range g.Actors {
			if !a.IsBot {
				continue
			}
			if a.WallRun && !wasWall[a.ID] {
				wallruns++
			}
			if a.WallJumpedNow {
				walljumps++
			}
			wasWall[a.ID] = a.WallRun
		}
	}
	t.Logf("2min TDM: wall runs started=%d, wall jumps=%d", wallruns, walljumps)
	if wallruns == 0 {
		t.Error("bots never wall ran")
	}
	if walljumps == 0 {
		t.Error("bots never wall jumped")
	}
}

// Bots should sometimes retreat when hurt.
func TestBotsRetreat(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 4, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(4)))
	// hurt every bot to 20 hp and let them think
	for _, a := range g.Actors {
		if a.IsBot {
			a.Health = 20
		}
	}
	retreats := 0
	for i := 0; i < 60*30; i++ {
		g.Update(1.0 / 60.0)
		for _, a := range g.Actors {
			if a.IsBot && a.AI.Retreat > 0 {
				retreats++
			}
		}
	}
	t.Logf("30s: retreat ticks = %d", retreats)
	if retreats == 0 {
		t.Error("hurt bots never retreated")
	}
}

var _ = math.Abs
