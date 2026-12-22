package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Run alongside the wall on the ground, jump onto the wall: speed must go UP
// and the jump's upward velocity must be kept.
func TestWallRunFromGroundAlongWall(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-38.5, -20, 0.001) // next to the -X wall, on the floor
	p.Yaw = math.Pi / 2           // facing +Y, along the wall
	p.OnGround = true
	p.Vel = V3(0, 7.0, 0)
	dt := 1.0 / 60.0
	wish := V3(0, 1, 0)

	// settle on the floor and build running speed
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, wish, false, dt)
	}
	if !p.OnGround {
		t.Fatalf("expected to be on the ground, pos=%v", p.Pos)
	}
	if p.WallRun {
		t.Fatal("wall ran while on the ground")
	}
	groundSpd := math.Hypot(p.Vel.X, p.Vel.Y)
	t.Logf("ground running speed=%.2f", groundSpd)

	// jump onto the wall
	StepActor(p, g.World, wish, true, dt)
	if p.Vel.Z < 5 {
		t.Fatalf("jump did not give upward speed: vz=%.2f", p.Vel.Z)
	}
	attached := false
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, wish, false, dt)
		if p.WallRun {
			attached = true
			break
		}
	}
	if !attached {
		t.Fatal("never attached to the wall after jumping")
	}
	attSpd := math.Hypot(p.Vel.X, p.Vel.Y)
	t.Logf("attach: speed=%.2f (ground %.2f) vz=%.2f", attSpd, groundSpd, p.Vel.Z)
	if p.Vel.Z < 3 {
		t.Errorf("jump's upward velocity was crushed on attach: vz=%.2f", p.Vel.Z)
	}
	if attSpd <= groundSpd {
		t.Errorf("wall run did not boost speed: %.2f -> %.2f", groundSpd, attSpd)
	}
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, wish, false, dt)
	}
	after := math.Hypot(p.Vel.X, p.Vel.Y)
	t.Logf("after 0.33s wall running: speed=%.2f", after)
	if after <= attSpd {
		t.Errorf("wall running did not accelerate: %.2f -> %.2f", attSpd, after)
	}
}
