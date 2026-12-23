package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// A bot that has just come into sight of a target must wait its reaction time
// before firing — and re-acquiring after losing sight costs reaction again.
func TestBotReactionTime(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	b := g.AddBot(-1)
	b.Pos = V3(-24, 2, 0.1)
	b.Weapon = W_MGUN
	p.Pos = V3(-24, -14, 0.1)
	sk := Skills[DIFF_NORMAL]
	t.Logf("normal reaction = %.2fs, think max = %.2fs", sk.Reaction, sk.ThinkMax)
	dt := 1.0 / 60.0
	firstShot := -1.0
	for i := 0; i < 60*3; i++ {
		b.Pos = V3(-24, 2, 0.1)
		b.Vel = Vec3{}
		b.OnGround = true
		b.Yaw = math.Atan2(p.Pos.Y-b.Pos.Y, p.Pos.X-b.Pos.X)
		b.Pitch = 0
		prev := b.Cool[W_MGUN]
		g.Update(dt)
		if b.Cool[W_MGUN] > prev && firstShot < 0 {
			firstShot = float64(i) * dt
		}
	}
	t.Logf("first shot after %.2fs", firstShot)
	if firstShot < 0 {
		t.Fatal("bot never fired")
	}
	if firstShot < sk.Reaction*0.7 {
		t.Errorf("bot fired too fast after seeing the target: %.2fs (reaction %.2f)", firstShot, sk.Reaction)
	}
}

// A target that leaves and re-enters view must cost reaction time again.
func TestBotReacquireReaction(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	b := g.AddBot(-1)
	b.Pos = V3(-24, 2, 0.1)
	b.Weapon = W_MGUN
	p.Pos = V3(-24, -14, 0.1)
	dt := 1.0 / 60.0
	step := func() {
		b.Pos = V3(-24, 2, 0.1)
		b.Vel = Vec3{}
		b.OnGround = true
		b.Yaw = math.Atan2(p.Pos.Y-b.Pos.Y, p.Pos.X-b.Pos.X)
		b.Pitch = 0
		g.Update(dt)
	}
	// let it see and react
	for i := 0; i < 90; i++ {
		step()
	}
	if b.AI.React > 0 {
		t.Fatalf("react still pending after 1.5s: %.2f", b.AI.React)
	}
	// hide the target behind a wall (teleport far away), let the bot lose it
	p.Pos = V3(30, 30, 0.1)
	for i := 0; i < 30; i++ {
		step()
	}
	// bring it back into view: reaction must be pending again
	p.Pos = V3(-24, -14, 0.1)
	step()
	if b.AI.React <= 0 {
		t.Errorf("re-acquiring a target gave no reaction time (react=%.2f)", b.AI.React)
	}
}
