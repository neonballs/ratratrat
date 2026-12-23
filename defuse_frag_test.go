package ratratrat

import (
	"math/rand"
	"testing"
)

// Reaching the defuse frag target must end the match immediately, whoever
// the round is going to.
func TestDefuseFragLimitEndsMatch(t *testing.T) {
	for _, team := range []int{DEF_ATK, DEF_DEF} {
		g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 8,
			Difficulty: DIFF_NORMAL, FragLim: 8, Team: team}, rand.New(rand.NewSource(3)))
		if g.DefFragLim <= 0 {
			t.Fatalf("defuse frag limit not set (got %d)", g.DefFragLim)
		}
		// pick a class whenever the round prompts for one, and run into the
		// live round
		for i := 0; i < 600 && g.Def.Phase != DEF_LIVE; i++ {
			if g.Player.MustPick {
				g.PickClass(g.Player, g.PickableClasses(team)[0])
			}
			g.Update(1.0 / 60.0)
		}
		if g.Def.Phase != DEF_LIVE {
			t.Fatalf("round never went live (phase %d)", g.Def.Phase)
		}
		// hand the target team the frags to the limit
		for _, a := range g.Actors {
			if a.Team == team {
				a.Frags = g.DefFragLim - 1
				break
			}
		}
		if g.Over {
			t.Fatal("match ended before the target was reached")
		}
		// one more frag
		for _, a := range g.Actors {
			if a.Team == team {
				a.Frags++
				break
			}
		}
		g.Update(1.0 / 60.0)
		if !g.Over {
			t.Errorf("team %d at %d frags: match not over (limit %d)", team, g.defuseTeamFrags(team), g.DefFragLim)
			continue
		}
		want := "ATTACKERS WIN"
		if team == DEF_DEF {
			want = "DEFENDERS WIN"
		}
		if g.Winner != want {
			t.Errorf("team %d frag win: winner %q, want %q", team, g.Winner, want)
		}
	}
}

// Below the target nothing happens: frags alone don't end the match early.
func TestDefuseFragLimitNotReached(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 8,
		Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK}, rand.New(rand.NewSource(3)))
	for i := 0; i < 600 && g.Def.Phase != DEF_LIVE; i++ {
		if g.Player.MustPick {
			g.PickClass(g.Player, g.PickableClasses(DEF_ATK)[0])
		}
		g.Update(1.0 / 60.0)
	}
	for _, a := range g.Actors {
		if a.Team == DEF_ATK {
			a.Frags = g.DefFragLim - 1
			break
		}
	}
	g.Update(1.0 / 60.0)
	if g.Over {
		t.Errorf("match ended one frag short of the limit (%d/%d)", g.defuseTeamFrags(DEF_ATK), g.DefFragLim)
	}
}

// The defuse class set: four per side, with genuinely different stats.
func TestDefuseClassDisparities(t *testing.T) {
	atk := []ClassDef{}
	def := []ClassDef{}
	for _, c := range DefuseClasses {
		if c.Team == DEF_ATK {
			atk = append(atk, c)
		} else if c.Team == DEF_DEF {
			def = append(def, c)
		}
	}
	if len(atk) != DefuseClassSlots || len(def) != DefuseClassSlots {
		t.Fatalf("class counts atk=%d def=%d, want %d each", len(atk), len(def), DefuseClassSlots)
	}
	// health spread must be wide (tank at least double the scout)
	for _, side := range [][]ClassDef{atk, def} {
		lo, hi := 9.0, 0.0
		slo, shi := 9.0, 0.0
		names := map[string]bool{}
		for _, c := range side {
			if c.Health < lo {
				lo = c.Health
			}
			if c.Health > hi {
				hi = c.Health
			}
			if c.Speed < slo {
				slo = c.Speed
			}
			if c.Speed > shi {
				shi = c.Speed
			}
			if names[c.Name] {
				t.Errorf("duplicate class name %s on one side", c.Name)
			}
			names[c.Name] = true
		}
		if hi < lo*1.9 {
			t.Errorf("health spread too flat: %.2f..%.2f", lo, hi)
		}
		if shi < slo*1.5 {
			t.Errorf("speed spread too flat: %.2f..%.2f", slo, shi)
		}
	}
	// every class has a distinct (health, speed) pair
	for _, side := range [][]ClassDef{atk, def} {
		for i := 0; i < len(side); i++ {
			for j := i + 1; j < len(side); j++ {
				if side[i].Health == side[j].Health && side[i].Speed == side[j].Speed {
					t.Errorf("classes %s and %s have identical stats", side[i].Name, side[j].Name)
				}
			}
		}
	}
	// exactly one tank per side, and it is armoured
	for _, side := range [][]ClassDef{atk, def} {
		tanks := 0
		for _, c := range side {
			if c.Ability == ABIL_ARMOR {
				tanks++
				if c.Health < 1.2 {
					t.Errorf("%s is armoured but not tanky (%.2f)", c.Name, c.Health)
				}
			}
		}
		if tanks != 1 {
			t.Errorf("armoured classes on one side: %d, want 1", tanks)
		}
	}
}

// Armour really works: an armoured actor takes a third less damage and
// survives a 100-damage rail hit that kills an unarmoured one.
func TestDefuseArmorSoaksDamage(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 6,
		Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK}, rand.New(rand.NewSource(5)))
	// one attacker in the tank class, one in the scout class
	g.Update(1.0 / 60.0) // assigns bot classes
	armorIdx, noneIdx := -1, -1
	for i, c := range g.PickableClasses(DEF_ATK) {
		cd := g.ClassDefAt(c)
		if cd.Ability == ABIL_ARMOR {
			armorIdx = c
		} else if cd.Ability == ABIL_NONE && noneIdx < 0 {
			noneIdx = c
		}
		_ = i
	}
	if armorIdx < 0 || noneIdx < 0 {
		t.Fatal("attacker class set needs an armoured and an unarmoured class")
	}
	var tank, soft *Actor
	for _, a := range g.Actors {
		if a.Team != DEF_ATK || !a.IsBot {
			continue
		}
		if tank == nil {
			a.Class = armorIdx
			g.applyClass(a)
			tank = a
		} else if soft == nil {
			a.Class = noneIdx
			g.applyClass(a)
			soft = a
		}
	}
	if tank == nil || soft == nil {
		t.Fatal("need two attacker bots")
	}
	tank.Health, tank.MaxHealth = 100, 100
	soft.Health, soft.MaxHealth = 100, 100
	g.damage(tank, 100, nil)
	g.damage(soft, 100, nil)
	scale := ArmorScale
	want := int(100*scale + 0.5)
	if tank.Health != 100-want {
		t.Errorf("armoured took %d damage, want %d", 100-tank.Health, want)
	}
	if soft.Health != 0 {
		t.Errorf("unarmoured took %d damage, want 100", 100-soft.Health)
	}
	if !soft.Dead && soft.Alive {
		t.Errorf("unarmoured actor should be dead after a 100-damage hit")
	}
	if tank.Health <= 0 {
		t.Errorf("armoured actor died to a 100-damage hit")
	}
}

// Bots on one team are dealt different classes, not four copies of one.
func TestDefuseBotsDealtDistinctClasses(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 8,
		Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK}, rand.New(rand.NewSource(11)))
	g.Update(1.0 / 60.0)
	for _, team := range []int{DEF_ATK, DEF_DEF} {
		seen := map[int]int{}
		for _, a := range g.Actors {
			if a.IsBot && a.Team == team {
				seen[a.Class]++
			}
		}
		if len(seen) < 2 {
			t.Errorf("team %d bots all share class %v", team, seen)
		}
		for c, n := range seen {
			if n > 2 {
				t.Errorf("team %d: class %d dealt %d times", team, c, n)
			}
		}
	}
}
