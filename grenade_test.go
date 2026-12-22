package ratratrat

import (
	"math/rand"
	"testing"
)

func TestGrenadeBouncesAndExplodes(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(0, 0, 0.1)
	p.Yaw = 0
	p.Pitch = 0.6 // lob upward
	in := Input{Weapon: -1, Grenade: true}
	g.StepPlayer(p, in, 1.0/60.0)
	if len(g.Grenades) != 1 {
		t.Fatalf("grenade not spawned: %d", len(g.Grenades))
	}
	gr := g.Grenades[0]
	bounces := 0
	prevZ := gr.Vel.Z
	exploded := false
	for i := 0; i < 60*4; i++ {
		g.Update(1.0 / 60.0)
		if len(g.Grenades) == 0 {
			exploded = true
			break
		}
		gr = g.Grenades[0]
		if prevZ < -2 && gr.Vel.Z > 0.5 {
			bounces++
		}
		prevZ = gr.Vel.Z
	}
	if !exploded {
		t.Fatal("grenade never exploded")
	}
	if bounces == 0 {
		t.Error("grenade never bounced off the floor")
	}
	t.Logf("bounces=%d", bounces)
}

func TestGrenadeDamagesNearby(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddPlayerID(2, "B", -1)
	a.Pos = V3(0, 0, 0.1)
	b.Pos = V3(2, 0, 0.1)
	g.explodeGrenade(V3(1, 0, 0.5), a)
	if b.Health >= 100 {
		t.Errorf("b took no damage: %d", b.Health)
	}
	if b.Vel.Len() < 1 {
		t.Error("b was not pushed")
	}
}
