package ratratrat

import (
	"math/rand"
	"testing"
)

// The double barrel must fire two quick shots then go on a long cooldown.
func TestDoubleBarrelBurst(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	p.Weapon = W_DBLBARREL
	dt := 1.0 / 60.0
	// trigger pull
	g.fireWeapon(p)
	if p.BurstLeft != 1 {
		t.Fatalf("after trigger pull BurstLeft = %d, want 1", p.BurstLeft)
	}
	if p.Cool[W_DBLBARREL] > 0.3 {
		t.Fatalf("first shot cooldown too long: %v", p.Cool[W_DBLBARREL])
	}
	// after the short delay the second shot fires
	shots := 1
	for i := 0; i < 30 && p.BurstLeft > 0; i++ {
		g.Update(dt)
		if p.BurstLeft == 0 {
			shots++
		}
	}
	if shots != 2 {
		t.Fatalf("burst fired %d shots, want 2", shots)
	}
	cd := p.Cool[W_DBLBARREL]
	t.Logf("after burst cooldown = %.2fs", cd)
	if cd < 1.0 {
		t.Errorf("recuperate cooldown too short: %v", cd)
	}
	// can't fire again during recuperation
	g.fireWeapon(p)
	if p.BurstLeft != 0 {
		t.Error("fired again during recuperation")
	}
	// and after the cooldown expires, it fires again
	for i := 0; i < 200; i++ {
		g.Update(dt)
	}
	g.fireWeapon(p)
	if p.BurstLeft != 1 {
		t.Error("did not fire again after recuperation")
	}
}
