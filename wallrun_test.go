package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Wall running: only in the air, along a wall, rolls the model, allows a wall
// jump, and cannot be re-entered until you touch the ground again.
func TestWallRun(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	// arena floor: -40..40, wall at x=-40 (inner face). Put the player next to it.
	p.Pos = V3(-38.6, -20, 4.0) // in the air, near the -X wall
	p.Vel = V3(0, 8, 0)         // moving along +Y (parallel to the wall)
	p.OnGround = false
	dt := 1.0 / 60.0
	// step until wall run starts
	started := false
	for i := 0; i < 30; i++ {
		StepActor(p, g.World, V3(0, 1, 0), false, dt)
		if p.WallRun {
			started = true
			break
		}
	}
	if !started {
		t.Fatal("wall run never started while airborne next to a wall")
	}
	if p.WallRoll == 0 {
		t.Error("wall run did not roll the model")
	}
	// gravity is reduced while wall running: check we are not falling fast
	z0 := p.Pos.Z
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, V3(0, 1, 0), false, dt)
	}
	drop := z0 - p.Pos.Z
	t.Logf("wall run: rolled=%.2f rad, dropped %.2f units in 0.33s", p.WallRoll, drop)
	if drop > 2.0 {
		t.Errorf("fell too fast while wall running: %.2f", drop)
	}

	// jump off the wall
	StepActor(p, g.World, V3(0, 1, 0), true, dt)
	if p.WallRun {
		t.Error("still wall running after a wall jump")
	}
	if !p.WallJumped {
		t.Error("wall jump did not set the no-reentry flag")
	}
	if p.Vel.Z <= 0 {
		t.Errorf("wall jump gave no upward velocity: %v", p.Vel.Z)
	}

	// cannot wall run again until touching the ground
	p.Pos = V3(-38.6, -20, 4.0)
	p.Vel = V3(0, 8, 0)
	p.OnGround = false
	for i := 0; i < 30; i++ {
		StepActor(p, g.World, V3(0, 1, 0), false, dt)
		if p.WallRun {
			t.Fatal("re-entered wall run without touching the ground")
		}
	}
	// after touching the ground it works again
	p.Pos = V3(-20, -20, 0.1) // open floor, away from the wall
	p.Vel = V3(0, 2, -2)
	p.OnGround = false
	for i := 0; i < 30 && !p.OnGround; i++ {
		StepActor(p, g.World, V3(0, 1, 0), false, dt)
	}
	if !p.OnGround {
		t.Fatal("never landed")
	}
	if p.WallJumped {
		t.Error("touching the ground did not clear the wall-jump flag")
	}
	// and can wall run again after landing
	p.Pos = V3(-38.6, -20, 4.0)
	p.Vel = V3(0, 8, 0)
	p.OnGround = false
	started = false
	for i := 0; i < 30; i++ {
		StepActor(p, g.World, V3(0, 1, 0), false, dt)
		if p.WallRun {
			started = true
			break
		}
	}
	if !started {
		t.Error("could not wall run again after touching the ground")
	}
}

// No wall running on the ground.
func TestWallRunNeedsAir(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-38.6, -20, 0.05)
	p.OnGround = true
	p.Vel = V3(0, 8, 0)
	StepActor(p, g.World, V3(0, 1, 0), false, 1.0/60.0)
	if p.WallRun {
		t.Error("wall ran while on the ground")
	}
	_ = math.Abs
}
