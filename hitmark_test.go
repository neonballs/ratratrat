package ratratrat

import (
	"math/rand"
	"testing"
)

// Any damage the local player deals (grenades included) emits a hitmark and
// bumps the combo counter.
func TestHitmarkOnGrenadeDamage(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.Player
	a := g.AddPlayerID(2, "A", -1)
	b := g.AddPlayerID(3, "B", -1)
	a.Pos = V3(-40, -60, 0.1)
	b.Pos = V3(-38, -60, 0.1)
	a.Health, b.Health = 500, 500
	g.DrainEvents()
	g.explodeAt(V3(-39, -60, 0.5), p, GREN_RADIUS, GREN_DAMAGE)
	hits := 0
	for _, e := range g.DrainEvents() {
		if e.Kind == "hitmark" {
			hits++
			if e.Actor != p.ID {
				t.Errorf("hitmark actor = %d, want %d", e.Actor, p.ID)
			}
		}
	}
	if hits != 2 {
		t.Errorf("hitmarks for a 2-target grenade = %d, want 2", hits)
	}
	if g.HitCombo != 2 {
		t.Errorf("HitCombo = %d, want 2", g.HitCombo)
	}
	if g.HitMark <= 0 {
		t.Error("HitMark not set by grenade damage")
	}
	// the combo expires after the window
	for i := 0; i < 60*3; i++ {
		g.Update(1.0 / 60.0)
	}
	if g.HitCombo != 0 {
		t.Errorf("HitCombo did not expire: %d", g.HitCombo)
	}
}

// Damage to yourself must not count as a hit.
func TestNoHitmarkOnSelfDamage(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p := g.Player
	p.Health = 500
	g.DrainEvents()
	g.damage(p, 50, p)
	for _, e := range g.DrainEvents() {
		if e.Kind == "hitmark" {
			t.Error("self-damage emitted a hitmark")
		}
	}
	if g.HitCombo != 0 {
		t.Errorf("self-damage bumped HitCombo: %d", g.HitCombo)
	}
}

// Other actors' damage must not count as the player's hit.
func TestNoHitmarkForBotDamage(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	p := g.Player
	b := g.AddBot(-1)
	v := g.AddPlayerID(3, "V", -1)
	g.SpawnAtForTest(p, g.World.Spawns[0])
	g.SpawnAtForTest(v, g.World.Spawns[1])
	v.Health = 500
	g.DrainEvents()
	g.damage(v, 30, b)
	for _, e := range g.DrainEvents() {
		if e.Kind == "hitmark" {
			t.Error("a bot's hit emitted the player's hitmark")
		}
	}
}
