package ratratrat

// ---- defuse classes and abilities ----
//
// SCOUT   fast, light rifle  — the rusher / rotator
// SNIPER  one-shot rail      — holds the long lane and calls out what it sees
// SUPPORT machine gun        — plants/defuses faster, heals teammates

// Ability tuning.
const (
	SupportHealRange = 7.0  // teammates inside this radius get healed
	SupportHealRate  = 7.0  // HP/s healed
	SupportObjSpeed  = 1.6  // plant / defuse speed multiplier for support
	SniperSpotRange  = 90.0 // how far a sniper can call out a target
)

// classList returns the class table in force for this game.
func (g *Game) classList() []ClassDef {
	if g.Mode == MODE_DEFUSE {
		return DefuseClasses
	}
	return Classes
}

// classForActor resolves the class def for an actor (nil if none).
func (g *Game) classForActor(a *Actor) *ClassDef {
	if a == nil || a.Class < 0 {
		return nil
	}
	cl := g.classList()
	if a.Class >= len(cl) {
		return nil
	}
	return &cl[a.Class]
}

// ClassPickable reports whether class index c is a legal pick for a team.
func (g *Game) ClassPickable(team, c int) bool {
	cl := g.classList()
	if c < 0 || c >= len(cl) {
		return false
	}
	if g.Mode == MODE_DEFUSE {
		return cl[c].Team == team
	}
	return cl[c].Team < 0 || cl[c].Team == team
}

// PickableClasses is the exported form of pickableClasses.
func (g *Game) PickableClasses(team int) []int { return g.pickableClasses(team) }

// ClassCount is the number of classes in force for this game.
func (g *Game) ClassCount() int { return len(g.classList()) }

// ClassDefAt returns the class def at an index (zero value if out of range).
func (g *Game) ClassDefAt(i int) ClassDef {
	cl := g.classList()
	if i < 0 || i >= len(cl) {
		return ClassDef{}
	}
	return cl[i]
}

// pickableClasses lists the class indices a team may choose.
func (g *Game) pickableClasses(team int) []int {
	var out []int
	for i := range g.classList() {
		if g.ClassPickable(team, i) {
			out = append(out, i)
		}
	}
	return out
}

// ---- class abilities (called from the sim) ----

// abilityOf returns the ability id of an actor's class.
func (g *Game) abilityOf(a *Actor) int {
	if c := g.classForActor(a); c != nil {
		return c.Ability
	}
	return ABIL_NONE
}

// plantSpeed is the plant rate multiplier for an actor.
func (g *Game) plantSpeed(a *Actor) float64 {
	if g.abilityOf(a) == ABIL_PLANT {
		return SupportObjSpeed
	}
	return 1
}

// defuseSpeed is the defuse rate multiplier for an actor.
func (g *Game) defuseSpeed(a *Actor) float64 {
	if g.abilityOf(a) == ABIL_DEFUSE {
		return SupportObjSpeed
	}
	return 1
}

// updateSupportHeal runs the support aura: teammates within range heal.
func (g *Game) updateSupportHeal(dt float64) {
	if g.Mode != MODE_DEFUSE {
		return
	}
	for _, a := range g.Actors {
		if !a.Alive || g.abilityOf(a) != ABIL_PLANT && g.abilityOf(a) != ABIL_DEFUSE {
			continue
		}
		ab := g.abilityOf(a)
		if ab != ABIL_PLANT && ab != ABIL_DEFUSE {
			continue
		}
		for _, o := range g.Actors {
			if o == a || !o.Alive || o.Team != a.Team {
				continue
			}
			if o.Health >= o.MaxHealth {
				continue
			}
			if dist2(o.Pos, a.Pos) > SupportHealRange*SupportHealRange {
				continue
			}
			o.RegenAcc += SupportHealRate * dt
			if o.RegenAcc >= 1 {
				o.Health++
				o.RegenAcc -= 1
				if o.Health > o.MaxHealth {
					o.Health = o.MaxHealth
				}
			}
		}
	}
}

// assignDefuseClasses gives every bot a team-legal class for the round.
// Each team is dealt a spread of roles: the class list is shuffled per team
// and handed out round-robin, so a full team always fields different classes
// instead of four copies of the same one.
func (g *Game) assignDefuseClasses() {
	for _, team := range []int{DEF_ATK, DEF_DEF} {
		picks := g.pickableClasses(team)
		if len(picks) == 0 {
			continue
		}
		deck := append([]int(nil), picks...)
		g.Rng.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
		n := 0
		for _, a := range g.Actors {
			if !a.IsBot || a.Team != team {
				continue
			}
			a.Class = deck[n%len(deck)]
			// the class owns health, speed and the gun: apply it now so the
			// bot really is the class its tag claims
			g.applyClass(a)
			a.Health = a.MaxHealth
			n++
		}
	}
}
