package ratratrat

import "math"

// ---- bot cover, threat inference and team intel ----
//
// Three ideas, shared by every mode:
//
//   COVER    a bot under fire looks for a nearby spot where the shooter has no
//            line of sight to it, runs there, and peeks back out.
//   INTEL    being hit tells a bot roughly where the shot came from even when
//            it cannot see the shooter; that suspicion is also passed to its
//            team, so a squad reacts to one member taking fire.
//   MANNERS  a bot does not charge a shooter that is far outside the useful
//            range of its own weapon — it closes the gap using cover instead.

// TeamIntel is one team's latest shared contact: the last position an enemy
// was reported at, and when.
type TeamIntel struct {
	Pos   Vec3
	By    int     // actor ID that made the report
	T     float64 // game time of the report
	Valid bool
}

// IntelLife is how long a shared contact stays actionable.
const IntelLife = 8.0

// reportIntel publishes an enemy position to a team (bots only).
func (g *Game) reportIntel(team int, pos Vec3, by int) {
	if team < 0 || team > 1 {
		return
	}
	it := &g.Intel[team]
	it.Pos = pos
	it.By = by
	it.T = g.Time
	it.Valid = true
}

// teamIntel returns the team's current contact, if it is still fresh.
func (g *Game) teamIntel(team int) (Vec3, bool) {
	if team < 0 || team > 1 {
		return Vec3{}, false
	}
	it := g.Intel[team]
	if !it.Valid || g.Time-it.T > IntelLife {
		return Vec3{}, false
	}
	return it.Pos, true
}

// lastHitPos returns the position of whoever hurt a most recently, if recent.
func (a *Actor) lastHitPos(g *Game) (Vec3, bool) {
	if !a.LastHit || g.Time-a.LastHitT > 2.5 {
		return Vec3{}, false
	}
	return a.LastHitPos, true
}

// spottedFrom reports whether a body at (x, y) with eye height can be seen
// from the given eye position.
func (g *Game) spottedFrom(eye, at Vec3) bool {
	d := at.Sub(eye)
	l := d.Len()
	if l < 1e-3 {
		return true
	}
	_, _, hit := g.World.rayWorld(eye, d.Mul(1/l), l-0.15)
	if hit {
		return false
	}
	if g.smokeBlocks(eye, at) {
		return false
	}
	return true
}

// findCover looks for a nearby spot that breaks the threat's line of sight to
// b's body while still being somewhere b can stand. It returns the point and
// whether one was found. Preferring spots that are close, sideways-ish from
// the threat and reachable in a straight line.
func (g *Game) findCover(b *Actor, threat Vec3, maxR float64) (Vec3, bool) {
	w := g.World
	threatEye := threat.Add(V3(0, 0, EYE))
	// direction from the threat to the bot
	away := b.Pos.Sub(threat)
	if away.Len() < 0.01 {
		return Vec3{}, false
	}
	away = away.Norm()
	best := Vec3{}
	bestScore := 1e9
	radii := []float64{1.2, 2.0, 2.8, 3.6, 4.6, 5.8, 7.0, 8.5, 10.0}
	for _, r := range radii {
		if r > maxR {
			break
		}
		for k := 0; k < 16; k++ {
			ang := float64(k) * (2 * math.Pi / 16)
			// bias the ring away from the threat: skip points that sit
			// between the bot and the shooter
			dx := math.Cos(ang)
			dy := math.Sin(ang)
			if dx*away.X+dy*away.Y < -0.35 {
				continue
			}
			cx := b.Pos.X + dx*r
			cy := b.Pos.Y + dy*r
			fz, ok := groundAt(w, cx, cy, b.Pos.Z+1.2)
			if !ok {
				continue
			}
			if math.Abs(fz-b.Pos.Z) > 1.4 {
				continue
			}
			if !b.canFit(w, cx, cy, fz+0.05) {
				continue
			}
			eye := V3(cx, cy, fz+EYE)
			if g.spottedFrom(threatEye, eye) {
				continue
			}
			// also want to be able to see the threat's general direction
			// from cover (peeking), otherwise it is a hole, not cover
			score := r
			if !g.spottedFrom(eye, threatEye) {
				// cannot see back: still fine, but slightly worse
				score += 1.5
			}
			// must be reachable without walking through the shooter
			if b.canWalkTo(w, cx, cy, fz) == false {
				score += 2.0
			}
			if score < bestScore {
				bestScore = score
				best = V3(cx, cy, fz)
			}
		}
		if bestScore < 1e8 && bestScore < radii[0]+1 {
			break
		}
	}
	if bestScore >= 1e8 {
		return Vec3{}, false
	}
	return best, true
}

// canWalkTo is a cheap straight-line walkability test from the actor's
// current position to a candidate spot (ground level, no big drops).
func (a *Actor) canWalkTo(w *World, x, y, z float64) bool {
	const steps = 6
	px, py, pz := a.Pos.X, a.Pos.Y, a.Pos.Z
	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		cx := px + (x-px)*t
		cy := py + (y-py)*t
		fz, ok := groundAt(w, cx, cy, pz+1.0)
		if !ok {
			return false
		}
		if math.Abs(fz-pz) > 1.2 {
			return false
		}
		if !a.canFit(w, cx, cy, fz+0.05) {
			return false
		}
		pz = fz
	}
	return true
}

// coverWanted decides whether a bot should break for cover right now, given
// its current target and distance.
func (g *Game) coverWanted(b *Actor, threat Vec3, edist float64, sees bool) bool {
	mx := b.MaxHealth
	if mx < 1 {
		mx = 100
	}
	hp := float64(b.Health) / float64(mx)
	// defuse: a bomb carrier or someone mid-plant/defuse finishes the job
	// unless they are nearly dead — the round is worth more than the duel
	if g.Mode == MODE_DEFUSE && g.defuseOnTheClock(b) {
		return hp < 0.30
	}
	// shot by something we cannot see: break line of sight and look for it
	if b.LastHit && b.SinceHurt < 0.9 && !sees {
		return true
	}
	// taking hits in a real fight: duck out once it is hurting
	if b.LastHit && b.SinceHurt < 0.9 && hp < 0.65 {
		return true
	}
	// badly outgunned at this range: a short-range weapon should not stand
	// in the open trading shots with a rifle at 30 metres
	if sees && edist > 0 && edist > g.usefulRange(b)*1.35 {
		return true
	}
	// low health with a shooter still on us
	if sees && hp < 0.45 {
		return true
	}
	// under fire from a shooter we have lost sight of
	if !sees {
		if p, ok := b.lastHitPos(g); ok && b.Pos.Dist(p) < 60 {
			return true
		}
	}
	return false
}

// defuseOnTheClock reports whether b is the one holding the round up: the
// bomb carrier before a plant, or someone standing on the objective.
func (g *Game) defuseOnTheClock(b *Actor) bool {
	if g.Mode != MODE_DEFUSE {
		return false
	}
	d := &g.Def
	switch d.Bomb.State {
	case BOMB_CARRIED:
		if d.Bomb.Carrier == b.ID {
			return true
		}
	case BOMB_PLANTED:
		// the defender standing on the bomb, mid-defuse
		if d.Bomb.Defuse > 0 && b.Team == DEF_DEF {
			return true
		}
	}
	return false
}

// usefulRange is the distance a bot's weapon (or class) is good to.
func (g *Game) usefulRange(b *Actor) float64 {
	if g.ClassMode {
		if c := g.classForActor(b); c != nil && c.PreferredRange > 0 {
			return c.PreferredRange
		}
	}
	return weaponRange(b.Weapon)
}

// weaponRange is the effective fighting distance of a weapon.
func weaponRange(w int) float64 {
	switch w {
	case W_KNIFE, W_KNIVES:
		return 4
	case W_SHOTGUN, W_DBLBARREL:
		return 9
	case W_ROCKET:
		return 20
	case W_AR:
		return 18
	case W_MGUN:
		return 16
	case W_RAIL, W_BOW:
		return 34
	case W_MOLOTOV, W_STICKY:
		return 12
	}
	return 14
}

// peekTime is how long a bot stays tucked in before popping back out.
const peekTime = 1.6

// coverCooldown is how long a bot fights in the open before it may duck again.
const coverCooldown = 2.2

// updateCover runs once per bot think: refreshes the threat, decides whether
// to take cover, and picks a spot. It returns the threat position and whether
// one is known (seen, heard, or reported).
func (g *Game) updateCover(b *Actor, tgt *Actor, sees bool, edist float64) (Vec3, bool) {
	// --- where do we think the threat is? ---
	var threat Vec3
	have := false
	if sees && tgt != nil {
		threat = tgt.Pos
		have = true
	} else if p, ok := b.lastHitPos(g); ok {
		threat = p
		have = true
	} else if p, ok := g.teamIntel(b.Team); ok {
		threat = p
		have = true
	}
	b.AI.Threat = threat
	b.AI.HasThreat = have

	if !have {
		b.AI.CoverT = 0
		return Vec3{}, false
	}

	// refresh an existing cover point occasionally, and always when it stops
	// being cover (the threat moved around it)
	step := g.botThinkStep()
	if b.AI.CoverCD > 0 {
		b.AI.CoverCD -= step
	}
	if b.AI.CoverT > 0 {
		b.AI.CoverT -= step
		if b.AI.CoverT <= 0 {
			b.AI.HasCover = false
			// out of cover: fight for a moment before ducking again, so a
			// bot pinned under fire still gets to shoot, plant or push
			b.AI.CoverCD = coverCooldown
		} else if g.spottedFrom(threat.Add(V3(0, 0, EYE)), b.AI.CoverPos.Add(V3(0, 0, EYE))) {
			b.AI.HasCover = false
			b.AI.CoverT = 0
			b.AI.CoverCD = coverCooldown * 0.5
		}
	}

	if b.AI.HasCover && b.AI.CoverT > 0 {
		return threat, true
	}
	if b.AI.CoverCD > 0 || !g.coverWanted(b, threat, edist, sees) {
		return threat, true
	}
	if p, ok := g.findCover(b, threat, 11.0); ok {
		b.AI.CoverPos = p
		b.AI.HasCover = true
		b.AI.CoverT = peekTime
	} else {
		// no cover nearby: at least back off from the shooter
		away := b.Pos.Sub(threat)
		if away.Len() > 0.01 {
			b.AI.CoverPos = b.Pos.Add(away.Norm().Mul(4))
			b.AI.HasCover = true
			b.AI.CoverT = 0.7
		}
	}
	return threat, true
}

// botThinkStep is the nominal time between bot thinks, used to tick timers
// that live in the think loop.
func (g *Game) botThinkStep() float64 {
	sk := Skills[g.Difficulty]
	return (sk.ThinkMin + sk.ThinkMax) * 0.5
}
