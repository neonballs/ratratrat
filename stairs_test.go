package ratratrat

import (
	"math/rand"
	"testing"
)

// Walking up stairs must work without jumping (step-up).
func TestStairsWalkUp(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	// arena: stairs from x=15 down to x=7, rising toward the platform (top 4)
	p.Pos = V3(21.5, 0, 0.05)
	p.Yaw = 3.14159 // facing -X, up the stairs
	p.OnGround = true
	dt := 1.0 / 60.0
	in := Input{Weapon: -1, Yaw: p.Yaw, WishX: -1, WishY: 0}
	// walk up until we are on the platform (x <= 6), then stop
	reached := false
	for i := 0; i < 240; i++ {
		g.StepPlayer(p, in, dt)
		if p.Pos.X <= 9 {
			reached = true
			break
		}
	}
	t.Logf("pos=%v onGround=%v reached=%v", p.Pos, p.OnGround, reached)
	if !reached || p.Pos.Z < 4.9 {
		t.Errorf("did not climb the stairs: x=%.2f z=%.2f", p.Pos.X, p.Pos.Z)
	}
	if !p.OnGround {
		t.Error("not standing on the platform")
	}
}
