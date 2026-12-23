package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Slide spam must not build unbounded speed, and the cooldown must block
// rapid re-slides.
func TestSlideSpeedCappedAndCooldown(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(5)))
	a := g.AddPlayerID(1, "S", 0)
	g.spawnAt(a, g.pickSpawn(a))
	dt := 1.0 / 60.0

	maxSeen := 0.0
	slides := 0
	wasSliding := false
	for i := 0; i < 60*12; i++ { // 12 s of tapping slide every other tick
		in := Input{Weapon: -1, WishX: 1, Yaw: 0}
		in.Slide = i%2 == 0
		if a.Sliding && !wasSliding {
			slides++
		}
		wasSliding = a.Sliding
		g.StepPlayer(a, in, dt)
		g.Update(dt)
		if sp := math.Hypot(a.Vel.X, a.Vel.Y); sp > maxSeen {
			maxSeen = sp
		}
		if sp := math.Hypot(a.Vel.X, a.Vel.Y); sp > SLIDE_MAX_SPD+0.01 {
			t.Fatalf("tick %d: speed %.2f exceeds SLIDE_MAX_SPD %.2f", i, sp, SLIDE_MAX_SPD)
		}
	}
	if maxSeen > SLIDE_MAX_SPD+0.01 {
		t.Fatalf("peak speed %.2f > cap %.2f", maxSeen, SLIDE_MAX_SPD)
	}
	if slides == 0 {
		t.Fatal("no slides started at all")
	}
	// 12 s at one slide per 0.85 s cooldown can be at most ~15 slides; spamming
	// every other tick would have been 360.
	if slides > 20 {
		t.Fatalf("%d slides in 12 s — cooldown not limiting spam", slides)
	}
	t.Logf("peak speed %.2f m/s, %d slides in 12 s", maxSeen, slides)
}

// Falling below the map kills you: a death, no frag awarded, respawn queued.
func TestVoidKills(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(9)))
	a := g.AddPlayerID(1, "FALLER", 0)
	b := g.AddPlayerID(2, "OTHER", 0)
	_ = b
	g.spawnAt(a, g.pickSpawn(a))
	a.Pos.Z = g.World.VoidZ() - 1
	g.Update(1.0 / 60.0)
	if a.Alive {
		t.Fatal("actor below the void line is still alive")
	}
	if a.Deaths != 1 {
		t.Fatalf("deaths=%d, want 1", a.Deaths)
	}
	for _, o := range g.Actors {
		if o.Frags != 0 {
			t.Fatalf("void death awarded frags: %s has %d", o.Name, o.Frags)
		}
	}
	if a.Respawn <= 0 {
		t.Fatal("no respawn queued")
	}
}

// A flag carried into the void returns home instead of being dropped in
// unreachable space.
func TestVoidReturnsFlag(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_CTF, Bots: 0}, rand.New(rand.NewSource(13)))
	a := g.AddPlayerID(1, "THIEF", 1)
	g.spawnAt(a, g.pickSpawn(a))
	f := g.Flags[0] // red flag, carried by blue team player
	f.Carrier = a
	f.AtBase = false
	a.Carrying = 1
	f.Pos = a.Pos

	a.Pos.Z = g.World.VoidZ() - 1
	g.Update(1.0 / 60.0)

	if a.Alive {
		t.Fatal("carrier survived the void")
	}
	if !f.AtBase || f.Carrier != nil {
		t.Fatalf("flag not returned: AtBase=%v carrier=%v", f.AtBase, f.Carrier != nil)
	}
	if f.Pos.Dist(g.flagHome(0)) > 0.01 {
		t.Fatalf("flag at %v, want home %v", f.Pos, g.flagHome(0))
	}
	if a.Carrying != 0 {
		t.Fatalf("carrier still marked as carrying: %d", a.Carrying)
	}
}
