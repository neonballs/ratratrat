package ratratrat

import (
	"math/rand"
	"testing"
)

// A bot that gets shot at from a distance it cannot see should know roughly
// where the shot came from, and go find cover.
func TestBotInfersThreatAndTakesCover(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(7)))
	bot := g.AddBot(0)
	shooter := g.AddPlayer("SHOOTER", 1)
	// stand them apart in the open
	bot.Pos = V3(-40, -40, 0.1)
	shooter.Pos = V3(40, 40, 0.1)
	bot.Yaw, shooter.Yaw = 0, 0

	// the shooter hits the bot; the bot is facing away so it cannot see them
	bot.Yaw = 3.1
	g.damage(bot, 10, shooter)

	if bot.LastHitBy != shooter.ID {
		t.Fatalf("bot did not record who shot it (LastHitBy=%d want %d)", bot.LastHitBy, shooter.ID)
	}
	if bot.Pos.Dist(bot.LastHitPos) < 1 {
		t.Fatal("bot did not record where the shot came from")
	}
	// in a team mode the team now has a contact (DM has no teams)
	if bot.Team >= 0 {
		if p, ok := g.teamIntel(bot.Team); !ok || p.Dist(shooter.Pos) > 1 {
			t.Fatalf("team intel not shared: ok=%v pos=%v", ok, p)
		}
	}

	// let it think
	for i := 0; i < 30; i++ {
		g.Update(1.0 / 60.0)
	}
	if !bot.AI.HasThreat {
		t.Error("bot has no threat after being shot")
	}
	if !bot.AI.HasCover {
		t.Error("bot did not look for cover after being shot")
	} else {
		// the cover point must actually break the shooter's line of sight
		eye := bot.AI.CoverPos.Add(V3(0, 0, EYE))
		if g.spottedFrom(shooter.Pos.Add(V3(0, 0, EYE)), eye) {
			t.Errorf("cover point %v is still in the open", bot.AI.CoverPos)
		}
	}
}

// A short-range weapon does not charge a shooter standing in a long lane.
func TestBotDoesNotChargeLongRangeWithShortGun(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(9)))
	bot := g.AddBot(-1)
	bot.Weapon = W_SHOTGUN
	tgt := g.AddPlayer("TGT", -1)
	bot.Pos = V3(-40, -40, 0.1)
	tgt.Pos = V3(-12, -12, 0.1)

	dist := bot.Pos.Dist(tgt.Pos)
	if dist < 35 {
		t.Fatalf("test setup: distance %.1f too short", dist)
	}
	if !g.coverWanted(bot, tgt.Pos, dist, true) {
		t.Error("shotgun bot wants to stand and trade at long range")
	}
	// a sniper at the same distance is happy
	bot.Weapon = W_RAIL
	if g.coverWanted(bot, tgt.Pos, dist, true) {
		t.Error("rail bot refuses a long-range fight")
	}
}

// Class mode: the class owns the weapon, so the tag never lies about the gun.
func TestBotWeaponMatchesClass(t *testing.T) {
	for _, mode := range []int{MODE_DM, MODE_DEFUSE} {
		g := NewSoloGame(Config{Mode: mode, Map: "arena", Bots: 8, Difficulty: DIFF_NORMAL, FragLim: 8,
			ClassMode: mode == MODE_DM}, rand.New(rand.NewSource(13)))
		for i := 0; i < 600; i++ {
			if g.Player != nil && g.Player.MustPick {
				g.PickClass(g.Player, g.PickableClasses(g.Player.Team)[0])
			}
			g.Update(1.0 / 60.0)
		}
		checked := 0
		for _, a := range g.Actors {
			if !a.IsBot || a.Class < 0 {
				continue
			}
			c := g.ClassDefAt(a.Class)
			if c.Name == "" {
				continue
			}
			if a.Weapon != c.Weapon {
				t.Errorf("mode %d: bot %s is a %s (weapon %d) but holds weapon %d",
					mode, a.Name, c.Name, c.Weapon, a.Weapon)
			}
			checked++
		}
		if checked == 0 {
			t.Errorf("mode %d: no classed bots to check", mode)
		}
	}
}

// Heavy classes stay heavy: a heavy bot cannot out-bhop or out-dash a light one.
func TestHeavyClassStaysHeavy(t *testing.T) {
	heavy, light := &Actor{SpeedMult: 0.75}, &Actor{SpeedMult: 1.25}
	if heavy.weightOf() <= 0 {
		t.Errorf("heavy weight %.2f should be positive", heavy.weightOf())
	}
	if light.weightOf() >= 0 {
		t.Errorf("light weight %.2f should be negative", light.weightOf())
	}
	// weights scale the dash impulse and cooldown the same way the game does
	wH, wL := heavy.weightOf(), light.weightOf()
	impH, impL := 19*(1-0.7*wH), 19*(1-0.7*wL)
	cdH, cdL := 0.75*(1+1.1*wH), 0.75*(1+1.1*wL)
	if impH >= impL {
		t.Errorf("heavy dash impulse %.1f not below light %.1f", impH, impL)
	}
	if cdH <= cdL {
		t.Errorf("heavy dash cooldown %.2f not above light %.2f", cdH, cdL)
	}
}

// Every map has tunnels or arches for the bots to use.
func TestEveryMapHasCoverStructure(t *testing.T) {
	for _, mi := range Maps {
		w := mi.Make()
		roofs := 0
		for _, b := range w.Boxes {
			if b.Min.Z < 3.0 || b.Max.Z-b.Min.Z > 1.5 {
				continue
			}
			if b.Max.X-b.Min.X >= 14 || b.Max.Y-b.Min.Y >= 14 {
				roofs++
			}
		}
		if roofs == 0 {
			t.Errorf("%s: no tunnel roofs found", mi.Name)
		}
	}
}

// Heavy classes really do move heavy: with the same inputs (run, dash, hop)
// a heavy body travels less far than a light one.
func TestHeavyClassTravelsLess(t *testing.T) {
	run := func(speedMult float64) float64 {
		g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_NORMAL}, rand.New(rand.NewSource(1)))
		a := g.AddPlayer("T", -1)
		a.Pos = V3(-80, -80, 0.1)
		a.Yaw = 0
		a.SpeedMult = speedMult
		a.OnGround = true
		dt := 1.0 / 60.0
		start := a.Pos
		for i := 0; i < 240; i++ {
			in := Input{Weapon: -1, WishX: 1}
			if i%20 == 0 {
				in.Dash = true
			}
			if i%40 == 20 {
				in.Jump = true
			}
			g.StepPlayer(a, in, dt)
			g.Update(dt)
		}
		return a.Pos.Dist(start)
	}
	heavy := run(0.80)
	normal := run(1.0)
	light := run(1.35)
	if !(heavy < normal && normal < light) {
		t.Errorf("travel: heavy %.1f normal %.1f light %.1f (want heavy < normal < light)", heavy, normal, light)
	}
	t.Logf("travel in 4s: heavy %.1f  normal %.1f  light %.1f", heavy, normal, light)
}
