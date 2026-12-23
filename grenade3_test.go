package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Flash: a clear line of sight blinds; a wall blocks it.
func TestFlashBlinds(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddPlayerID(2, "B", -1)
	a.Pos = V3(-40, -60, 0.1)
	b.Pos = V3(-40+6, -60, 0.1)
	g.flashAt(V3(-40, -60, 1.2), a, GREN_FLASH_RADIUS)
	if a.Blind <= 0 || b.Blind <= 0 {
		t.Errorf("flash did not blind: a=%.2f b=%.2f", a.Blind, b.Blind)
	}
	if a.Blind > GREN_FLASH_BLIND+0.01 {
		t.Errorf("blind exceeds max: %.2f", a.Blind)
	}
	// blinded bot cannot see a target 20 units away
	b.Blind = 2.0
	b.Pos = V3(-40, -60, 0.1)
	a.Pos = V3(-40+20, -60, 0.1)
	b.Yaw = 0
	if g.botCanSee(b, a) {
		t.Error("blinded bot still sees a distant target")
	}
	// but can see something right next to it
	a.Pos = V3(-40+2, -60, 0.1)
	if !g.botCanSee(b, a) {
		t.Error("blinded bot cannot see a target 2 units away")
	}
	// the flash is a pure area effect: a wall does not shield anyone inside
	// the (larger) radius
	g2 := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	c := g2.AddActorForTest(1, "C")
	c.Pos = V3(6, 0, 0.1) // 20 units away, behind the platform (z 0..5)
	g2.flashAt(V3(-14, 0, 1.2), nil, GREN_FLASH_RADIUS)
	if c.Blind <= 0 {
		t.Errorf("flash did not blind through the platform: blind=%.2f", c.Blind)
	}
	// but someone beyond the radius is unaffected
	c.Blind = 0
	c.Pos = V3(60, 0, 0.1)
	g2.flashAt(V3(-14, 0, 1.2), nil, GREN_FLASH_RADIUS)
	if c.Blind > 0 {
		t.Errorf("flash blinded someone out of range: %.2f", c.Blind)
	}
	if GREN_FLASH_RADIUS < 20 {
		t.Errorf("flash radius %v, want a bigger area", GREN_FLASH_RADIUS)
	}
}

// Smoke blocks line of sight.
func TestSmokeBlocksSight(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	a := g.AddPlayerID(1, "A", -1)
	b := g.AddActorForTest(2, "B")
	a.Pos = V3(-40, -60, 0.1)
	b.Pos = V3(-40+16, -60, 0.1)
	b.Yaw = math.Pi
	a.Yaw = 0
	if !g.botCanSee(b, a) {
		t.Fatal("bot should see a target in the open")
	}
	g.smokeAt(V3(-40+8, -60, 0.5), GREN_SMOKE_RADIUS)
	if g.botCanSee(b, a) {
		t.Error("bot can see through smoke")
	}
	// smoke expires
	for i := 0; i < 60*int(GREN_SMOKE_LIFE)+30; i++ {
		g.Update(1.0 / 60.0)
	}
	if len(g.Smokes) != 0 {
		t.Errorf("smoke never expired: %d", len(g.Smokes))
	}
	if !g.botCanSee(b, a) {
		t.Error("bot still blind after the smoke cleared")
	}
}

// Bots back away from an armed C4.
func TestBotsAvoidC4(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(4)))
	b := g.AddBot(-1)
	b.Pos = V3(-40, -60, 0.1)
	b.OnGround = true
	// plant an armed C4 right next to the bot
	g.Grenades = append(g.Grenades, &Grenade{
		Pos: V3(-40+3, -60, 0.1), Fuse: 1e9, Owner: nil, Kind: WK_STICKY,
		Radius: GREN_C4_RADIUS, Damage: 230, C4: true, Armed: true, Stuck: true,
	})
	startDist := b.Pos.Dist(g.Grenades[0].Pos)
	for i := 0; i < 60*2; i++ {
		g.Update(1.0 / 60.0)
	}
	endDist := b.Pos.Dist(g.Grenades[0].Pos)
	t.Logf("distance from C4: %.1f -> %.1f", startDist, endDist)
	if endDist <= startDist+1 {
		t.Error("bot did not move away from the armed C4")
	}
}

// A bot with C4 plants it and detonates it when a target is inside the blast.
func TestBotUsesC4(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_HARD}, rand.New(rand.NewSource(5)))
	p := g.AddPlayerID(1, "P", -1)
	b := g.AddBot(-1)
	b.Pos = V3(-40, -60, 0.1)
	p.Pos = V3(-40+14, -60, 0.1)
	b.GrenadeType = GREN_C4
	b.Weapon = W_SHOTGUN
	p.Health = 100000 // so the bot survives long enough to plant
	b.Yaw = math.Atan2(p.Pos.Y-b.Pos.Y, p.Pos.X-b.Pos.X)
	// let the bot think: it should eventually plant a C4
	planted := false
	detonated := false
	for i := 0; i < 60*30; i++ {
		g.Update(1.0 / 60.0)
		for _, gr := range g.Grenades {
			if gr.C4 && gr.Owner == b {
				planted = true
				if gr.Detonate || gr.Armed {
					// the bot detonates when the target is in range
				}
			}
		}
		if planted && len(g.Grenades) == 0 {
			detonated = true
			break
		}
		if p.Health <= 0 {
			detonated = true
			break
		}
	}
	t.Logf("planted=%v detonated=%v playerHP=%d", planted, detonated, p.Health)
	if !planted {
		t.Error("bot never planted a C4")
	}
	if !detonated {
		t.Error("bot never detonated its C4")
	}
}

// Smoke explodes on impact (not on a fuse) — throwing it at a wall spawns the
// cloud right at the wall.
func TestSmokeExplodesOnImpact(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(9)))
	p := g.AddPlayerID(1, "P", -1)
	g.SpawnAtForTest(p, g.World.Spawns[0])
	p.GrenadeType = GREN_SMOKE
	// aim at the nearby wall so it hits quickly
	p.Yaw = 0
	p.Pitch = 0
	// put the player near the -X wall (x=-100) facing it
	p.Pos = V3(-96, -30, 0.1)
	p.Yaw = 3.14159
	g.fireGrenade(p)
	if len(g.Grenades) != 1 {
		t.Fatal("smoke not thrown")
	}
	// it should explode on impact well before the fuse (1.3s)
	spawned := false
	for i := 0; i < 40; i++ { // 0.66 s
		g.Update(1.0 / 60.0)
		if len(g.Smokes) > 0 {
			spawned = true
			break
		}
	}
	if !spawned {
		t.Error("smoke did not explode on impact (waited for the fuse)")
	}
	if len(g.Smokes) > 0 && g.Smokes[0].Pos.X > -98.0 {
		t.Errorf("smoke cloud not at the impact point: %v", g.Smokes[0].Pos)
	}
}
