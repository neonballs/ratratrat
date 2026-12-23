package ratratrat

import (
	"math/rand"
	"testing"
)

// Smoke is one-way: a viewer inside can see out; a viewer outside cannot see in.
func TestSmokeOneWay(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	viewer := g.AddActorForTest(1, "V")
	target := g.AddActorForTest(2, "T")
	// open area: viewer at x=-60, smoke at x=-50, target at x=-40
	viewer.Pos = V3(-60, -60, 0.1)
	target.Pos = V3(-40, -60, 0.1)
	viewer.Yaw = 0
	g.smokeAt(V3(-50, -60, 0.5), GREN_SMOKE_RADIUS)
	// viewer outside, target beyond the smoke -> blocked
	if !g.smokeBlocks(viewer.eyePos(), target.eyePos()) {
		t.Error("viewer outside could see through the smoke")
	}
	// viewer standing in the smoke -> can see out
	viewer.Pos = V3(-50, -60, 0.1)
	if g.smokeBlocks(viewer.eyePos(), target.eyePos()) {
		t.Error("viewer inside the smoke could not see out")
	}
	// target inside the smoke, viewer outside -> blocked
	viewer.Pos = V3(-60, -60, 0.1)
	target.Pos = V3(-50, -60, 0.1)
	if !g.smokeBlocks(viewer.eyePos(), target.eyePos()) {
		t.Error("viewer outside could see a target inside the smoke")
	}
}

// Grenades are limited ammo: start with 3, each throw uses one, and charges
// regenerate one at a time every GRENADE_REGEN seconds (capped at 3).
func TestGrenadeAmmo(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	g.SpawnAtForTest(p, g.World.Spawns[0])
	p.GrenadeType = GREN_FRAG
	if p.GrenadeAmmo != GRENADE_MAX || GRENADE_MAX != 3 {
		t.Fatalf("start ammo = %d, want 3", p.GrenadeAmmo)
	}
	dt := 1.0 / 60.0
	// throw all three immediately (clearing the short anti-spam delay)
	for i := 0; i < 3; i++ {
		p.GrenadeCD = 0
		g.fireGrenade(p)
	}
	if p.GrenadeAmmo != 0 {
		t.Fatalf("ammo after 3 throws = %d, want 0", p.GrenadeAmmo)
	}
	// a 4th throw does nothing
	g.Update(dt)
	g.fireGrenade(p)
	if p.GrenadeAmmo != 0 {
		t.Errorf("ammo went negative: %d", p.GrenadeAmmo)
	}
	// no charge before GRENADE_REGEN
	for i := 0; i < int(GRENADE_REGEN*60)-30; i++ {
		g.Update(dt)
	}
	if p.GrenadeAmmo != 0 {
		t.Errorf("charge regenerated early: %d", p.GrenadeAmmo)
	}
	// after the delay: one charge back
	for i := 0; i < 60; i++ {
		g.Update(dt)
	}
	if p.GrenadeAmmo != 1 {
		t.Errorf("ammo after regen = %d, want 1", p.GrenadeAmmo)
	}
	// capped at 3
	for i := 0; i < 60*int(GRENADE_REGEN)*4; i++ {
		g.Update(dt)
	}
	if p.GrenadeAmmo != GRENADE_MAX {
		t.Errorf("ammo capped = %d, want %d", p.GrenadeAmmo, GRENADE_MAX)
	}
}

// Dying refills grenade ammo to full.
func TestGrenadeAmmoRefillOnDeath(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	p := g.AddPlayerID(1, "P", -1)
	b := g.AddPlayerID(2, "B", -1)
	g.SpawnAtForTest(p, g.World.Spawns[0])
	g.SpawnAtForTest(b, g.World.Spawns[1])
	p.GrenadeAmmo = 0
	g.damage(p, 9999, b)
	p.Respawn = 0
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	if !p.Alive {
		t.Fatal("did not respawn")
	}
	if p.GrenadeAmmo != GRENADE_MAX {
		t.Errorf("ammo after respawn = %d, want %d", p.GrenadeAmmo, GRENADE_MAX)
	}
}

// Killing yourself costs a frag.
func TestSuicideCostsFrag(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(4)))
	p := g.AddPlayerID(1, "P", -1)
	g.SpawnAtForTest(p, g.World.Spawns[0])
	p.Frags = 3
	g.DrainEvents()
	g.damage(p, 9999, p) // own grenade
	if p.Frags != 2 {
		t.Errorf("self-kill frags = %d, want 2", p.Frags)
	}
	if p.Alive {
		t.Error("still alive")
	}
	// no negative-team score in TDM
	g2 := NewSoloGame(Config{Mode: MODE_TDM, Bots: 0, FragLim: 10}, rand.New(rand.NewSource(5)))
	q := g2.Player
	g2.SpawnAtForTest(q, g2.World.RedBase)
	q.Frags = 1
	g2.damage(q, 9999, q)
	if g2.Scores[0] != 0 || g2.Scores[1] != 0 {
		t.Errorf("suicide scored for a team: %v", g2.Scores)
	}
	if q.Frags != 0 {
		t.Errorf("tdm self-kill frags = %d, want 0", q.Frags)
	}
}
