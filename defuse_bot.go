package ratratrat

import "math"

// ---- defuse bot AI ----
//
// Deliberately slow and positional rather than a rush.
//
// Attackers: one planter, the rest escorts. The squad commits to a site at
// the start of the round, walks up together, the escorts fan out onto
// spread hold positions covering the defender approaches, and only then
// does the planter step in and plant. After the plant they spread around
// the bomb and sit on it.
//
// Defenders: nobody knows where the bomb is. One defender roams the map
// looking for it; the rest anchor on a site and watch the lane. A defender
// that actually sees the carrier (or the loose bomb) calls it out, and only
// then does the rest of the squad rotate onto the callout.

// defuseStageRadius is how far from the site the attackers stage up.
const defuseStageRadius = 11.0

// defuseHoldSpot returns a spread-out position around centre that is on
// walkable ground (golden-angle ring, so a squad fans out instead of
// stacking on one point).
func (g *Game) defuseHoldSpot(b *Actor, centre Vec3, r float64) Vec3 {
	nav := g.navGrid()
	ang := float64(b.ID)*2.399963 + 0.7
	off := V3(math.Cos(ang)*r, math.Sin(ang)*r, 0)
	p := centre.Add(off)
	if nav == nil {
		return p
	}
	ix, iy := nav.navCell(p)
	if nx, ny, ok := nav.nearestWalk(ix, iy); ok {
		c := nav.center(nx, ny)
		return V3(c.X, c.Y, c.Z+0.05)
	}
	return centre
}

// defuseApproachPoint returns a point between the enemy spawn and the site
// that the defenders are most likely to come through.
func (g *Game) defuseApproachPoint(site Vec3, from Vec3) Vec3 {
	d := site.Sub(from)
	l := math.Hypot(d.X, d.Y)
	if l < 0.01 {
		return site
	}
	// close to the site: the squad stages on the approach, not in the middle
	return V3(from.X+d.X*(0.72), from.Y+d.Y*(0.72), site.Z)
}

// defuseAttackerPlan computes the squad's spread positions for the round.
// The planter gets the site; escorts get ring positions around the site on
// the defender-facing side, plus one watching the flank.
func (g *Game) defuseAttackerPlan(b *Actor) {
	d := &g.Def
	bomb := &d.Bomb
	site := g.defuseSitePos(d.AtkSite)

	if bomb.State == BOMB_PLANTED {
		b.AI.HasGoal = true
		b.AI.Goal = g.defuseHoldSpot(b, bomb.Pos, 4.2)
		b.AI.Camp = true
		b.AI.Hold = true
		b.AI.Role = DEFROLE_ESCORT
		return
	}

	// a defender is holding the bomb: everyone hunts them down for it
	if bomb.State == BOMB_CARRIED {
		if c := g.ActorByID(bomb.Carrier); c != nil && c.Team == DEF_DEF {
			b.AI.HasGoal = true
			b.AI.Goal = c.Pos
			b.AI.Camp = false
			b.AI.Hold = false
			b.AI.Role = DEFROLE_ESCORT
			return
		}
	}

	carrier := bomb.Carrier
	if bomb.State == BOMB_DROPPED {
		// the nearest attacker picks the bomb up; the rest keep covering
		best := math.Inf(1)
		fetcher := 0
		for _, a := range g.Actors {
			if a.Alive && a.Team == DEF_ATK {
				if dd := dist2(a.Pos, bomb.Pos); dd < best {
					best, fetcher = dd, a.ID
				}
			}
		}
		carrier = fetcher
	}

	if b.ID == carrier && bomb.State == BOMB_DROPPED {
		// fetch the loose bomb
		b.AI.Role = DEFROLE_PLANTER
		b.AI.HasGoal = true
		b.AI.Goal = bomb.Pos
		b.AI.Camp = false
		b.AI.Hold = false
		return
	}
	if b.ID == carrier && bomb.State == BOMB_CARRIED {
		b.AI.Role = DEFROLE_PLANTER
		b.AI.HasGoal = true
		b.AI.Hold = false
		// stage just short of the site until the escorts are set, then walk in
		if d.AtkStage == 0 {
			from := g.World.BluBase
			stage := g.defuseApproachPoint(site, from)
			if dist2(b.Pos, stage) > 3*3 {
				b.AI.Goal = stage
				b.AI.Camp = false
			} else {
				// on the staging point: wait for the squad
				b.AI.Goal = b.Pos
				b.AI.Camp = true
				b.AI.Hold = true
			}
		} else {
			b.AI.Goal = site
			b.AI.Camp = false
		}
		return
	}

	// escorts
	b.AI.Role = DEFROLE_ESCORT
	b.AI.HasGoal = true
	if d.AtkStage == 0 {
		// fan out around the staging point, on the site's defender-facing side
		from := g.World.BluBase
		stage := g.defuseApproachPoint(site, from)
		b.AI.Goal = g.defuseHoldSpot(b, stage, 5.5)
	} else {
		// spread around the site, covering the lanes in
		b.AI.Goal = g.defuseHoldSpot(b, site, 7.0)
	}
	b.AI.Camp = true
	b.AI.Hold = true
}

// defuseDefenderPlan assigns the defence: one scout roams for the bomb, the
// rest anchor on a site and watch the lane. Rotation only happens once the
// squad actually has intel.
func (g *Game) defuseDefenderPlan(b *Actor) {
	d := &g.Def
	bomb := &d.Bomb

	// who is the scout? the lowest-id living defender, so it is stable
	scoutID := 0
	for _, a := range g.Actors {
		if a.Alive && a.Team == DEF_DEF {
			if scoutID == 0 || a.ID < scoutID {
				scoutID = a.ID
			}
		}
	}
	b.AI.Scout = b.ID == scoutID
	b.AI.HasGoal = true

	// a defender who ended up holding the bomb runs for their own base
	if bomb.State == BOMB_CARRIED && bomb.Carrier == b.ID {
		b.AI.Goal = g.World.BluBase
		b.AI.Camp = false
		b.AI.Hold = false
		b.AI.Role = DEFROLE_GUARD
		return
	}

	if bomb.State == BOMB_PLANTED {
		b.AI.Goal = bomb.Pos
		b.AI.Camp = false
		b.AI.Hold = false
		b.AI.Role = DEFROLE_GUARD
		return
	}

	if d.Known {
		// we have a callout: rotate onto it
		b.AI.Role = DEFROLE_GUARD
		if b.AI.Scout {
			b.AI.Role = DEFROLE_SCOUT
		}
		target := d.KnownPos
		if d.KnownSite >= 0 {
			target = g.defuseSitePos(d.KnownSite)
		}
		// hold a ring around the callout, watching the attacker side
		b.AI.Goal = g.defuseHoldSpot(b, target, 5.0)
		b.AI.Camp = true
		b.AI.Hold = true
		return
	}

	// spread the guards across the sites: living defenders, in id order,
	// take the sites round-robin so every site has someone on it
	if n := g.siteCount(); n > 0 {
		idx := 0
		for _, a := range g.Actors {
			if a.Alive && a.Team == DEF_DEF && a.ID < b.ID {
				idx++
			}
		}
		b.AI.Site = idx % n
	}

	// no intel yet
	if b.AI.Scout {
		b.AI.Role = DEFROLE_SCOUT
		// patrol the middle of the map between the sites
		mid := Vec3{}
		for _, s := range d.Sites {
			mid = mid.Add(s)
		}
		if n := len(d.Sites); n > 0 {
			mid = mid.Mul(1 / float64(n))
		}
		b.AI.Goal = g.defuseHoldSpot(b, mid, 6.0)
		b.AI.Camp = false
		b.AI.Hold = false
		return
	}
	b.AI.Role = DEFROLE_GUARD
	site := g.defuseSitePos(b.AI.Site)
	// contact called at another site: shift toward it so the squad can
	// reinforce, without abandoning this site entirely
	if d.ContactSite >= 0 && d.ContactSite != b.AI.Site && d.ContactT < 7 {
		cs := g.defuseSitePos(d.ContactSite)
		mid := V3(site.X+(cs.X-site.X)*0.55, site.Y+(cs.Y-site.Y)*0.55, site.Z)
		b.AI.Goal = g.defuseHoldSpot(b, mid, 4.0)
	} else {
		b.AI.Goal = g.defuseHoldSpot(b, site, 3.4)
	}
	b.AI.Camp = true
	b.AI.Hold = true
}

// defuseBotThink decides the objective goal for a bot. Runs on the bot's
// think cadence (not every tick).
func (g *Game) defuseBotThink(b *Actor) {
	d := &g.Def
	b.AI.HasGoal = false
	b.AI.Camp = false
	b.AI.Hold = false
	b.AI.Scout = false
	if d.Phase != DEF_LIVE {
		return
	}
	if n := g.siteCount(); n > 0 {
		if b.AI.Site < 0 || b.AI.Site >= n {
			b.AI.Site = g.Rng.Intn(n)
		}
	}
	// each bot works its own side of a target so a squad fans out
	if b.ID%2 == 0 {
		b.AI.Flank = -1
	} else {
		b.AI.Flank = 1
	}
	// the direction enemies are expected to come from
	from := g.World.BluBase
	if b.Team == DEF_DEF {
		from = g.World.RedBase
	}
	b.AI.CampYaw = math.Atan2(from.Y-b.Pos.Y, from.X-b.Pos.X)

	if b.Team == DEF_ATK {
		g.defuseAttackerPlan(b)
		return
	}
	g.defuseDefenderPlan(b)
}

// updateDefuseStage advances the attacker staging clock: once every living
// escort is on its spread position (or the timer runs out) the planter may
// step in and plant.
func (g *Game) updateDefuseStage(dt float64) {
	d := &g.Def
	if d.Phase != DEF_LIVE || d.AtkStage != 0 {
		return
	}
	if d.Bomb.State != BOMB_CARRIED {
		return
	}
	d.StageT += dt
	escorts, ready := 0, 0
	for _, a := range g.Actors {
		if !a.Alive || a.Team != DEF_ATK || a.ID == d.Bomb.Carrier {
			continue
		}
		escorts++
		if a.AI.HasGoal && dist2(a.Pos, a.AI.Goal) <= 4*4 {
			ready++
		}
	}
	// all escorts in position, or the clock forces the push
	if escorts == 0 || ready == escorts || d.StageT >= 14 {
		d.AtkStage = 1
		d.StageT = 0
	}
}

// defuseBotUse sets the bot's USE key: planting with the bomb, or defusing a
// planted bomb. Called every tick.
func (g *Game) defuseBotUse(b *Actor, sees bool) {
	d := &g.Def
	b.Use = false
	if d.Phase != DEF_LIVE || !b.Alive {
		return
	}
	bomb := &d.Bomb
	if b.Team == DEF_ATK {
		if bomb.State == BOMB_CARRIED && bomb.Carrier == b.ID {
			if _, ok := g.inBombSite(b.Pos); ok {
				// plant: it is the objective, do it even under fire
				b.Use = true
			}
		}
		return
	}
	if bomb.State == BOMB_PLANTED {
		if dist2(b.Pos, bomb.Pos) <= d.SiteR*d.SiteR {
			// defuse when nobody is close enough to stop it, or when the
			// fuse is nearly out and there is no time left to clear the site
			threat := false
			for _, a := range g.Actors {
				if !a.Alive || a.Team == b.Team {
					continue
				}
				if dist2(a.Pos, b.Pos) < 16*16 && g.botCanSee(b, a) {
					threat = true
					break
				}
			}
			if !threat || bomb.Fuse < 9 {
				b.Use = true
			}
		}
	}
}

// botNextWaypoint advances the bot's nav path and returns the next point to
// walk toward. The path is recomputed when the goal moves or it times out.
func (g *Game) botNextWaypoint(b *Actor, dt float64) (Vec3, bool) {
	nav := g.navGrid()
	if nav == nil {
		return Vec3{}, false
	}
	b.AI.PathT -= dt
	if b.AI.PathT <= 0 || len(b.AI.Path) == 0 || b.AI.PathI >= len(b.AI.Path) ||
		b.AI.PathGoal.Dist(b.AI.Goal) > 4 {
		b.AI.Path = nav.Path(b.Pos, b.AI.Goal)
		b.AI.PathI = 0
		b.AI.PathGoal = b.AI.Goal
		b.AI.PathT = 1.0 + g.Rng.Float64()*0.8
	}
	for b.AI.PathI < len(b.AI.Path) && dist2(b.Pos, b.AI.Path[b.AI.PathI]) < 1.6*1.6 {
		b.AI.PathI++
	}
	if b.AI.PathI >= len(b.AI.Path) {
		return Vec3{}, false
	}
	return b.AI.Path[b.AI.PathI], true
}

// ---- conservative engagement ----
//
// Defuse bots do not brawl. A bot that sees an enemy works to its class's
// fighting distance and holds there: snipers keep 22+ units and never close,
// everyone else backs out if the target gets inside their preferred range.
// When several bots share a target they fan to different sides of it
// (triangulate) instead of lining up behind each other.

const (
	SniperStandoff  = 26.0 // a sniper will not let a target closer than this
	SniperTooClose  = 18.0 // closer than this and it backs away hard
	SniperTooFar    = 55.0 // further than this and it repositions
	DefuseBackoff   = 0.85 // multiplier on preferred range for backing off
	DefusePushLimit = 1.25 // how far past preferred range a bot will advance
)

// defuseEngageRange is how far a defuse bot will take a fight at. Beyond
// it the enemy is not a fight, it is a thing to keep moving past: the bot
// holds its route instead of stopping in the open to trade.
func (g *Game) defuseEngageRange(b *Actor) float64 {
	if g.abilityOf(b) == ABIL_SPOT {
		return SniperStandoff + 16 // snipers own the long lane
	}
	if c := g.classForActor(b); c != nil && c.PreferredRange > 0 {
		return c.PreferredRange * 1.5
	}
	return 20
}

// defuseEngageWish returns the movement wish for a defuse bot that has an
// enemy in view. drive is the direction it was heading (towards its goal).
func (g *Game) defuseEngageWish(b *Actor, tgt *Actor, edist, pref float64, right, drive Vec3, push bool) Vec3 {
	// a wounded bot breaks contact and falls back toward its hold position
	if b.AI.Retreat > 0 {
		away := b.Pos.Sub(tgt.Pos)
		if math.Hypot(away.X, away.Y) < 0.1 {
			away = V3(math.Cos(b.Yaw+2.2), math.Sin(b.Yaw+2.2), 0)
		}
		away = V3(away.X, away.Y, 0).Norm()
		return away.Add(right.Mul(b.AI.StrafeDir * 0.45)).Norm()
	}

	// an objective carrier keeps moving toward its goal unless the enemy is
	// right in its face; it still strafes so it is not a free target
	if push && edist > 6 {
		side := b.AI.Flank
		if side == 0 {
			side = 1
		}
		perp := V3(-drive.Y*side, drive.X*side, 0)
		if perp.Len() > 0.01 {
			perp = perp.Norm()
		}
		return drive.Mul(0.9).Add(perp.Mul(0.35)).Add(right.Mul(b.AI.StrafeDir * 0.2)).Norm()
	}

	sniper := g.abilityOf(b) == ABIL_SPOT
	standoff := pref
	if sniper {
		standoff = SniperStandoff
	}
	if standoff <= 0 {
		standoff = 14
	}

	// direction straight away from the target, and the lateral flank side
	away := b.Pos.Sub(tgt.Pos)
	away = V3(away.X, away.Y, 0)
	if away.Len() < 0.05 {
		away = V3(-drive.X, -drive.Y, 0)
	}
	away = away.Norm()

	// triangulate: work round to this bot's own side of the target so a
	// squad does not stack in one line of fire
	side := b.AI.Flank
	if side == 0 {
		side = 1
		if b.ID%2 == 0 {
			side = -1
		}
	}
	// perpendicular to the target direction, in this bot's flank direction
	perp := V3(-away.Y*side, away.X*side, 0).Norm()

	if sniper {
		switch {
		case edist < SniperTooClose:
			// too close for comfort: disengage, get distance back
			return away.Add(perp.Mul(0.55)).Norm()
		case edist < SniperStandoff:
			// slide back to the standoff range while keeping the angle
			return away.Mul(0.8).Add(perp.Mul(0.45)).Norm()
		case edist > SniperTooFar:
			// out of range: reposition along the flank rather than straight in
			return perp.Mul(0.8).Add(drive.Mul(0.35)).Norm()
		default:
			// in the pocket: hold still, strafe, keep the crosshair on
			return right.Mul(b.AI.StrafeDir * 0.35).Add(perp.Mul(0.15)).Norm()
		}
	}

	// non-snipers: fight from the class's preferred distance
	switch {
	case edist < standoff*DefuseBackoff:
		// inside the pocket: give ground, do not trade at knife range
		return away.Mul(0.9).Add(perp.Mul(0.4)).Norm()
	case edist > standoff*DefusePushLimit:
		// out of range: only close as far as the standoff, and do it on the
		// flank angle rather than head-on
		return drive.Mul(0.45).Add(perp.Mul(0.7)).Norm()
	default:
		// at range: plant the feet and strafe
		return right.Mul(b.AI.StrafeDir * 0.4).Add(perp.Mul(0.2)).Norm()
	}
}
