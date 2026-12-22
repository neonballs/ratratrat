package ratratrat

import (
	"math/rand"
	"testing"
)

func TestFlashlightRequiresMode(t *testing.T) {
	// mode off: toggling must do nothing
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Flashlight: false}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	if p.Flashlight {
		t.Fatal("flashlight should start off")
	}
	g.StepPlayer(p, Input{Weapon: -1, Flashlight: true}, 1.0/60.0)
	if p.Flashlight {
		t.Error("flashlight toggled on while flashlight mode is off")
	}
	// mode on: toggles both ways
	g2 := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Flashlight: true}, rand.New(rand.NewSource(1)))
	p2 := g2.AddPlayerID(1, "P", -1)
	if !p2.Flashlight {
		t.Fatal("flashlight should start on in flashlight mode")
	}
	g2.StepPlayer(p2, Input{Weapon: -1, Flashlight: true}, 1.0/60.0)
	if p2.Flashlight {
		t.Error("flashlight did not toggle off in flashlight mode")
	}
	g2.StepPlayer(p2, Input{Weapon: -1, Flashlight: true}, 1.0/60.0)
	if !p2.Flashlight {
		t.Error("flashlight did not toggle back on")
	}
}
