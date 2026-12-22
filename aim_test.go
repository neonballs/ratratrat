package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Bots should not be laser-accurate: easy must land far fewer shots than hard.
func TestBotAimIsImperfect(t *testing.T) {
	hits := func(diff int, seeds int) float64 {
		total := 0
		for sd := 0; sd < seeds; sd++ {
			rng := rand.New(rand.NewSource(int64(11 + sd*7)))
			g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: diff}, rng)
			p := g.AddPlayerID(1, "P", -1)
			b := g.AddBot(-1)
			// stand the player in the open, 16 units away, facing the bot
			p.Pos = V3(-24, -14, 0.1)
			b.Pos = V3(-24, 2, 0.1)
			b.Weapon = W_MGUN
			p.Health = 1000000
			count := 0
			for i := 0; i < 60*10; i++ {
				// keep the duel fixed: bot stands on the ground staring at
				// the player (reset velocity so gravity doesn't pile up)
				b.Pos = V3(-24, 2, 0.1)
				b.Vel = Vec3{}
				b.OnGround = true
				b.Yaw = math.Atan2(p.Pos.Y-b.Pos.Y, p.Pos.X-b.Pos.X)
				b.Pitch = 0
				g.Update(1.0 / 60.0)
				if p.Health < 1000000 {
					count += 1000000 - p.Health
					p.Health = 1000000
				}
			}
			total += count
		}
		return float64(total) / float64(seeds)
	}
	easy := hits(DIFF_EASY, 6)
	normal := hits(DIFF_NORMAL, 6)
	hard := hits(DIFF_HARD, 6)
	t.Logf("avg damage in 10s (stationary target, 16u): easy=%.0f normal=%.0f hard=%.0f", easy, normal, hard)
	if easy >= hard {
		t.Errorf("easy (%.0f) should deal less damage than hard (%.0f)", easy, hard)
	}
	if hard == 0 {
		t.Error("hard bot never hit anything")
	}
	// a moving target must be harder to hit than a stationary one
	moving := func(diff int) float64 {
		total := 0
		for sd := 0; sd < 6; sd++ {
			rng := rand.New(rand.NewSource(int64(11 + sd*7)))
			g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: diff}, rng)
			p := g.AddPlayerID(1, "P", -1)
			b := g.AddBot(-1)
			p.Pos = V3(-24, -14, 0.1)
			b.Pos = V3(-24, 2, 0.1)
			b.Weapon = W_MGUN
			p.Health = 1000000
			count := 0
			for i := 0; i < 60*10; i++ {
				b.Pos = V3(-24, 2, 0.1)
				b.Vel = Vec3{}
				b.OnGround = true
				b.Yaw = math.Atan2(p.Pos.Y-b.Pos.Y, p.Pos.X-b.Pos.X)
				b.Pitch = 0
				// slide the target sideways at sprint speed
				p.Vel = V3(7.0, 0, 0)
				g.Update(1.0 / 60.0)
				if p.Health < 1000000 {
					count += 1000000 - p.Health
					p.Health = 1000000
				}
			}
			total += count
		}
		return float64(total) / 6
	}
	mov := moving(DIFF_NORMAL)
	t.Logf("normal vs moving target: %.0f (stationary was %.0f)", mov, normal)
	if mov >= normal {
		t.Errorf("moving target was not harder: moving=%.0f stationary=%.0f", mov, normal)
	}
}

func TestScatterDirStaysRoughlyForward(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	dir := V3(1, 0, 0)
	for i := 0; i < 200; i++ {
		d := g.scatterDir(dir, 0.2)
		if d.Len() < 0.99 || d.Len() > 1.01 {
			t.Fatalf("scatter not normalised: %v", d)
		}
		if d.X < 0.9 {
			t.Fatalf("scatter too wide: %v", d)
		}
	}
}
