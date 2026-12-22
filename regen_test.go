package ratratrat

import (
	"math/rand"
	"testing"
)

func TestRegenWaitsThenHeals(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-24, -24, 0.1)
	p.Health = 100
	g.damage(p, 60, nil)
	if p.Health != 40 {
		t.Fatalf("health after hit = %d, want 40", p.Health)
	}
	dt := 1.0 / 60.0
	// during the pause period, no regen
	for i := 0; i < int(RegenDelay*60)-5; i++ {
		g.Update(dt)
	}
	if p.Health != 40 {
		t.Errorf("healed during the pause: %d", p.Health)
	}
	// after the pause it climbs quickly
	for i := 0; i < 60; i++ {
		g.Update(dt)
	}
	if p.Health <= 40 {
		t.Errorf("did not regen after the pause: %d", p.Health)
	}
	t.Logf("health 1s after pause: %d", p.Health)
	// and reaches max but not beyond
	for i := 0; i < 300; i++ {
		g.Update(dt)
	}
	if p.Health != 100 {
		t.Errorf("health = %d, want 100 (max)", p.Health)
	}
}

func TestRegenPauseResetsOnHit(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-24, -24, 0.1)
	g.damage(p, 50, nil)
	dt := 1.0 / 60.0
	// wait almost the whole pause
	for i := 0; i < int(RegenDelay*60)-10; i++ {
		g.Update(dt)
	}
	g.damage(p, 10, nil)
	// after the new hit, it must wait the full pause again
	for i := 0; i < int(RegenDelay*60)-10; i++ {
		g.Update(dt)
	}
	if p.Health != 40 {
		t.Errorf("regen did not reset the pause on hit: hp=%d", p.Health)
	}
}

func TestRegenCanBeDisabled(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, NoRegen: true}, rand.New(rand.NewSource(3)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-24, -24, 0.1)
	g.damage(p, 60, nil)
	for i := 0; i < 600; i++ {
		g.Update(1.0 / 60.0)
	}
	if p.Health != 40 {
		t.Errorf("regen happened while disabled: hp=%d", p.Health)
	}
}

func TestRegenRespectsClassMaxHealth(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DM, Bots: 0, ClassMode: true}, rand.New(rand.NewSource(4)))
	p := g.Player
	g.PickClass(p, 1) // HEAVY: 180 max
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	p.Health = 100
	p.SinceHurt = 0
	for i := 0; i < 600; i++ {
		g.Update(1.0 / 60.0)
	}
	if p.Health != 180 {
		t.Errorf("heavy regen stopped at %d, want 180", p.Health)
	}
}
