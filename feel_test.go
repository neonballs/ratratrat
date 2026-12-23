package ratratrat

import (
	"math/rand"
	"testing"
)

// Coyote time: pressing jump just after walking off a ledge still jumps.
func TestCoyoteTime(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	// stand on an arena crate (top z=2.5, edge at x=-16), walk off east
	p.Pos = V3(-55.6, -20, 3.05)
	p.OnGround = true
	p.Vel = V3(6, 0, 0)
	dt := 1.0 / 60.0
	wish := V3(1, 0, 0)
	// walk until we have actually left the crate edge and are falling
	left := false
	for i := 0; i < 60; i++ {
		StepActor(p, g.World, wish, false, dt)
		if p.Pos.X > -54.4 && !p.OnGround {
			left = true
			break
		}
	}
	if !left {
		t.Fatal("never walked off the ledge")
	}
	// one tick later, press jump (inside the coyote window)
	StepActor(p, g.World, wish, false, dt)
	StepActor(p, g.World, wish, true, dt)
	if p.Vel.Z < JUMPVEL*0.8 {
		t.Errorf("coyote jump did not fire: vz=%.2f", p.Vel.Z)
	}
}

// Jump buffering: pressing jump just before landing fires on landing.
func TestJumpBuffer(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-20, -20, 1.2)
	p.OnGround = false
	p.Vel = V3(0, 0, -6)
	dt := 1.0 / 60.0
	// press jump while still falling
	StepActor(p, g.World, V3(0, 0, 0), true, dt)
	if p.Vel.Z > 0 {
		t.Fatal("jumped in mid-air")
	}
	// keep holding: should jump as soon as we land
	jumped := false
	for i := 0; i < 40; i++ {
		StepActor(p, g.World, V3(0, 0, 0), true, dt)
		if p.Vel.Z > 3 {
			jumped = true
			break
		}
	}
	if !jumped {
		t.Error("buffered jump did not fire on landing")
	}
}

// Killing someone emits a "kill" event naming the killer.
func TestKillEvent(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddPlayerID(2, "B", -1)
	g.SpawnAtForTest(a, g.World.Spawns[0])
	g.SpawnAtForTest(b, g.World.Spawns[1])
	g.DrainEvents()
	g.damage(b, 9999, a)
	saw := false
	for _, e := range g.DrainEvents() {
		if e.Kind == "kill" {
			saw = true
			if e.Actor != a.ID {
				t.Errorf("kill event actor = %d, want killer %d", e.Actor, a.ID)
			}
		}
	}
	if !saw {
		t.Error("no kill event emitted")
	}
	// a suicide does not emit a kill
	g.damage(a, 9999, nil)
	for _, e := range g.DrainEvents() {
		if e.Kind == "kill" {
			t.Error("suicide emitted a kill event")
		}
	}
}

// TDM kills flash the team score banner.
func TestTDMScoresFlashBanner(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_TDM, Bots: 0, FragLim: 10}, rand.New(rand.NewSource(4)))
	a := g.AddPlayerID(1, "A", 0)
	b := g.AddPlayerID(2, "B", 1)
	g.SpawnAtForTest(a, g.World.RedBase)
	g.SpawnAtForTest(b, g.World.BluBase)
	g.damage(b, 9999, a)
	if g.ScoreFlash <= 0 {
		t.Error("TDM kill did not set the score banner")
	}
	if g.ScoreTeam != 0 {
		t.Errorf("ScoreTeam = %d, want 0", g.ScoreTeam)
	}
}
