package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestEveryWeaponHasRecoil(t *testing.T) {
	for w := 0; w < rr.NUMW; w++ {
		if recoilKick[w] <= 0 {
			t.Errorf("weapon %d (%s) has no recoil", w, rr.Weapons[w].Name)
		}
	}
	if recoilKick[W_MGUN] < 0.015 {
		t.Errorf("MG recoil too small: %v", recoilKick[W_MGUN])
	}
	// firing the MG kicks the view up
	rng := rand.New(rand.NewSource(1))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0}, rng)
	p := g.Player
	p.Weapon = W_MGUN
	p.Pitch = 0
	before := p.Cool[W_MGUN]
	p.Cool[W_MGUN] = rr.Weapons[W_MGUN].CD
	applyRecoil(p, before)
	if p.Pitch <= 0 {
		t.Errorf("MG shot did not kick: %v", p.Pitch)
	}
	t.Logf("MG recoil per shot: %.3f rad (%.2f deg)", p.Pitch, p.Pitch*180/3.14159)
}
