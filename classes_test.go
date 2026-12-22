package ratratrat

import (
	"math/rand"
	"testing"
)

func TestStandardLoadout(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	g.spawnAt(p, g.pickSpawn(p))
	if len(p.Loadout) != 4 {
		t.Fatalf("standard loadout len = %d, want 4", len(p.Loadout))
	}
	want := []int{W_KNIFE, W_RAIL, W_SHOTGUN, W_MGUN}
	for i, w := range want {
		if p.Loadout[i] != w {
			t.Errorf("slot %d = %d, want %d", i, p.Loadout[i], w)
		}
	}
	if p.MaxHealth != 100 {
		t.Errorf("standard max health = %d", p.MaxHealth)
	}
	if p.SpeedMult != 1 {
		t.Errorf("standard speed mult = %v", p.SpeedMult)
	}
}

func TestClassModeLoadoutAndStats(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, ClassMode: true}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	g.PickClass(p, 1) // HEAVY
	if len(p.Loadout) != 2 {
		t.Fatalf("class loadout len = %d, want 2", len(p.Loadout))
	}
	if p.Loadout[0] != W_KNIFE || p.Loadout[1] != W_MGUN {
		t.Errorf("heavy loadout = %v", p.Loadout)
	}
	if p.MaxHealth != 180 {
		t.Errorf("heavy max health = %d, want 180", p.MaxHealth)
	}
	if p.SpeedMult != 0.75 {
		t.Errorf("heavy speed mult = %v", p.SpeedMult)
	}
	// RUNNER: fast, fragile
	g.PickClass(p, 0)
	if p.MaxHealth != 75 || p.SpeedMult != 1.25 {
		t.Errorf("runner stats: hp=%d speed=%v", p.MaxHealth, p.SpeedMult)
	}
}

func TestPickClassRespawnsDeadActor(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, ClassMode: true}, rand.New(rand.NewSource(3)))
	p := g.AddPlayerID(1, "P", -1)
	p.Alive = false
	p.Respawn = 5
	g.PickClass(p, 3) // ROCKETEER
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	if !p.Alive {
		t.Error("player did not respawn after picking a class")
	}
	if p.Weapon != W_ROCKET {
		t.Errorf("weapon after respawn = %d, want rocket", p.Weapon)
	}
	if p.Class != 3 {
		t.Errorf("class = %d, want 3", p.Class)
	}
}

func TestBotsGetClassesInClassMode(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 6, ClassMode: true}, rand.New(rand.NewSource(4)))
	seen := map[int]bool{}
	for _, a := range g.Actors {
		if !a.IsBot {
			continue
		}
		if a.Class < 0 {
			t.Errorf("bot %s has no class", a.Name)
		}
		seen[a.Class] = true
		if len(a.Loadout) != 2 || a.Loadout[0] != W_KNIFE {
			t.Errorf("bot loadout = %v", a.Loadout)
		}
	}
	if len(seen) < 2 {
		t.Logf("only %d distinct classes assigned", len(seen))
	}
}

func TestNewWeaponsFire(t *testing.T) {
	// rocket fires a projectile
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(5)))
	p := g.AddPlayerID(1, "P", -1)
	p.Weapon = W_ROCKET
	g.fireWeapon(p)
	if len(g.Grenades) != 1 || g.Grenades[0].Kind != WK_ROCKET {
		t.Fatalf("rocket not spawned: %+v", g.Grenades)
	}
	// let it fly and explode on a wall
	for i := 0; i < 120 && len(g.Grenades) > 0; i++ {
		g.Update(1.0 / 60.0)
	}
	if len(g.Grenades) != 0 {
		t.Error("rocket never exploded")
	}

	// knife is melee
	g2 := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(6)))
	a := g2.AddPlayerID(1, "A", -1)
	b := g2.AddPlayerID(2, "B", -1)
	a.Pos = V3(-20, -20, 0.1)
	b.Pos = V3(-18.5, -20, 0.1)
	a.Yaw = 0
	a.Pitch = 0
	a.Weapon = W_KNIFE
	g2.fireWeapon(a)
	if b.Health >= 100 {
		t.Errorf("knife did not hit adjacent target: hp=%d", b.Health)
	}

	// molotov leaves a fire area
	g3 := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(7)))
	c := g3.AddPlayerID(1, "C", -1)
	c.Weapon = W_MOLOTOV
	c.Pitch = -0.6
	g3.fireWeapon(c)
	for i := 0; i < 240 && len(g3.Fires) == 0; i++ {
		g3.Update(1.0 / 60.0)
	}
	if len(g3.Fires) == 0 {
		t.Error("molotov never left a fire area")
	}
}

// A dead actor with HoldRespawn set must not auto-respawn until released,
// which is how the online class picker waits for the player's choice.
func TestHoldRespawn(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DM, Bots: 0, ClassMode: true, Difficulty: 1, FragLim: 15}, rand.New(rand.NewSource(8)))
	p := g.Player
	g.PickClass(p, 0)
	g.damage(p, 9999, nil)
	p.HoldRespawn = true
	for i := 0; i < 60*5; i++ {
		g.Update(1.0 / 60.0)
	}
	if p.Alive {
		t.Fatal("player respawned while HoldRespawn was set")
	}
	// pick a new class and release the hold
	g.PickClass(p, 3)
	p.HoldRespawn = false
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	if !p.Alive {
		t.Fatal("player did not respawn after releasing the hold")
	}
	if p.Class != 3 || p.Weapon != W_ROCKET {
		t.Errorf("class after respawn: class=%d weapon=%d", p.Class, p.Weapon)
	}
}
