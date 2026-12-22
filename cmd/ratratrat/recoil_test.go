package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestApplyRecoilKicksView(t *testing.T) {
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.Player
	p.Pitch = 0
	p.Weapon = W_RAIL
	before := p.Cool[p.Weapon]
	// simulate a shot: cooldown goes from 0 to full
	p.Cool[p.Weapon] = rr.Weapons[W_RAIL].CD
	applyRecoil(p, before)
	if p.Pitch <= 0 {
		t.Errorf("recoil did not kick the view up: pitch=%v", p.Pitch)
	}
	t.Logf("rail recoil pitch=%v", p.Pitch)

	// no shot (cooldown unchanged) -> no kick
	p.Pitch = 0
	applyRecoil(p, p.Cool[p.Weapon])
	if p.Pitch != 0 {
		t.Errorf("recoil applied without a shot: %v", p.Pitch)
	}
}
