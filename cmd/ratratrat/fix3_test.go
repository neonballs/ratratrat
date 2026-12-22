package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

// Changing weapon must not trigger recoil; only an actual shot does.
func TestWeaponSwitchNoRecoil(t *testing.T) {
	loadSettings()
	rng := rand.New(rand.NewSource(1))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0}, rng)
	p := g.Player
	// make the other weapon's cooldown high (as if recently fired)
	p.Weapon = W_SHOTGUN
	p.Cool[W_SHOTGUN] = 0.6
	p.Cool[W_RAIL] = 0
	p.Pitch = 0
	// switch to instagib without firing
	in := rr.Input{Weapon: W_RAIL, Yaw: 0, Pitch: 0}
	fired := g.StepPlayer(p, in, 1.0/60.0)
	if fired {
		t.Error("weapon switch reported a shot")
	}
	if p.Pitch != 0 {
		t.Errorf("weapon switch caused recoil: pitch=%v", p.Pitch)
	}
	// now actually fire (same sequence as updateOffline)
	in.Fire = true
	fired = g.StepPlayer(p, in, 1.0/60.0)
	if !fired {
		t.Error("firing did not report a shot")
	}
	if fired {
		applyRecoil(p)
	}
	if p.Pitch <= 0 {
		t.Errorf("firing gave no recoil: pitch=%v", p.Pitch)
	}
}
