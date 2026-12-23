package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Frag and sticky must have a bigger blast radius than before.
func TestGrenadeRadiiBuffed(t *testing.T) {
	if GREN_RADIUS < 9 {
		t.Errorf("frag radius %v, want >= 9", GREN_RADIUS)
	}
	if GREN_STICKY_RADIUS < 8 {
		t.Errorf("sticky radius %v, want >= 8", GREN_STICKY_RADIUS)
	}
	// a target 8 units from a frag blast should now take damage
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddPlayerID(2, "B", -1)
	a.Pos = V3(-30, -30, 0.1)
	b.Pos = V3(-30+8, -30, 0.1)
	g.SpawnAtForTest(a, a.Pos)
	g.SpawnAtForTest(b, b.Pos)
	b.Pos = V3(-22, -30, 0.1)
	b.Health = 100
	g.explodeAt(V3(-30, -30, 0.5), a, GREN_RADIUS, GREN_DAMAGE)
	if b.Health >= 100 {
		t.Errorf("frag blast at 8 units did not hurt: hp=%d", b.Health)
	}
	t.Logf("frag at 8 units -> hp %d", b.Health)
}

// C4: thrown, sticks, arms, locks the owner's weapons until detonated.
func TestC4LocksAndDetonates(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	g.SpawnAtForTest(p, g.World.Spawns[0])
	p.GrenadeType = GREN_C4
	p.Weapon = W_SHOTGUN
	dt := 1.0 / 60.0
	p.Pitch = -0.4
	g.fireGrenade(p)
	if len(g.Grenades) != 1 || !g.Grenades[0].C4 {
		t.Fatal("C4 not thrown")
	}
	// let it fly, stick and arm
	for i := 0; i < 120 && !g.Grenades[0].Armed; i++ {
		g.Update(dt)
	}
	if !g.Grenades[0].Armed {
		t.Fatal("C4 never armed")
	}
	if !g.C4Locked(p) {
		t.Error("C4 armed but owner not locked")
	}
	// can't fire another weapon while armed
	before := p.Cool[p.Weapon]
	fired := g.StepPlayer(p, Input{Weapon: W_MGUN, Fire: true}, dt)
	if fired {
		t.Error("fired a weapon while C4 was armed")
	}
	if p.Weapon != W_SHOTGUN {
		t.Errorf("weapon switched while C4 armed: %d", p.Weapon)
	}
	_ = before
	// step away so we don't kill ourselves with our own C4
	p.Pos = V3(-60, -60, 0.1)
	// detonate with the grenade key
	g.fireGrenade(p)
	for i := 0; i < 5; i++ {
		g.Update(dt)
	}
	if len(g.Grenades) != 0 {
		t.Error("C4 did not detonate")
	}
	if g.C4Locked(p) {
		t.Error("still locked after detonation")
	}
	// firing works again
	if !g.StepPlayer(p, Input{Weapon: -1, Fire: true}, dt) {
		t.Error("could not fire after detonating C4")
	}
}

// C4 is removed when its owner dies (no permanent lockout).
func TestC4DroppedOnDeath(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	p := g.AddPlayerID(1, "P", -1)
	b := g.AddPlayerID(2, "B", -1)
	g.SpawnAtForTest(p, g.World.Spawns[0])
	g.SpawnAtForTest(b, g.World.Spawns[1])
	p.GrenadeType = GREN_C4
	g.fireGrenade(p)
	for i := 0; i < 120 && (len(g.Grenades) == 0 || !g.Grenades[0].Armed); i++ {
		g.Update(1.0 / 60.0)
	}
	g.damage(p, 9999, b)
	if g.C4Locked(p) {
		t.Error("C4 stayed armed after the owner died")
	}
	if math.Abs(0) > 0 {
		t.Log("")
	}
}
