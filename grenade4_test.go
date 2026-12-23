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

// Flash and smoke have a longer cooldown than the other grenades.
func TestFlashSmokeCooldown(t *testing.T) {
	for _, gt := range []int{GREN_FLASH, GREN_SMOKE} {
		g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
		p := g.AddPlayerID(1, "P", -1)
		p.GrenadeType = gt
		g.fireGrenade(p)
		if p.GrenadeCD < 2.0 {
			t.Errorf("grenade type %d cooldown = %.2f, want >= 2.0", gt, p.GrenadeCD)
		}
	}
	// frag stays short
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	p := g.AddPlayerID(1, "P", -1)
	p.GrenadeType = GREN_FRAG
	g.fireGrenade(p)
	if p.GrenadeCD > 1.5 {
		t.Errorf("frag cooldown = %.2f, want short", p.GrenadeCD)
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
