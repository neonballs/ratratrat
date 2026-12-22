package ratratrat

import (
	"encoding/json"
	"math/rand"
	"testing"
)

func TestSlidingInSnapshot(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-8, -20, 0.05)
	p.OnGround = true
	p.Vel = V3(7, 0, 0)
	g.StepPlayer(p, Input{Weapon: -1, Slide: true}, 1.0/60.0)
	if !p.Sliding {
		t.Fatal("not sliding")
	}
	snap := g.MakeSnapshot(1, nil)
	b, _ := json.Marshal(snap)
	var back Snapshot
	json.Unmarshal(b, &back)
	if !back.Actors[0].Sliding {
		t.Fatal("snapshot lost the sliding flag")
	}
	c := NewGameWith(Config{Mode: MODE_DM}, rand.New(rand.NewSource(2)))
	c.NoSim = true
	c.ApplySnapshot(back, -1)
	a := c.Actors[0]
	if !a.Sliding {
		t.Error("client actor not sliding")
	}
	if a.BodyH != SLIDE_HEIGHT {
		t.Errorf("client body height = %v, want %v", a.BodyH, SLIDE_HEIGHT)
	}
	// standing again propagates too
	p.Sliding = false
	snap2 := g.MakeSnapshot(2, nil)
	c.ApplySnapshot(snap2, -1)
	if c.Actors[0].Sliding {
		t.Error("client still sliding after the server stopped")
	}
}
