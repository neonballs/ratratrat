package ratratrat

import (
	"math/rand"
	"testing"
)

// A sliding actor must show as sliding to other clients via the snapshot,
// and the local player's predicted slide state must not be clobbered.
func TestSlideNetSync(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	a := g.AddPlayerID(1, "A", -1)
	g.AddPlayerID(2, "B", -1)
	a.Pos = V3(-8, -20, 0.05)
	a.OnGround = true
	a.Vel = V3(7, 0, 0)
	g.StepPlayer(a, Input{Weapon: -1, Slide: true}, 1.0/60.0)
	if !a.Sliding {
		t.Fatal("A not sliding")
	}
	snap := g.MakeSnapshot(1, nil)
	// client view: local player is B, so A is remote
	c := NewGameWith(Config{Mode: MODE_DM}, rand.New(rand.NewSource(2)))
	c.NoSim = true
	c.ApplySnapshot(snap, 2)
	ra := c.ActorByID(1)
	if ra == nil || !ra.Sliding || ra.BodyH != SLIDE_HEIGHT {
		t.Errorf("remote actor not sliding: %+v", ra)
	}
	// and for the local player (A), a snapshot that says not-sliding must not
	// clobber the prediction
	c2 := NewGameWith(Config{Mode: MODE_DM}, rand.New(rand.NewSource(3)))
	c2.NoSim = true
	// local player exists and is mid-slide (predicted)
	la := c2.AddPlayerID(1, "A", -1)
	la.Sliding = true
	la.BodyH = SLIDE_HEIGHT
	la.BodyR = SLIDE_RADIUS
	c2.ApplySnapshot(snap, 1)
	la = c2.ActorByID(1)
	if !la.Sliding || la.BodyH != SLIDE_HEIGHT {
		t.Error("local player's slide was clobbered by the snapshot")
	}
}
