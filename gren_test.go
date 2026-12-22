package ratratrat

import (
	"math/rand"
	"testing"
)

// Each grenade type must produce its own effect.
func TestGrenadeTypes(t *testing.T) {
	dt := 1.0 / 60.0
	// frag: bounces then explodes, no fire
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	p.GrenadeType = GREN_FRAG
	p.Pitch = -0.4
	g.fireGrenade(p)
	if len(g.Grenades) != 1 || g.Grenades[0].Kind != WK_FRAG {
		t.Fatalf("frag not thrown: %+v", g.Grenades)
	}
	for i := 0; i < 60*4 && len(g.Grenades) > 0; i++ {
		g.Update(dt)
	}
	if len(g.Fires) != 0 {
		t.Errorf("frag created fire: %d", len(g.Fires))
	}

	// sticky: sticks to a surface then explodes
	g2 := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p2 := g2.AddPlayerID(1, "P", -1)
	p2.GrenadeType = GREN_STICKY
	p2.Pitch = -0.5
	g2.fireGrenade(p2)
	stuck := false
	for i := 0; i < 60*4; i++ {
		g2.Update(dt)
		for _, gr := range g2.Grenades {
			if gr.Stuck {
				stuck = true
			}
		}
		if len(g2.Grenades) == 0 {
			break
		}
	}
	if !stuck {
		t.Error("sticky grenade never stuck")
	}

	// molotov: leaves a burning area
	g3 := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	p3 := g3.AddPlayerID(1, "P", -1)
	p3.GrenadeType = GREN_MOLOTOV
	p3.Pitch = -0.5
	g3.fireGrenade(p3)
	for i := 0; i < 60*4 && len(g3.Fires) == 0; i++ {
		g3.Update(dt)
	}
	if len(g3.Fires) == 0 {
		t.Fatal("molotov never left a fire area")
	}
	t.Logf("molotov fire radius=%.1f life=%.1f", g3.Fires[0].Radius, g3.Fires[0].Life)
}

// The server can force a grenade type; otherwise the player's choice wins.
func TestGrenadeTypeForced(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, GrenadeType: GREN_MOLOTOV}, rand.New(rand.NewSource(4)))
	p := g.AddPlayerID(1, "P", -1)
	if p.GrenadeType != GREN_MOLOTOV {
		t.Errorf("forced type not applied: %d", p.GrenadeType)
	}
	// player tries to change it -> ignored
	g.StepPlayer(p, Input{Weapon: -1, GrenadeType: GREN_FRAG}, 1.0/60.0)
	if p.GrenadeType != GREN_MOLOTOV {
		t.Errorf("player overrode the forced type: %d", p.GrenadeType)
	}
	// unforced: player choice applies
	g2 := NewGameWith(Config{Mode: MODE_DM, Bots: 0, GrenadeType: -1}, rand.New(rand.NewSource(5)))
	p2 := g2.AddPlayerID(1, "P", -1)
	g2.StepPlayer(p2, Input{Weapon: -1, GrenadeType: GREN_STICKY}, 1.0/60.0)
	if p2.GrenadeType != GREN_STICKY {
		t.Errorf("player choice not applied: %d", p2.GrenadeType)
	}
}

// A server custom loadout replaces the standard one.
func TestCustomLoadout(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 1, CustomLoadout: []int{W_KNIFE, W_ROCKET, W_AR}}, rand.New(rand.NewSource(6)))
	p := g.AddPlayerID(1, "P", -1)
	g.spawnAt(p, g.pickSpawn(p))
	if len(p.Loadout) != 3 || p.Loadout[1] != W_ROCKET || p.Loadout[2] != W_AR {
		t.Errorf("custom loadout not applied: %v", p.Loadout)
	}
	for _, a := range g.Actors {
		if a.IsBot && len(a.Loadout) != 3 {
			t.Errorf("bot loadout = %v, want the custom one", a.Loadout)
		}
	}
	// no custom loadout -> standard
	g2 := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(7)))
	p2 := g2.AddPlayerID(1, "P", -1)
	g2.spawnAt(p2, g2.pickSpawn(p2))
	if len(p2.Loadout) != len(StandardLoadout) {
		t.Errorf("standard loadout len = %d", len(p2.Loadout))
	}
}
