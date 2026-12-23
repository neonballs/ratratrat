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
	p.Pos = V3(-98.5, -20, 0.001) // next to the -X wall, on the floor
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
	// vertical speed is greatly slowed on the wall (no launching up)
	if p.Vel.Z > WALLRUN_VZ_MAX+0.05 {
		t.Errorf("vertical speed not damped on attach: vz=%.2f", p.Vel.Z)
	}
	// horizontal speed is multiplied along the wall where we face
	if attSpd <= groundSpd {
		t.Errorf("wall run did not boost speed: %.2f -> %.2f", groundSpd, attSpd)
	}
	// direction: facing +Y along the wall
	if p.Vel.Y <= 0 {
		t.Errorf("wall run direction is not along the facing direction: vel=%v", p.Vel)
	}
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, wish, false, dt)
		if math.Abs(p.Vel.Z) > WALLRUN_VZ_MAX+0.05 {
			t.Errorf("vertical speed grew while wall running: vz=%.2f", p.Vel.Z)
		}
	}
	after := math.Hypot(p.Vel.X, p.Vel.Y)
	t.Logf("after 0.33s wall running: speed=%.2f", after)
	if after <= attSpd {
		t.Errorf("wall running did not accelerate: %.2f -> %.2f", attSpd, after)
	}
}
