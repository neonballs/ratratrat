package ratratrat

import (
	"math/rand"
	"testing"
)

// In class mode a new player must pick a class before spawning.
func TestClassModeMustPickBeforeSpawn(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, ClassMode: true}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1000, "P", -1)
	if p.Alive {
		t.Fatal("player spawned immediately in class mode")
	}
	if !p.MustPick || !p.HoldRespawn {
		t.Errorf("MustPick=%v HoldRespawn=%v, want both true", p.MustPick, p.HoldRespawn)
	}
	for i := 0; i < 120; i++ {
		g.Update(1.0 / 60.0)
	}
	if p.Alive {
		t.Fatal("player auto-respawned without picking a class")
	}
	g.PickClass(p, 1) // HEAVY
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	if !p.Alive {
		t.Fatal("player did not spawn after picking a class")
	}
	if p.Class != 1 || p.Weapon != W_MGUN || p.MaxHealth != 180 {
		t.Errorf("after pick: class=%d weapon=%d maxhp=%d", p.Class, p.Weapon, p.MaxHealth)
	}
}

// Switching class mode on mid-session forces every human to re-pick.
func TestRequireClassPickAll(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 2}, rand.New(rand.NewSource(2)))
	a := g.AddPlayerID(1000, "A", -1)
	b := g.AddPlayerID(1001, "B", -1)
	if !a.Alive || !b.Alive {
		t.Fatal("players should be alive before class mode")
	}
	g.ClassMode = true
	g.RequireClassPickAll()
	if a.Alive || b.Alive {
		t.Error("players should be dead waiting for a class pick")
	}
	if !a.MustPick || !b.MustPick {
		t.Error("MustPick not set")
	}
	// bots keep playing
	for _, bot := range g.Actors {
		if bot.IsBot && !bot.Alive {
			t.Error("bot was killed by RequireClassPickAll")
		}
	}
}
