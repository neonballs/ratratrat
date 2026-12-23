package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// waitRail ticks the game until the rail cooldown expires.
func waitRail(g *Game, a *Actor) {
	for i := 0; i < 300 && a.Cool[W_RAIL] > 0; i++ {
		g.Update(1.0 / 60.0)
	}
}

// putTarget places a victim right in front of a shooter.
func railSetup(t *testing.T) (*Game, *Actor, *Actor) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddPlayerID(2, "B", -1)
	g.SpawnAtForTest(a, g.World.Spawns[0])
	a.Pos = V3(-40, -60, 0.1)
	a.Yaw = 0
	a.Pitch = 0
	a.Weapon = W_RAIL
	b.Pos = V3(-40+6, -60, 0.1)
	b.Health = 100000
	b.Alive = true
	return g, a, b
}

// A hit banks free shots: 1, 2, 3, then 4 max. A miss clears everything.
func TestRailStreakBanking(t *testing.T) {
	g, a, b := railSetup(t)
	_ = b

	// first shot (normal cooldown) -> hit -> 1 free shot
	g.fireWeapon(a)
	if a.RailStreak != 1 || a.RailFree != 1 {
		t.Fatalf("after 1st hit: streak=%d free=%d, want 1/1", a.RailStreak, a.RailFree)
	}
	if a.Cool[W_RAIL] != Weapons[W_RAIL].CD {
		t.Errorf("first shot cooldown = %v, want %v", a.Cool[W_RAIL], Weapons[W_RAIL].CD)
	}

	// after the first hit's cooldown expires the banked free shot fires
	waitRail(g, a)
	g.fireWeapon(a) // free shot, hits -> streak 2, free 2
	if a.RailStreak != 2 || a.RailFree != 2 {
		t.Fatalf("after 2nd hit: streak=%d free=%d, want 2/2", a.RailStreak, a.RailFree)
	}
	// two more free hits -> streak 4 (max)
	for i := 0; i < 2; i++ {
		waitRail(g, a)
		g.fireWeapon(a)
	}
	if a.RailStreak != 4 || a.RailFree != 4 {
		t.Fatalf("after 4 hits: streak=%d free=%d, want 4/4", a.RailStreak, a.RailFree)
	}
	// streak is capped at 4
	waitRail(g, a)
	g.fireWeapon(a)
	if a.RailStreak != RAIL_MAX_STREAK || a.RailFree != RAIL_MAX_STREAK {
		t.Errorf("streak not capped: %d/%d", a.RailStreak, a.RailFree)
	}

	// At max the streak is golden: a miss no longer resets it, it just uses
	// up one banked shot. Only when the bank reaches 0 does the streak end.
	b.Pos = V3(-40+6, -60+40, 0.1)
	a.Yaw = math.Pi // face away: guaranteed miss
	for i := 0; i < RAIL_MAX_STREAK; i++ {
		waitRail(g, a)
		g.fireWeapon(a)
		if i < RAIL_MAX_STREAK-1 {
			if a.RailStreak != RAIL_MAX_STREAK {
				t.Fatalf("golden streak lost on miss %d: streak=%d free=%d", i+1, a.RailStreak, a.RailFree)
			}
			if a.RailFree != RAIL_MAX_STREAK-1-i {
				t.Fatalf("bank after miss %d = %d, want %d", i+1, a.RailFree, RAIL_MAX_STREAK-1-i)
			}
		}
	}
	if a.RailStreak != 0 || a.RailFree != 0 {
		t.Errorf("golden state did not end when the bank ran out: streak=%d free=%d", a.RailStreak, a.RailFree)
	}

	// after the golden state ends, a fresh combo starts again: 1 hit -> 1 free
	a.Yaw = 0
	b.Pos = V3(-40+6, -60, 0.1)
	waitRail(g, a)
	g.fireWeapon(a)
	if a.RailStreak != 1 || a.RailFree != 1 {
		t.Errorf("fresh combo after golden: streak=%d free=%d, want 1/1", a.RailStreak, a.RailFree)
	}
	// and below max a miss resets again
	a.Yaw = math.Pi
	waitRail(g, a)
	g.fireWeapon(a)
	if a.RailStreak != 0 || a.RailFree != 0 {
		t.Errorf("miss below max did not reset: streak=%d free=%d", a.RailStreak, a.RailFree)
	}
}

// Free shots come back-to-back (tiny delay), not on the full 2 s cooldown.
func TestRailFreeShotFast(t *testing.T) {
	g, a, _ := railSetup(t)
	g.fireWeapon(a) // hit, banks 1 free
	waitRail(g, a)
	before := a.Cool[W_RAIL]
	g.fireWeapon(a) // free shot
	after := a.Cool[W_RAIL]
	if after >= Weapons[W_RAIL].CD {
		t.Errorf("free shot used the full cooldown: %v (was %v)", after, before)
	}
	if after > 0.2 {
		t.Errorf("free shot cooldown too long: %v", after)
	}
	t.Logf("free-shot cooldown = %v (full = %v)", after, Weapons[W_RAIL].CD)
}

// Respawn clears the streak.
func TestRailStreakResetOnRespawn(t *testing.T) {
	g, a, b := railSetup(t)
	g.fireWeapon(a)
	if a.RailStreak == 0 {
		t.Fatal("no streak")
	}
	g.damage(a, 99999, b)
	a.Respawn = 0
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	if a.RailStreak != 0 || a.RailFree != 0 {
		t.Errorf("streak survived respawn: %d/%d", a.RailStreak, a.RailFree)
	}
}
