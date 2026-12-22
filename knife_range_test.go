package ratratrat

import (
	"math/rand"
	"testing"
)

func TestKnifeHasMoreRange(t *testing.T) {
	if MeleeRange < 3.5 {
		t.Fatalf("melee range = %v, want >= 3.5", MeleeRange)
	}
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(6)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddPlayerID(2, "B", -1)
	// place them 3.2 units apart (used to be out of the old 2.6 range)
	a.Pos = V3(-30, -20, 0.1)
	b.Pos = V3(-26.8, -20, 0.1)
	a.Yaw = 0
	a.Pitch = 0
	a.Weapon = W_KNIFE
	g.fireWeapon(a)
	if b.Alive {
		t.Errorf("knife at 3.2 units did not hit (hp=%d)", b.Health)
	}
	t.Logf("hit at 3.2 units, hp=%d", b.Health)

	// still misses well outside the range
	g2 := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(7)))
	c := g2.AddPlayerID(1, "C", -1)
	d := g2.AddPlayerID(2, "D", -1)
	c.Pos = V3(-30, -20, 0.1)
	d.Pos = V3(-24, -20, 0.1) // 6 units
	c.Yaw = 0
	c.Pitch = 0
	c.Weapon = W_KNIFE
	g2.fireWeapon(c)
	if d.Health < 100 {
		t.Errorf("knife hit at 6 units (out of range): hp=%d", d.Health)
	}
}

func TestKnifeSwingCone(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(8)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddPlayerID(2, "B", -1)
	a.Pos = V3(-30, -20, 0.1)
	b.Pos = V3(-27, -19.2, 0.1) // off to the side a little
	a.Yaw = 0
	a.Pitch = 0
	a.Weapon = W_KNIFE
	g.fireWeapon(a)
	if b.Health >= 100 {
		t.Errorf("swing cone missed a target slightly off-axis (hp=%d)", b.Health)
	}
}
