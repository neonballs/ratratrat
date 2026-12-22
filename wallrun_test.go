package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Wall running (Banana Shooter style): airborne next to a wall with speed ->
// stick and run along it; jump off with a boost; cannot re-attach to the same
// wall until you touch the ground.
func TestWallRun(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	// arena: wall inner face at x = -39. Stand just clear of it, in the air,
	// moving along the wall (+Y).
	p.Pos = V3(-38.45, -20, 4.0)
	p.Yaw = math.Pi / 2
	p.Vel = V3(0, 8, 0)
	p.OnGround = false
	dt := 1.0 / 60.0
	wish := V3(0, 1, 0)

	started := false
	for i := 0; i < 10; i++ {
		StepActor(p, g.World, wish, false, dt)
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
	// gravity is reduced while wall running
	z0 := p.Pos.Z
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, wish, false, dt)
	}
	drop := z0 - p.Pos.Z
	t.Logf("wall run: roll=%.2f rad, dropped %.2f in 0.33s, speed=%.1f", p.WallRoll, drop, math.Hypot(p.Vel.X, p.Vel.Y))
	if drop > 1.5 {
		t.Errorf("fell too fast while wall running: %.2f", drop)
	}
	if math.Hypot(p.Vel.X, p.Vel.Y) < 7 {
		t.Errorf("lost speed along the wall: %.2f", math.Hypot(p.Vel.X, p.Vel.Y))
	}

	// wall jump: needs a fresh press
	p.JumpPress = true
	StepActor(p, g.World, wish, true, dt)
	if p.WallRun {
		t.Error("still wall running after a wall jump")
	}
	if !p.WallJumped {
		t.Error("wall jump did not set the no-reentry flag")
	}
	if p.Vel.Z <= 0 {
		t.Errorf("wall jump gave no upward velocity: %v", p.Vel.Z)
	}
	if p.Vel.X <= 0 {
		t.Errorf("wall jump did not push away from the wall: %v", p.Vel.X)
	}

	// cannot re-attach to the same wall until touching the ground
	p.Pos = V3(-38.45, -20, 4.0)
	p.Vel = V3(0, 8, 0)
	p.OnGround = false
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, wish, false, dt)
		if p.WallRun {
			t.Fatal("re-attached to the same wall without touching the ground")
		}
	}

	// landing clears the flag
	p.Pos = V3(-20, -20, 0.3)
	p.Vel = V3(0, 0, 0)
	p.OnGround = false
	for i := 0; i < 30 && !p.OnGround; i++ {
		StepActor(p, g.World, wish, false, dt)
	}
	if !p.OnGround {
		t.Fatal("never landed")
	}
	if p.WallJumped {
		t.Error("touching the ground did not clear the wall-jump flag")
	}
	// and wall running works again
	p.Pos = V3(-38.45, -20, 4.0)
	p.Vel = V3(0, 8, 0)
	p.OnGround = false
	started = false
	for i := 0; i < 10; i++ {
		StepActor(p, g.World, wish, false, dt)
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
	p.Pos = V3(-38.45, -20, 0.05)
	p.OnGround = true
	p.Vel = V3(0, 8, 0)
	StepActor(p, g.World, V3(0, 1, 0), false, 1.0/60.0)
	if p.WallRun {
		t.Error("wall ran while on the ground")
	}
}

// Jumping straight at a wall still lets you run along it (tangent comes from
// the wish direction).
func TestWallRunJumpStraightAtWall(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-38.45, -20, 3.0)
	p.Yaw = math.Pi // facing -X, into the wall
	p.Vel = V3(-6, 0, 0)
	p.OnGround = false
	dt := 1.0 / 60.0
	started := false
	for i := 0; i < 10; i++ {
		StepActor(p, g.World, V3(0, 1, 0), false, dt)
		if p.WallRun {
			started = true
			break
		}
	}
	if !started {
		t.Fatal("could not wall run after jumping straight at a wall")
	}
	if math.Abs(p.Vel.Y) < 3 {
		t.Errorf("did not redirect along the wall: vel=%v", p.Vel)
	}
}

// Wall running must speed the player up, not slow them down: the speed you
// arrive with is preserved (collision would otherwise eat it) and boosted.
func TestWallRunSpeedsUp(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(4)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-38.45, -20, 0.05)
	p.Yaw = 0.6
	p.OnGround = true
	p.Vel = V3(6, 4, 0) // ~7.2 speed, partly into the wall, partly along it
	dt := 1.0 / 60.0
	wish := V3(-0.5, 0.86, 0).Norm()
	start := math.Hypot(p.Vel.X, p.Vel.Y)
	StepActor(p, g.World, wish, true, dt) // jump at the wall
	attached := false
	for i := 0; i < 30; i++ {
		StepActor(p, g.World, wish, false, dt)
		if p.WallRun {
			attached = true
			break
		}
	}
	if !attached {
		t.Fatal("did not attach to the wall")
	}
	atAttach := math.Hypot(p.Vel.X, p.Vel.Y)
	if atAttach < start {
		t.Errorf("wall run slowed the player on attach: %.2f -> %.2f", start, atAttach)
	}
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, wish, false, dt)
	}
	after := math.Hypot(p.Vel.X, p.Vel.Y)
	t.Logf("speed: start %.2f -> attach %.2f -> after 0.33s %.2f", start, atAttach, after)
	if after <= atAttach {
		t.Errorf("wall running did not speed up: %.2f -> %.2f", atAttach, after)
	}
}
