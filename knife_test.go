package ratratrat

import (
	"math/rand"
	"testing"
)

func TestKnifeOneShotsAndGivesFeedback(t *testing.T) {
	if Weapons[W_KNIFE].Damage != 101 {
		t.Fatalf("knife damage = %d, want 101", Weapons[W_KNIFE].Damage)
	}
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(6)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddPlayerID(2, "B", -1)
	a.Pos = V3(-20, -20, 0.1)
	b.Pos = V3(-18.5, -20, 0.1)
	a.Yaw = 0
	a.Pitch = 0
	a.Weapon = W_KNIFE
	g.fireWeapon(a)
	if b.Alive {
		t.Errorf("knife did not one-shot a 100hp target (hp=%d)", b.Health)
	}
	ev := g.DrainEvents()
	sawSwing, sawHit := false, false
	for _, e := range ev {
		if e.Kind == "knife" {
			sawSwing = true
		}
		if e.Kind == "thwack" {
			sawHit = true
		}
	}
	if !sawSwing {
		t.Error("no knife swing event")
	}
	if !sawHit {
		t.Error("no melee hit event (thwack)")
	}
	if len(g.Parts) == 0 {
		t.Error("knife hit spawned no particles")
	}
	if len(g.Beams) == 0 {
		t.Error("knife hit drew no slash beam")
	}
	t.Logf("parts=%d beams=%d", len(g.Parts), len(g.Beams))
}

func TestKnifeMissStillSparks(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(7)))
	a := g.AddPlayerID(1, "A", -1)
	a.Pos = V3(-24, -30, 0.1)
	a.Yaw = 0
	a.Pitch = 0
	a.Weapon = W_KNIFE
	// swing at a nearby wall: wall is at x=-20 (room edge), 4 units away, out of melee range
	g.fireWeapon(a)
	if len(g.Parts) != 0 {
		t.Logf("miss spawned %d particles (wall out of range)", len(g.Parts))
	}
	// stand right next to the -X wall and face it
	a.Pos = V3(-97.2, -30, 0.1)
	a.Yaw = 3.14159
	a.Cool[W_KNIFE] = 0
	g.Parts = nil
	g.fireWeapon(a)
	if len(g.Parts) == 0 {
		t.Error("knife hitting a wall spawned no particles")
	}
}
