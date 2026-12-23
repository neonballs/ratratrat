package ratratrat

import "math"

// ---- BOMB DEFUSE (MODE_DEFUSE) ----
//
// Two teams: team 0 = ATTACKERS (carry the bomb, plant it at site A or B),
// team 1 = DEFENDERS (stop the plant, or defuse it).
// Round-based: one life per round, no respawn until the round resets.
// First team to FragLim round wins takes the match.

const (
	DEF_ATK = 0
	DEF_DEF = 1
)

// Round phases.
const (
	DEF_FREEZE = iota // pre-round countdown, movement locked
	DEF_LIVE          // the round is running
	DEF_OVER          // round decided, short pause before the next round
)

// Bomb states.
const (
	BOMB_CARRIED = iota
	BOMB_DROPPED
	BOMB_PLANTED
	BOMB_DEFUSED
	BOMB_EXPLODED
)

// Tuning.
const (
	DefuseFreezeTime = 3.0   // seconds of freeze at round start
	DefuseRoundTime  = 100.0 // seconds to plant before the round is lost
	DefuseOverTime   = 4.0   // pause after a round is decided
	DefusePlantTime  = 3.0   // seconds holding USE in a site to plant
	DefuseFuseTime   = 35.0  // seconds from plant to detonation
	DefuseDefuseTime = 5.0   // seconds holding USE on the bomb to defuse
	DefuseSiteR      = 5.0   // bomb site radius (2D)
	DefuseBombPickup = 1.8   // walk-over pickup radius for a dropped bomb
	DefuseBombRadius = 16.0  // explosion radius
	DefuseBombDamage = 260   // explosion damage at the centre
)

// BombState is the live bomb.
type BombState struct {
	Pos      Vec3
	Vel      Vec3 // physics velocity while loose
	OnGround bool
	Site     int // -1 until planted, then 0 (A) or 1 (B)
	State    int // BOMB_*
	Fuse     float64
	Arm      float64 // 0..DefusePlantTime
	Defuse   float64 // 0..DefuseDefuseTime
	Carrier  int     // actor id holding it (0 = none)
	Defuser  int     // actor id defusing it (0 = none)
}

// Defuse bot roles.
const (
	DEFROLE_PLANTER = iota // attacker carrying the bomb
	DEFROLE_ESCORT         // attacker covering the plant
	DEFROLE_GUARD          // defender anchoring a site
	DEFROLE_SCOUT          // defender roaming to find the bomb
)

// DefuseState is the round state of a defuse game.
type DefuseState struct {
	Phase    int
	Round    int
	PhaseT   float64 // countdown for the freeze / over phase
	RoundT   float64 // countdown for the live round (until plant)
	Bomb     BombState
	RoundWin int // -1 undecided, DEF_ATK or DEF_DEF
	Sites    []Vec3
	SiteR    float64

	// ---- team intel ----
	// Known is the defenders' shared picture of the bomb. It starts false:
	// nobody on defence knows where the attackers are until one of them
	// actually sees the carrier (or the bomb goes off / gets planted).
	Known     bool
	KnownPos  Vec3
	KnownT    float64 // seconds since the intel was last confirmed
	KnownBy   int     // actor id that called it out
	KnownSite int     // site the callout points at, -1 if unknown

	// ---- contact callouts ----
	// A defender that sees ANY enemy calls out the site it is nearest to,
	// so the rest of the squad can shift over before the bomb is down.
	ContactSite int
	ContactPos  Vec3
	ContactT    float64

	// ---- attacker plan ----
	// AtkSite is the site the attackers are committing to this round.
	AtkSite  int
	AtkStage int // 0 = moving up, 1 = staged (escorts in position), 2 = planted
	StageT   float64
}

// DefuseSnap is the snapshot view of the defuse state.
type DefuseSnap struct {
	Active    bool
	Phase     int
	Round     int
	PhaseT    float64
	RoundT    float64
	BombPos   [3]float64
	BombVel   [3]float64
	BombSite  int
	BombState int
	Fuse      float64
	Arm       float64
	Defuse    float64
	Carrier   int
	Defuser   int
	RoundWin  int
	Sites     [][3]float64
	SiteR     float64
}

func newDefuseState(w *World) DefuseState {
	r := w.SiteR
	if r <= 0 {
		r = DefuseSiteR
	}
	return DefuseState{
		Phase:    DEF_FREEZE,
		Round:    0,
		PhaseT:   DefuseFreezeTime,
		RoundT:   DefuseRoundTime,
		Bomb:     BombState{State: BOMB_CARRIED, Site: -1},
		RoundWin: -1,
		Sites:    append([]Vec3(nil), w.BombSites...),
		SiteR:    r,
	}
}

// defuseSitePos returns the centre of bomb site i (0 = A, 1 = B, ...).
func (g *Game) defuseSitePos(i int) Vec3 {
	if i < 0 || i >= len(g.Def.Sites) {
		return Vec3{}
	}
	return g.Def.Sites[i]
}

// siteCount is how many bomb sites this map has.
func (g *Game) siteCount() int { return len(g.Def.Sites) }

// inBombSite reports whether p is inside a bomb site (2D distance) and which.
func (g *Game) inBombSite(p Vec3) (int, bool) {
	r := g.Def.SiteR
	if r <= 0 {
		r = DefuseSiteR
	}
	for i := range g.Def.Sites {
		s := g.Def.Sites[i]
		dx, dy := p.X-s.X, p.Y-s.Y
		if dx*dx+dy*dy <= r*r {
			return i, true
		}
	}
	return -1, false
}

// defuseAlive counts living actors on a team.
func (g *Game) defuseAlive(team int) int {
	n := 0
	for _, a := range g.Actors {
		if a.Alive && a.Team == team {
			n++
		}
	}
	return n
}

// defuseTeamOf returns the team of an actor id, or -1.
func (g *Game) defuseTeamOf(id int) int {
	if a := g.ActorByID(id); a != nil {
		return a.Team
	}
	return -1
}

// startDefuseRound resets everyone to their spawns and arms a new round.
func (g *Game) startDefuseRound() {
	d := &g.Def
	d.Round++
	d.Phase = DEF_FREEZE
	d.PhaseT = DefuseFreezeTime
	d.RoundT = DefuseRoundTime
	d.RoundWin = -1
	d.Bomb = BombState{State: BOMB_CARRIED, Site: -1}
	// new round: nobody knows anything yet
	g.Intel = [2]TeamIntel{}
	// fresh intel every round: the defenders start blind
	d.Known = false
	d.KnownT = 0
	d.KnownBy = 0
	d.KnownSite = -1
	d.KnownPos = Vec3{}
	n := len(d.Sites)
	if n < 1 {
		n = 1
	}
	d.ContactSite = -1
	d.ContactT = 0
	d.ContactPos = Vec3{}
	d.AtkSite = g.Rng.Intn(n)
	d.AtkStage = 0
	d.StageT = 0

	// revive and re-place every actor on their team's side
	for _, a := range g.Actors {
		if a.Team != DEF_ATK && a.Team != DEF_DEF {
			// unteamed actors are put on the attacking side so they play
			a.Team = DEF_ATK
		}
		g.spawnAt(a, g.pickSpawn(a))
		a.Alive = true
		a.Dead = false
		a.Use = false
	}
	// classes: bots pick a team-legal class at once; humans pick through
	// the overlay, and the freeze waits for them
	g.assignDefuseClasses()
	for _, a := range g.Actors {
		if !a.IsBot {
			a.MustPick = true
			a.Class = -1
			g.applyClass(a)
			a.Health = a.MaxHealth
		}
	}
	// pick the bomb carrier: a living attacker (prefer a bot so the human
	// attacker is free to push, but fall back to anyone alive)
	carrier := 0
	for _, a := range g.Actors {
		if a.Team == DEF_ATK && a.Alive && a.IsBot {
			carrier = a.ID
			break
		}
	}
	if carrier == 0 {
		for _, a := range g.Actors {
			if a.Team == DEF_ATK && a.Alive {
				carrier = a.ID
				break
			}
		}
	}
	d.Bomb.Carrier = carrier
	if c := g.ActorByID(carrier); c != nil {
		d.Bomb.Pos = c.Pos
	}
	g.setMsg("ROUND " + itoa(d.Round))
}

// defuseWin ends the current round for a team.
func (g *Game) defuseWin(team int, msg string) {
	d := &g.Def
	if d.Phase != DEF_LIVE {
		return
	}
	d.Phase = DEF_OVER
	d.PhaseT = DefuseOverTime
	d.RoundWin = team
	g.Scores[team]++
	g.ScoreFlash = 1.4
	g.ScoreTeam = team
	g.setMsg(msg)
	g.Feed = append(g.Feed, FeedMsg{Text: msg, Life: 4})
	if g.Scores[team] >= g.FragLim && g.FragLim > 0 {
		g.Over = true
		if team == DEF_ATK {
			g.Winner = "ATTACKERS WIN"
		} else {
			g.Winner = "DEFENDERS WIN"
		}
	}
}

// DefuseTeamFrags sums the frags of every actor on a team (exported for the HUD).
func (g *Game) DefuseTeamFrags(team int) int { return g.defuseTeamFrags(team) }

// defuseTeamFrags sums the frags of every actor on a team.
func (g *Game) defuseTeamFrags(team int) int {
	n := 0
	for _, a := range g.Actors {
		if a.Team == team {
			n += a.Frags
		}
	}
	return n
}

// defuseCheckFragWin ends the match the moment a team reaches the defuse
// frag target. Frags count across the whole match, not per round.
func (g *Game) defuseCheckFragWin() {
	if g.Over || g.DefFragLim <= 0 {
		return
	}
	for _, team := range []int{DEF_ATK, DEF_DEF} {
		if g.defuseTeamFrags(team) >= g.DefFragLim {
			g.Over = true
			if team == DEF_ATK {
				g.Winner = "ATTACKERS WIN"
			} else {
				g.Winner = "DEFENDERS WIN"
			}
			g.setMsg("FRAG LIMIT REACHED")
			return
		}
	}
}

// updateDefuse advances the round clock and the bomb.
func (g *Game) updateDefuse(dt float64) {
	d := &g.Def
	if d.Round == 0 {
		// wait until there are actors to place, then open round 1
		if len(g.Actors) == 0 {
			return
		}
		g.startDefuseRound()
		return
	}
	switch d.Phase {
	case DEF_FREEZE:
		// hold the countdown while a human is still picking a class
		if g.anyMustPick() {
			break
		}
		d.PhaseT -= dt
		if d.PhaseT <= 0 {
			d.Phase = DEF_LIVE
			d.RoundT = DefuseRoundTime
			g.setMsg("GO!")
		}
	case DEF_LIVE:
		g.updateDefuseIntel(dt)
		g.updateDefuseStage(dt)
		g.updateBomb(dt)
		if d.Phase == DEF_LIVE {
			g.defuseTickRoundTimer(dt)
			g.checkDefuseWin()
			g.defuseCheckFragWin()
		}
	case DEF_OVER:
		d.PhaseT -= dt
		if d.PhaseT <= 0 {
			g.startDefuseRound()
		}
	}
	g.updateSupportHeal(dt)
}

// anyMustPick reports whether a human still has to choose a class.
func (g *Game) anyMustPick() bool {
	for _, a := range g.Actors {
		if a.MustPick {
			return true
		}
	}
	return false
}

// updateDefuseIntel ages the defenders' intel and lets them call out the
// bomb when one of them actually has eyes on it. A defender only shares
// what it has seen itself: no wallhacks, no global knowledge.
func (g *Game) updateDefuseIntel(dt float64) {
	d := &g.Def
	if d.Known {
		d.KnownT += dt
	}
	// once planted, the bomb is obvious to everyone
	if d.Bomb.State == BOMB_PLANTED {
		if !d.Known || d.KnownSite != d.Bomb.Site {
			d.Known = true
			d.KnownPos = d.Bomb.Pos
			d.KnownSite = d.Bomb.Site
			d.KnownT = 0
		}
		return
	}
	if d.Bomb.State != BOMB_CARRIED && d.Bomb.State != BOMB_DROPPED {
		return
	}
	// a living defender that can see the carrier (or the loose bomb) calls
	// it out to the team
	if d.ContactSite >= 0 {
		d.ContactT += dt
		if d.ContactT > 7 {
			d.ContactSite = -1
		}
	}
	for _, a := range g.Actors {
		if !a.Alive || a.Team != DEF_DEF {
			continue
		}
		// any enemy in sight is a contact callout too
		for _, e := range g.Actors {
			if !e.Alive || e.Team != DEF_ATK {
				continue
			}
			if g.botCanSee(a, e) {
				if site, ok := g.nearestBombSite(e.Pos); ok {
					if d.ContactSite != site {
						d.ContactT = 0
					}
					d.ContactSite = site
					d.ContactPos = e.Pos
				}
				break
			}
		}
		var spot Vec3
		var seen bool
		if d.Bomb.State == BOMB_CARRIED {
			if c := g.ActorByID(d.Bomb.Carrier); c != nil && c.Alive && g.botCanSee(a, c) {
				spot, seen = c.Pos, true
			}
		} else if g.botCanSeePoint(a, d.Bomb.Pos) {
			spot, seen = d.Bomb.Pos, true
		}
		if !seen {
			continue
		}
		d.Known = true
		d.KnownPos = spot
		d.KnownT = 0
		d.KnownBy = a.ID
		if site, ok := g.inBombSite(spot); ok {
			d.KnownSite = site
		} else if s, ok := g.nearestBombSite(spot); ok {
			d.KnownSite = s
		}
		break
	}
}

// nearestBombSite returns the closer bomb site (within a sane radius).
func (g *Game) nearestBombSite(p Vec3) (int, bool) {
	const maxR = 70.0 * 70.0
	best, bd := -1, maxR
	for i := range g.Def.Sites {
		if d := dist2(p, g.Def.Sites[i]); d < bd {
			best, bd = i, d
		}
	}
	if best < 0 {
		return -1, false
	}
	return best, true
}

// botCanSeePoint reports whether a bot has line of sight to a point.
func (g *Game) botCanSeePoint(b *Actor, p Vec3) bool {
	eye := b.eyePos()
	d := p.Sub(eye)
	dist := d.Len()
	maxSight := Skills[g.Difficulty].SightRange
	if g.abilityOf(b) == ABIL_SPOT {
		maxSight = math.Max(maxSight, SniperSpotRange)
	}
	if dist < 0.01 || dist > maxSight {
		return false
	}
	d = d.Norm()
	if d.Dot(V3(math.Cos(b.Yaw)*math.Cos(b.Pitch), math.Sin(b.Yaw)*math.Cos(b.Pitch), math.Sin(b.Pitch))) < Skills[g.Difficulty].FOVCos {
		return false
	}
	if t, _, ok := g.World.rayWorld(eye, d, dist); ok && t < dist-0.1 {
		return false
	}
	return true
}

// checkDefuseWin tests the elimination win conditions.
func (g *Game) checkDefuseWin() {
	d := &g.Def
	b := &d.Bomb
	atk := g.defuseAlive(DEF_ATK)
	def := g.defuseAlive(DEF_DEF)
	if b.State == BOMB_PLANTED {
		if def == 0 {
			g.defuseWin(DEF_ATK, "DEFENDERS ELIMINATED")
		}
		return
	}
	if b.State == BOMB_DEFUSED || b.State == BOMB_EXPLODED {
		return
	}
	if atk == 0 {
		g.defuseWin(DEF_DEF, "ATTACKERS ELIMINATED")
		return
	}
	if def == 0 {
		g.defuseWin(DEF_ATK, "DEFENDERS ELIMINATED")
	}
}

// dropBomb releases the bomb from its carrier: it becomes a physical
// object that falls, bounces and rests on the floor. Any living actor —
// attacker or defender — can pick it back up by walking over it.
func (g *Game) dropBomb(a *Actor) {
	b := &g.Def.Bomb
	if b.State != BOMB_CARRIED || b.Carrier != a.ID {
		return
	}
	b.State = BOMB_DROPPED
	b.Carrier = 0
	b.Arm = 0
	b.Pos = a.Pos.Add(V3(0, 0, 0.4))
	// a small shove in the direction the carrier was facing
	b.Vel = V3(math.Cos(a.Yaw)*2.2, math.Sin(a.Yaw)*2.2, 1.6).Add(a.Vel.Mul(0.4))
	b.OnGround = false
	g.emit("bombdrop", b.Pos, a.ID)
	g.Feed = append(g.Feed, FeedMsg{Text: a.Name + " dropped the bomb", Life: 3})
}

// bombBlocked reports whether the bomb's body at p overlaps a solid box.
func (g *Game) bombBlocked(p Vec3) bool {
	const r = 0.22
	mn := V3(p.X-r, p.Y-r, p.Z+0.02)
	mx := V3(p.X+r, p.Y+r, p.Z+0.44)
	for i := range g.World.Boxes {
		b := &g.World.Boxes[i]
		if b.NoClip {
			continue
		}
		if overlapBox(mn, mx, *b) {
			return true
		}
	}
	return false
}

// updateBombPhysics integrates a loose bomb: gravity, bounce, friction.
func (g *Game) updateBombPhysics(dt float64) {
	b := &g.Def.Bomb
	if b.OnGround && math.Abs(b.Vel.X) < 0.05 && math.Abs(b.Vel.Y) < 0.05 {
		b.Vel = Vec3{}
		return
	}
	// horizontal step, blocked by walls
	step := V3(b.Vel.X*dt, b.Vel.Y*dt, 0)
	if step.X != 0 || step.Y != 0 {
		try := b.Pos.Add(step)
		if !g.bombBlocked(try) {
			b.Pos = try
		} else if !g.bombBlocked(V3(b.Pos.X+step.X, b.Pos.Y, b.Pos.Z)) {
			b.Pos.X += step.X
			b.Vel.Y = 0
		} else if !g.bombBlocked(V3(b.Pos.X, b.Pos.Y+step.Y, b.Pos.Z)) {
			b.Pos.Y += step.Y
			b.Vel.X = 0
		} else {
			b.Vel.X, b.Vel.Y = 0, 0
		}
	}
	// vertical
	b.Vel.Z -= GRAV * dt
	b.Pos.Z += b.Vel.Z * dt
	if floor, ok := groundAt(g.World, b.Pos.X, b.Pos.Y, b.Pos.Z+0.6); ok && b.Pos.Z <= floor {
		b.Pos.Z = floor
		if b.Vel.Z < -2.5 {
			b.Vel.Z = -b.Vel.Z * 0.32 // bounce
			b.Vel.X *= 0.6
			b.Vel.Y *= 0.6
		} else {
			b.Vel.Z = 0
			b.OnGround = true
			// ground friction
			b.Vel.X *= 0.80
			b.Vel.Y *= 0.80
			if math.Hypot(b.Vel.X, b.Vel.Y) < 0.4 {
				b.Vel.X, b.Vel.Y = 0, 0
			}
		}
	}
}

// updateBomb runs the bomb state machine: carry → drop/pickup → plant → fuse
// → defuse/explode.
func (g *Game) updateBomb(dt float64) {
	d := &g.Def
	b := &d.Bomb
	switch b.State {
	case BOMB_CARRIED:
		c := g.ActorByID(b.Carrier)
		if c == nil || !c.Alive {
			// carrier died: the bomb drops where they fell
			if c != nil {
				b.Pos = c.Pos
				g.dropBomb(c)
			} else {
				b.State = BOMB_DROPPED
				b.Carrier = 0
				b.Arm = 0
				g.emit("bombdrop", b.Pos, 0)
			}
			return
		}
		b.Pos = c.Pos
		if c.Team == DEF_DEF {
			// a defender holding the bomb: the first attacker to reach them
			// takes it back off them
			for _, a := range g.Actors {
				if !a.Alive || a.Team != DEF_ATK {
					continue
				}
				if dist2(a.Pos, c.Pos) <= DefuseBombPickup*DefuseBombPickup {
					b.Carrier = a.ID
					b.Pos = a.Pos
					b.Arm = 0
					g.setMsg(a.Name + " took the bomb back")
					g.emit("bombpickup", a.Pos, a.ID)
					return
				}
			}
			b.Arm = 0
			return
		}
		// only attackers can plant
		if c.Team == DEF_ATK {
			if site, ok := g.inBombSite(c.Pos); ok && c.Use {
				b.Arm += dt * g.plantSpeed(c)
				if b.Arm >= DefusePlantTime {
					b.State = BOMB_PLANTED
					b.Site = site
					b.Fuse = DefuseFuseTime
					b.Arm = 0
					b.Carrier = 0
					b.Pos = g.defuseSitePos(site)
					g.emit("planted", b.Pos, c.ID)
					g.setMsg("BOMB PLANTED AT SITE " + string(rune('A'+site)))
					g.Feed = append(g.Feed, FeedMsg{Text: c.Name + " planted the bomb", Life: 4})
				}
			} else {
				b.Arm = 0
			}
		} else {
			b.Arm = 0
		}
	case BOMB_DROPPED:
		g.updateBombPhysics(dt)
		// the closest living actor of either team picks it up
		var best *Actor
		bd := DefuseBombPickup * DefuseBombPickup
		for _, a := range g.Actors {
			if !a.Alive {
				continue
			}
			dd := dist2(a.Pos, b.Pos)
			if dd <= bd && (best == nil || dd < bd) {
				bd = dd
				best = a
			}
		}
		if best != nil {
			b.Carrier = best.ID
			b.State = BOMB_CARRIED
			b.Vel = Vec3{}
			b.OnGround = false
			b.Pos = best.Pos
			if best.Team == DEF_ATK {
				g.setMsg(best.Name + " has the bomb")
			} else {
				g.setMsg(best.Name + " (DEFENDER) grabbed the bomb")
			}
			g.Feed = append(g.Feed, FeedMsg{Text: best.Name + " picked up the bomb", Life: 3})
			g.emit("bombpickup", best.Pos, best.ID)
		}
	case BOMB_PLANTED:
		b.Fuse -= dt
		if b.Fuse <= 0 {
			b.Fuse = 0
			b.State = BOMB_EXPLODED
			g.detonateBomb()
			return
		}
		// a defender standing on the bomb with USE held defuses it
		var def *Actor
		for _, a := range g.Actors {
			if !a.Alive || a.Team != DEF_DEF || !a.Use {
				continue
			}
			if dist2(a.Pos, b.Pos) <= (d.SiteR+1)*(d.SiteR+1) {
				def = a
				break
			}
		}
		if def != nil {
			if b.Defuser != def.ID {
				b.Defuser = def.ID
				b.Defuse = 0
			}
			b.Defuse += dt * g.defuseSpeed(def)
			if b.Defuse >= DefuseDefuseTime {
				b.State = BOMB_DEFUSED
				b.Defuse = DefuseDefuseTime
				g.emit("defused", b.Pos, def.ID)
				g.defuseWin(DEF_DEF, def.Name+" DEFUSED THE BOMB")
			}
		} else {
			b.Defuse = 0
			b.Defuser = 0
		}
	}
}

// detonateBomb blows up the planted bomb and awards the round to the attackers.
func (g *Game) detonateBomb() {
	d := &g.Def
	b := &d.Bomb
	g.explodeAt(b.Pos, nil, DefuseBombRadius, DefuseBombDamage)
	g.addLight(b.Pos, 40, 3, 0.8, [3]byte{255, 190, 90})
	if d.Phase == DEF_LIVE {
		g.defuseWin(DEF_ATK, "BOMB DETONATED")
	}
}

// defuseTickRoundTimer is called from Update to tick the live round clock.
func (g *Game) defuseTickRoundTimer(dt float64) {
	d := &g.Def
	if d.Phase != DEF_LIVE {
		return
	}
	if d.Bomb.State == BOMB_CARRIED || d.Bomb.State == BOMB_DROPPED {
		d.RoundT -= dt
		if d.RoundT <= 0 {
			d.RoundT = 0
			g.defuseWin(DEF_DEF, "TIME EXPIRED")
		}
	}
}

// InBombSite is the exported bomb-site test (HUD / client use).
func (g *Game) InBombSite(p Vec3) (int, bool) { return g.inBombSite(p) }

// Dist2 is the squared 2D (XY) distance between two points.
func Dist2(a, b Vec3) float64 { return dist2(a, b) }

// dist2 is the squared 2D (XY) distance.
func dist2(a, b Vec3) float64 {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx + dy*dy
}

// itoa is a tiny int-to-string for round banners.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}

// defuseSnap builds the snapshot view of the defuse state.
func (g *Game) defuseSnap() DefuseSnap {
	d := &g.Def
	b := &d.Bomb
	return DefuseSnap{
		Active:    g.Mode == MODE_DEFUSE,
		Phase:     d.Phase,
		Round:     d.Round,
		PhaseT:    d.PhaseT,
		RoundT:    d.RoundT,
		BombPos:   [3]float64{b.Pos.X, b.Pos.Y, b.Pos.Z},
		BombVel:   [3]float64{b.Vel.X, b.Vel.Y, b.Vel.Z},
		BombSite:  b.Site,
		BombState: b.State,
		Fuse:      b.Fuse,
		Arm:       b.Arm,
		Defuse:    b.Defuse,
		Carrier:   b.Carrier,
		Defuser:   b.Defuser,
		RoundWin:  d.RoundWin,
		Sites:     siteList(d.Sites),
		SiteR:     d.SiteR,
	}
}

// siteList converts the site centres for the snapshot.
func siteList(sites []Vec3) [][3]float64 {
	out := make([][3]float64, len(sites))
	for i, s := range sites {
		out[i] = [3]float64{s.X, s.Y, s.Z}
	}
	return out
}

// DefuseArmFrac returns the plant progress 0..1 for the HUD.
func (d *DefuseState) PlantFrac() float64 {
	return clamp(d.Bomb.Arm/DefusePlantTime, 0, 1)
}

// DefuseFuseFrac returns the fuse remaining as 0..1.
func (d *DefuseState) FuseFrac() float64 {
	return clamp(d.Bomb.Fuse/DefuseFuseTime, 0, 1)
}

// DefuseDefuseFrac returns the defuse progress 0..1.
func (d *DefuseState) DefuseFrac() float64 {
	return clamp(d.Bomb.Defuse/DefuseDefuseTime, 0, 1)
}

// DefuseSiteAngle returns the yaw from a to a bomb site (for bot aiming).
func defuseAngleTo(from, to Vec3) float64 {
	return math.Atan2(to.Y-from.Y, to.X-from.X)
}
