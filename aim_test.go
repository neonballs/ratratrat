package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Bots should not be laser-accurate: easy must land far fewer shots than hard.
func TestBotAimIsImperfect(t *testing.T) {
	hits := func(diff int) int {
		rng := rand.New(rand.NewSource(11))
		g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: diff}, rng)
		p := g.AddPlayerID(1, "P", -1)
		b := g.AddBot(-1)
		// stand the player in the open, 18 units away, facing the bot
		p.Pos = V3(-24, -14, 0.1)
		b.Pos = V3(-24, 2, 0.1)
		b.Weapon = W_MGUN
		p.Health = 1000000
		count := 0
		for i := 0; i < 60*10; i++ {
			// keep the duel fixed: bot stares straight at the player
			b.Pos = V3(-24, 2, 0.1)
			b.Yaw = math.Atan2(p.Pos.Y-b.Pos.Y, p.Pos.X-b.Pos.X)
			b.Pitch = 0
			g.Update(1.0 / 60.0)
			if p.Health < 1000000 {
				count += 1000000 - p.Health
				p.Health = 1000000
			}
		}
		return count
	}
	easy := hits(DIFF_EASY)
	normal := hits(DIFF_NORMAL)
	hard := hits(DIFF_HARD)
	t.Logf("damage dealt in 10s: easy=%d normal=%d hard=%d", easy, normal, hard)
	if easy >= hard {
		t.Errorf("easy (%d) should deal less damage than hard (%d)", easy, hard)
	}
	if hard == 0 {
		t.Error("hard bot never hit anything")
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
