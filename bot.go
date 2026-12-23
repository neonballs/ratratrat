package ratratrat

import "math"

// botCanSee reports whether b has line of sight to t (range + facing cone + LOS).
func (g *Game) botCanSee(b, t *Actor) bool {
	sk := Skills[g.Difficulty]
	// flash-blinded: can only make out something right next to them
	if b.Blind > 0.25 && b.Pos.Dist(t.Pos) > 4 {
		return false
	}
	o := b.eyePos()
	tp := t.eyePos()
	d := tp.Sub(o)
	dist := d.Len()
	// visibility range: fog and darkness cut it down, a lit flashlight
	// makes the target stand out and extends it
	sight := sk.SightRange
	// the sniper class sees further than anyone else
	if g.Mode == MODE_DEFUSE && g.abilityOf(b) == ABIL_SPOT {
		sight = math.Max(sight, SniperSpotRange)
	}
	if g.Fog > 0 {
		sight *= 1 - 0.72*g.Fog
	}
	if g.Darkness > 0 {
		sight *= 1 - 0.55*g.Darkness
	}
	if t.Flashlight {
		sight *= 1.7
	}
	if sight < 4 {
		sight = 4
	}
	if dist > sight {
		return false
	}
	if dist < 1e-4 {
		return true
	}
	dir := d.Mul(1 / dist)
	// horizontal field of view, but very close targets are always noticed
	if dist > 5 {
		hf := V3(math.Cos(b.Yaw), math.Sin(b.Yaw), 0)
		hd := V3(d.X, d.Y, 0)
		if hd.Len() > 0.01 && hf.Dot(hd.Norm()) < sk.FOVCos {
			return false
		}
	}
	tw, _, hit := g.World.rayWorld(o, dir, dist-0.15)
	if hit && tw < dist-0.15 {
		return false
	}
	// smoke blocks sight
	if g.smokeBlocks(o, tp) {
		return false
	}
	return true
}

// botValidTarget reports whether a can be a target of b in the current mode.
func (g *Game) botValidTarget(b, a *Actor) bool {
	if a == b || !a.Alive {
		return false
	}
	switch g.Mode {
	case MODE_WAVES:
		return !a.IsBot // rats hunt humans only
	case MODE_CTF, MODE_TDM, MODE_DEFUSE:
		return a.Team != b.Team
	}
	return true // deathmatch: everyone is fair game
}

// botThreat returns the position of a nearby hazard the bot should back away
// from (armed C4, a live grenade about to blow, or fire), or ok=false.
func (g *Game) botThreat(b *Actor) (Vec3, bool) {
	best := Vec3{}
	found := false
	bestD := 1e9
	for _, gr := range g.Grenades {
		var r float64
		var danger bool
		switch {
		case gr.C4 && gr.Armed:
			r = gr.Radius
			danger = true
		case gr.Fuse > 0 && gr.Fuse < 1.4 && (gr.Kind == WK_FRAG || gr.Kind == WK_STICKY):
			r = gr.Radius
			danger = true
		}
		if !danger {
			continue
		}
		d := b.Pos.Dist(gr.Pos)
		if d < r+2.5 && d < bestD {
			bestD = d
			best = gr.Pos
			found = true
		}
	}
	for _, f := range g.Fires {
		d := b.Pos.Dist(f.Pos)
		if d < f.Radius+2.0 && d < bestD {
			bestD = d
			best = f.Pos
			found = true
		}
	}
	return best, found
}

func (g *Game) updateBot(b *Actor, dt float64) {
	sk := Skills[g.Difficulty]
	if b.AI.Alert > 0 {
		b.AI.Alert -= dt
	}
	if b.AI.React > 0 {
		b.AI.React -= dt
		if b.AI.React < 0 {
			b.AI.React = 0
		}
	}
	b.AI.Think -= dt
	if b.AI.Think <= 0 {
		b.AI.Think = sk.ThinkMin + g.Rng.Float64()*(sk.ThinkMax-sk.ThinkMin)

		// --- perception: pick the nearest target we can actually see ---
		var best *Actor
		bd := 1e9
		for _, a := range g.Actors {
			if !g.botValidTarget(b, a) {
				continue
			}
			if !g.botCanSee(b, a) {
				continue
			}
			d := a.Pos.Dist(b.Pos)
			if d < bd {
				bd = d
				best = a
			}
		}
		if best != nil {
			if b.AI.Target != best.ID {
				b.AI.React = sk.Reaction * (0.8 + 0.4*g.Rng.Float64())
			}
			b.AI.Target = best.ID
			b.AI.Alert = 3.0
			b.AI.LastPos = best.Pos
			b.AI.WanderTime = 0 // interrupt wandering
		} else if b.AI.Alert <= 0 {
			b.AI.Target = 0
		}

		// --- situational stress + retreat decision ---
		b.AI.Stress = g.botStress(b)
		if b.AI.Retreat <= 0 {
			mx := b.MaxHealth
			if mx < 1 {
				mx = 100
			}
			hp := float64(b.Health) / float64(mx)
			// run away when badly hurt, or when overwhelmed in a crowd
			chance := 0.0
			if hp < 0.35 {
				chance = 0.55
			} else if hp < 0.6 {
				chance = 0.2
			}
			if b.AI.Stress > 0.65 {
				chance += 0.25
			}
			// harder bots are braver: they retreat less
			chance *= 1.0 - 0.25*float64(g.Difficulty)
			// defuse bots are far more willing to break contact
			if g.Mode == MODE_DEFUSE {
				chance *= 2.0
				if hp < 0.5 && b.AI.Alert > 0 {
					// hurt with an enemy still nearby: break contact now
					chance = 1
				}
			}
			if chance > 0 && g.Rng.Float64() < chance*sk.ThinkMin*4 {
				b.AI.Retreat = 1.4 + g.Rng.Float64()*1.8
			}
		}

		b.AI.StrafeTime -= sk.ThinkMin
		if b.AI.StrafeTime <= 0 {
			b.AI.StrafeTime = sk.StrafeMin + g.Rng.Float64()*(sk.StrafeMax-sk.StrafeMin)
			b.AI.StrafeDir = 1
			if g.Rng.Intn(2) == 0 {
				b.AI.StrafeDir = -1
			}
		}
		// --- CTF objective ---
		b.AI.HasGoal = false
		if g.Mode == MODE_CTF {
			ownBase := g.World.RedBase
			if b.Team == 1 {
				ownBase = g.World.BluBase
			}
			enemyFlag := g.Flags[1-b.Team] // the flag this team wants
			ownFlag := g.Flags[b.Team]
			switch {
			case ownFlag != nil && !ownFlag.AtBase && ownFlag.Carrier == nil:
				// our flag is lying on the ground: go touch it to return it
				// (even while carrying the enemy flag — you can't cap anyway)
				b.AI.HasGoal = true
				b.AI.Goal = ownFlag.Pos
			case b.Carrying != 0:
				// carrying the enemy flag: run it home
				b.AI.HasGoal = true
				b.AI.Goal = ownBase
			case ownFlag != nil && ownFlag.Carrier != nil:
				// they have our flag: chase the carrier down
				b.AI.HasGoal = true
				b.AI.Goal = ownFlag.Pos
			case enemyFlag != nil && enemyFlag.Carrier == nil:
				// go take their flag (at base or dropped)
				b.AI.HasGoal = true
				b.AI.Goal = enemyFlag.Pos
			}
		}

		// --- DEFUSE objective ---
		if g.Mode == MODE_DEFUSE {
			g.defuseBotThink(b)
		}

		// --- wander: pick a new waypoint when idle ---
		b.AI.WanderTime -= 0.2
		if b.AI.WanderTime <= 0 {
			b.AI.WanderTime = 2.5 + g.Rng.Float64()*3.0
			sp := g.World.Spawns[g.Rng.Intn(len(g.World.Spawns))]
			b.AI.Wander = sp.Add(V3((g.Rng.Float64()-0.5)*10, (g.Rng.Float64()-0.5)*10, 0))
		}
	}

	var tgt *Actor
	if b.AI.Target != 0 {
		if t := g.ActorByID(b.AI.Target); t != nil && t.Alive && g.botValidTarget(b, t) {
			tgt = t
		}
	}
	sees := tgt != nil && g.botCanSee(b, tgt)
	if sees {
		if !b.AI.SawLast {
			// target just came into view (or we lost it and found it again):
			// a human needs a moment to react before pulling the trigger
			b.AI.React = sk.Reaction * (0.8 + 0.4*g.Rng.Float64())
		}
		b.AI.LastPos = tgt.Pos
		b.AI.Alert = 3.0
	}
	b.AI.SawLast = sees

	// --- cover, threat inference and team intel (all modes) ---
	edistNow := 0.0
	if tgt != nil {
		edistNow = tgt.Pos.Dist(b.Pos)
	}
	if sees && tgt != nil {
		g.reportIntel(b.Team, tgt.Pos, b.ID)
	}
	threat, haveThreat := g.updateCover(b, tgt, sees, edistNow)
	_ = threat
	// pinned: heading for cover, not for the objective or the fight
	takingCover := haveThreat && b.AI.HasCover && b.AI.CoverT > 0 &&
		b.Pos.Dist(b.AI.CoverPos) > 0.8
	// torch discipline: bots light up while idle or when they have eyes on
	// someone, and switch the torch off while stalking (regrouping) so
	// they are harder to spot
	if g.Flashlight {
		want := sees || b.AI.Alert <= 0
		if b.Flashlight != want {
			b.Flashlight = want
			g.emit("flashlight", b.Pos, b.ID)
		}
	}

	// decide where to move / look
	var to Vec3
	var driveOverride Vec3
	dist := 0.0
	chasing := false
	goalChase := false
	if takingCover {
		// get behind something that breaks the shooter's line of sight; the
		// objective can wait a second, the alternative is dying in the open
		to = b.AI.CoverPos.Sub(b.Pos)
		dist = math.Hypot(to.X, to.Y)
		if dist <= 0.8 {
			// tucked in: stay put until it is time to peek back out
			to = Vec3{}
			dist = 1e-3
		}
		chasing = true
		driveOverride = to
	} else if b.AI.Retreat > 0 && !b.AI.HasGoal {
		// running away: move away from the enemy (or the last known spot)
		from := b.AI.LastPos
		if tgt != nil {
			from = tgt.Pos
		}
		away := b.Pos.Sub(from)
		if math.Hypot(away.X, away.Y) < 0.1 {
			away = V3(math.Cos(b.Yaw+2.2), math.Sin(b.Yaw+2.2), 0)
		}
		to = b.Pos.Add(away)
		dist = math.Hypot(away.X, away.Y)
		chasing = true
	} else if b.AI.HasGoal {
		if g.Mode == MODE_DEFUSE {
			// follow the nav path around the street blocks
			if wp, has := g.botNextWaypoint(b, dt); has {
				to = wp.Sub(b.Pos)
			} else {
				to = b.AI.Goal.Sub(b.Pos)
			}
			dist = math.Hypot(b.AI.Goal.X-b.Pos.X, b.AI.Goal.Y-b.Pos.Y)
			chasing = true
			// walk toward the waypoint, not toward whatever we are looking at
			if to.Len() > 0.01 {
				driveOverride = to
			}
			if b.AI.Camp && dist < 3.0 && (!sees || dist < 1.2) {
				// holding a corner: stop and watch the approach
				chasing = false
				to = b.AI.Goal.Sub(b.Pos)
			}
		} else {
			to = b.AI.Goal.Sub(b.Pos)
			dist = math.Hypot(to.X, to.Y)
			chasing = true
		}
		goalChase = true
	} else if sees && tgt != nil {
		to = tgt.Pos.Sub(b.Pos)
		dist = math.Hypot(to.X, to.Y)
		chasing = true
	} else if b.AI.Alert > 0 && tgt != nil {
		to = b.AI.LastPos.Sub(b.Pos)
		dist = math.Hypot(to.X, to.Y)
		chasing = dist > 3
	} else {
		to = b.AI.Wander.Sub(b.Pos)
		dist = math.Hypot(to.X, to.Y)
		chasing = dist > 2
	}
	if dist < 1e-3 {
		dist = 1e-3
	}
	// distance to the visible enemy (0 when none) for combat decisions
	edist := 0.0
	if sees && tgt != nil {
		edist = math.Hypot(tgt.Pos.X-b.Pos.X, tgt.Pos.Y-b.Pos.Y)
	}
	// where to look: at the enemy if we see one, else where we are going
	look := to
	if sees && tgt != nil {
		look = tgt.Pos.Sub(b.Pos)
	} else if b.AI.HasCover && b.AI.CoverT > 0 && b.AI.HasThreat {
		// hiding from a shooter we cannot see: watch the angle they shot from
		look = b.AI.Threat.Sub(b.Pos)
	} else if g.Mode == MODE_DEFUSE && b.AI.Camp {
		// holding an angle: watch the way they will come
		look = V3(math.Cos(b.AI.CampYaw), math.Sin(b.AI.CampYaw), 0)
	}
	if math.Hypot(look.X, look.Y) < 1e-3 {
		look = to
	}
	wantYaw := math.Atan2(look.Y, look.X)
	dy := wantYaw - b.Yaw
	for dy > math.Pi {
		dy -= 2 * math.Pi
	}
	for dy < -math.Pi {
		dy += 2 * math.Pi
	}
	b.Yaw += clamp(dy, -sk.TurnSpeed*dt, sk.TurnSpeed*dt)
	aimPitch := 0.0
	if sees && tgt != nil {
		aimPitch = math.Atan2(tgt.eyePos().Z-b.eyePos().Z, math.Hypot(look.X, look.Y))
	}
	b.Pitch += clamp(aimPitch-b.Pitch, -sk.TurnSpeed*dt, sk.TurnSpeed*dt)

	fwd := V3(math.Cos(b.Yaw), math.Sin(b.Yaw), 0)
	// defuse bots steer by the nav waypoint even while their head is turned
	// toward an enemy; everything else walks where it looks.
	drive := fwd
	if driveOverride.Len() > 0.01 {
		drive = driveOverride.Norm()
	}
	right := V3(math.Sin(b.Yaw), -math.Cos(b.Yaw), 0)
	// preferred fighting distance from the class (default 14)
	pref := 14.0
	if g.ClassMode {
		if c := g.classForActor(b); c != nil {
			pref = c.PreferredRange
		}
	}
	if b.AI.Retreat > 0 {
		b.AI.Retreat -= dt
	}
	var wish Vec3
	if chasing {
		wish = drive.Mul(1)
		if g.Mode == MODE_DEFUSE && sees && tgt != nil && edist <= g.defuseEngageRange(b) {
			// very conservative: back off to the class's fighting distance,
			// slide sideways so the squad covers different angles, and never
			// push into a fight we did not pick
			// the planter and a defuser on the bomb must still get there:
			// they hold ground only when the enemy is right on top of them
			push := b.AI.Role == DEFROLE_PLANTER ||
				(g.Def.Bomb.State == BOMB_PLANTED && b.Team == DEF_DEF) ||
				(g.Def.Bomb.State == BOMB_CARRIED && b.Team == DEF_ATK &&
					g.Def.Bomb.Carrier != b.ID && g.Def.AtkStage >= 1)
			wish = g.defuseEngageWish(b, tgt, edist, pref, right, drive, push)
		} else if b.AI.Retreat > 0 {
			// flee: keep sprinting away and weave, no stopping to duel
			wish = drive.Mul(1).Add(right.Mul(b.AI.StrafeDir * 0.5))
		} else if sees && tgt != nil && edist < pref {
			if goalChase {
				// keep running for the objective, weave a little while shooting
				wish = drive.Mul(0.85).Add(right.Mul(b.AI.StrafeDir * 0.5))
			} else if edist > pref*0.6 {
				wish = drive.Mul(0.1).Add(right.Mul(b.AI.StrafeDir))
			} else {
				wish = drive.Mul(-0.5).Add(right.Mul(b.AI.StrafeDir))
			}
		}
	}
	if wish.Len() > 0.01 {
		wish = wish.Norm()
	}
	if g.Mode == MODE_DEFUSE {
		g.defuseBotUse(b, sees)
	}
	// --- movement abilities: jump, dash, orb, grenade ---
	b.AI.JumpTimer -= dt
	jump := false
	// run away from a live hazard (armed C4, about-to-blow grenade, fire)
	if tp, ok := g.botThreat(b); ok {
		away := b.Pos.Sub(tp)
		if away.Len() > 0.01 {
			wish = away.Norm()
			jump = true // hop out of the blast if on the ground
		}
	}
	if b.AI.JumpTimer <= 0 {
		// engaged bots hop around far more often than idle ones
		if sees {
			b.AI.JumpTimer = 0.35 + g.Rng.Float64()*0.8
			jump = g.Rng.Float64() < sk.JumpProb+0.35
		} else {
			b.AI.JumpTimer = 0.8 + g.Rng.Float64()*1.4
			jump = g.Rng.Float64() < sk.JumpProb*0.8
		}
	}
	// deliberate wall running: leap at a wall to start a run, kick off it
	// when engaged
	if g.botWallPlay(b, sk, sees, edist) {
		jump = true
	}
	// fresh press for wall jumps (the engine needs a rising edge)
	b.JumpPress = jump && !b.AI.PrevJump
	b.AI.PrevJump = jump
	if g.Mode == MODE_DEFUSE && b.Use {
		// planting / defusing: stay put, no hopping
		jump = false
		wish = Vec3{}
	}
	StepActor(b, g.World, wish, jump, dt)

	// planting / defusing: no dash, no slide — stay planted on the spot
	holding := g.Mode == MODE_DEFUSE && b.Use
	// slide: bots occasionally slide when moving fast and engaged
	if !holding && !b.Sliding && b.SlideCD <= 0 && b.OnGround && sees && edist < 20 && g.Rng.Float64() < sk.DashProb*3 {
		b.startSlide(wish)
	}
	// bots hold a slide for a bit, then let go (hold-to-slide is player-driven)
	if b.Sliding && g.Rng.Float64() < 0.04 {
		b.ReleaseSlide(g.World)
	}

	// dash: burst toward the target when engaged, or to close distance
	if !holding && b.DashCD <= 0 && ((sees && edist > 8 && g.Rng.Float64() < sk.DashProb*4) ||
		(!sees && chasing && g.Rng.Float64() < sk.DashProb)) {
		b.Vel = b.Vel.Add(drive.Mul(17))
		if b.Vel.Z < 1.0 {
			b.Vel.Z = 1.0
		}
		b.DashCD = 0.9
		b.OnGround = false
	}

	// jump orb: lobbed at the target at mid range (also knocks the bot around)
	// the roll is always consumed so the RNG stream does not shift when the
	// orb is disabled
	if sees && tgt != nil && b.OrbCD <= 0 && edist > 5 && edist < 26 && g.Rng.Float64() < sk.OrbProb && g.Orb {
		// aim the orb at where the target is, slightly up so it arcs
		aimAt := tgt.Pos.Add(V3(0, 0, 0.9)).Sub(b.eyePos())
		al := aimAt.Len()
		if al > 0.1 {
			dir := aimAt.Mul(1 / al)
			dir.Z += 0.22
			dir = dir.Norm()
			b.OrbCD = 0.55
			g.emit("orb", b.Pos, b.ID)
			g.Orbs = append(g.Orbs, &Orb{
				Pos:   b.eyePos().Add(dir.Mul(0.6)),
				Vel:   dir.Mul(42),
				Life:  4.0,
				Owner: b,
			})
		}
	}

	// frag grenade: occasional lob when the target is at range
	if sees && tgt != nil && b.GrenadeCD <= 0 && b.GrenadeAmmo > 0 && edist > 9 && edist < 28 && g.Rng.Float64() < sk.GrenadeProb {
		b.GrenadeCD = 4.5
		b.GrenadeAmmo--
		aimAt := tgt.Pos.Add(V3(0, 0, 0.5)).Sub(b.eyePos())
		al := aimAt.Len()
		if al > 0.1 {
			dir := aimAt.Mul(1 / al)
			dir.Z += 0.55
			dir = dir.Norm()
			g.emit("throw", b.Pos, b.ID)
			pos := b.eyePos().Add(dir.Mul(0.5))
			vel := dir.Mul(17).Add(b.Vel.Mul(0.5))
			switch b.GrenadeType {
			case GREN_STICKY:
				g.Grenades = append(g.Grenades, &Grenade{
					Pos: pos, Vel: vel, Fuse: 2.2, Owner: b,
					Kind: WK_STICKY, Damage: int(GREN_STICKY_DAMAGE), Radius: GREN_STICKY_RADIUS,
				})
			case GREN_MOLOTOV:
				g.Grenades = append(g.Grenades, &Grenade{
					Pos: pos, Vel: vel, Fuse: 1.6, Owner: b,
					Kind: WK_MOLOTOV, Damage: int(GREN_MOLOTOV_DAMAGE), Radius: GREN_MOLOTOV_RADIUS,
				})
			case GREN_C4:
				// planted charge: the bot detonates it when the target is close
				b.C4Weapon = b.Weapon
				g.Grenades = append(g.Grenades, &Grenade{
					Pos: pos, Vel: vel, Fuse: 1e9, Owner: b,
					Kind: WK_STICKY, Damage: int(GREN_C4_DAMAGE), Radius: GREN_C4_RADIUS, C4: true,
				})
			case GREN_FLASH:
				g.Grenades = append(g.Grenades, &Grenade{
					Pos: pos, Vel: vel, Fuse: 1.5, Owner: b,
					Kind: WK_FLASH, Damage: 0, Radius: GREN_FLASH_RADIUS,
				})
			case GREN_SMOKE:
				g.Grenades = append(g.Grenades, &Grenade{
					Pos: pos, Vel: vel, Fuse: 1.3, Owner: b,
					Kind: WK_SMOKE, Damage: 0, Radius: GREN_SMOKE_RADIUS,
				})
			default: // frag
				g.Grenades = append(g.Grenades, &Grenade{
					Pos: pos, Vel: vel, Fuse: 2.1, Owner: b,
					Kind: WK_FRAG, Damage: int(GREN_DAMAGE), Radius: GREN_RADIUS,
				})
			}
		}
	}

	// C4: blow it when a target is inside the blast (and we are safely outside)
	if armed := g.armedC4(b); armed != nil && tgt != nil {
		dt2 := tgt.Pos.Dist(armed.Pos)
		db := b.Pos.Dist(armed.Pos)
		if dt2 < armed.Radius*0.85 && db > armed.Radius*0.8 {
			armed.Detonate = true
		}
	}

	// shoot only when we actually see the target, have reacted, and are roughly aimed
	// defuse: only take a shot inside the class's engagement range
	inRange := g.Mode != MODE_DEFUSE || tgt == nil || edist <= g.defuseEngageRange(b)
	if sees && tgt != nil && inRange && b.AI.React <= 0 && (b.AI.Retreat <= 0 || g.Rng.Float64() < 0.35) {
		aim := b.aimDir()
		o := b.eyePos()
		tp := tgt.eyePos()
		d := tp.Sub(o)
		dl := d.Len()
		if dl > 1e-3 && dl < sk.SightRange+12 {
			ang := math.Acos(clamp(aim.Dot(d.Mul(1/dl)), -1, 1))
			// calm bots aim well; panicking or moving ones scatter
			cone := sk.AimCone * (1 + 0.4*b.AI.Stress)
			if ang < cone {
				g.fireWeaponScattered(b, g.botAimError(b, tgt, sk))
			}
		}
	}
}

func (g *Game) updateFlags(dt float64) {
	if g.Mode != MODE_CTF {
		return
	}
	for i := 0; i < 2; i++ {
		f := g.Flags[i]
		if f == nil {
			continue
		}
		if f.Carrier != nil {
			if !f.Carrier.Alive {
				g.dropFlag(f.Carrier)
				continue
			}
			f.Pos = f.Carrier.Pos
			home := g.World.RedBase
			if f.Team == 0 {
				home = g.World.BluBase
			}
			// classic rule: you can only score while your own flag is home
			ownFlag := g.Flags[1-f.Team]
			ownHome := ownFlag == nil || (ownFlag.AtBase && ownFlag.Carrier == nil)
			if ownFlag != nil && !ownHome && f.Carrier.Pos.Dist(home) < CaptureRadius {
				if f.Carrier == g.Player {
					g.setMsg("YOUR CHEESE IS NOT HOME!")
				}
			}
			if f.Carrier.Pos.Dist(home) < CaptureRadius && ownHome {
				scorer := f.Carrier
				scoringTeam := 0
				if f.Team == 1 {
					g.Scores[0]++
					scoringTeam = 0
				} else {
					g.Scores[1]++
					scoringTeam = 1
				}
				scorer.Carrying = 0
				f.Carrier = nil
				f.AtBase = true
				f.Pos = g.flagHome(i)
				// feedback: banner, message and a sound for everyone
				g.ScoreFlash = 2.6
				g.ScoreTeam = scoringTeam
				g.emit("score", home, scoringTeam)
				if g.Scores[0] >= g.ctfWinScore() || g.Scores[1] >= g.ctfWinScore() {
					g.Over = true
					if g.Scores[0] >= g.Scores[1] {
						g.Winner = "RED WINS"
					} else {
						g.Winner = "BLUE WINS"
					}
				}
			}
			continue
		}
		// dropped flag: anyone on its own team can touch it to send it home
		// (you can do this even while carrying the enemy flag)
		if !f.AtBase {
			for _, a := range g.Actors {
				if !a.Alive || a.Team != f.Team {
					continue
				}
				if a.Pos.Dist(f.Pos) < 2.2 {
					f.AtBase = true
					f.Pos = g.flagHome(i)
					g.emit("pickup", a.Pos, a.ID)
					if a == g.Player {
						g.setMsg("CHEESE RETURNED")
					}
					break
				}
			}
			if f.AtBase {
				continue
			}
		}
		for _, a := range g.Actors {
			if !a.Alive || a.Carrying != 0 {
				continue
			}
			if a.Team == f.Team {
				continue
			}
			if a.Pos.Dist(f.Pos) < 2.2 {
				f.Carrier = a
				f.AtBase = false
				if f.Team == 0 {
					a.Carrying = 1
				} else {
					a.Carrying = 2
				}
				g.emit("pickup", a.Pos, a.ID)
				if a == g.Player {
					g.setMsg("CHEESE STOLEN")
				}
				break
			}
		}
	}
}

func (g *Game) flagHome(i int) Vec3 {
	if i == 0 {
		return g.World.RedBase
	}
	return g.World.BluBase
}

func (g *Game) dropFlag(a *Actor) {
	if a.Carrying == 0 {
		return
	}
	idx := a.Carrying - 1
	f := g.Flags[idx]
	if f != nil && f.Carrier == a {
		f.Carrier = nil
		f.Pos = a.Pos
	}
	a.Carrying = 0
}

// returnFlag sends the flag an actor carries straight back to its base.
// Used when the carrier falls into the void, where a dropped flag would be
// out of reach for the rest of the round.
func (g *Game) returnFlag(a *Actor) {
	if a.Carrying == 0 {
		return
	}
	idx := a.Carrying - 1
	f := g.Flags[idx]
	if f != nil {
		f.Carrier = nil
		f.AtBase = true
		f.Pos = g.flagHome(idx)
		g.emit("pickup", f.Pos, -1)
	}
	a.Carrying = 0
}

func (g *Game) updateWaves(dt float64) {
	if g.Mode != MODE_WAVES {
		return
	}
	alive := 0
	humans := 0
	for _, a := range g.Actors {
		if a.IsBot && a.Alive {
			alive++
		}
		if !a.IsBot {
			humans++
		}
	}
	if humans == 0 {
		return
	}
	if alive == 0 {
		if !g.WaveCleared {
			g.WaveCleared = true
			if g.Wave > 0 {
				g.setMsg("SWARM " + Itoa(g.Wave) + " CLEARED")
			}
		}
		g.WaveT -= dt
		if g.WaveT <= 0 {
			g.WaveCleared = false
			g.Wave++
			n := 2 + g.Wave*2
			if n > 14 {
				n = 14
			}
			for i := 0; i < n; i++ {
				b := g.addBot(-1)
				s := g.World.Spawns[g.Rng.Intn(len(g.World.Spawns))]
				b.Pos = s
				b.Weapon = g.Rng.Intn(NUMW)
			}
			g.setMsg("SWARM " + Itoa(g.Wave))
			g.emit("wave", Vec3{}, 0)
			g.WaveT = 3.0
		}
	}
}

func Itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	if neg {
		s = "-" + s
	}
	return s
}

// botStress measures how overwhelmed a bot is: nearby combatants, how hurt
// it is, and whether it was just hit. 0 = calm, 1 = panicking.
func (g *Game) botStress(b *Actor) float64 {
	near := 0
	for _, a := range g.Actors {
		if a == b || !a.Alive || !g.botValidTarget(b, a) {
			continue
		}
		d := a.Pos.Dist(b.Pos)
		if d < 24 {
			near++
		}
	}
	s := 0.0
	if near > 1 {
		s += 0.22 * float64(near-1)
	}
	mx := b.MaxHealth
	if mx < 1 {
		mx = 100
	}
	hp := float64(b.Health) / float64(mx)
	if hp < 0.6 {
		s += (0.6 - hp) * 1.6
	}
	if b.HurtFlash > 0 {
		s += 0.18
	}
	// explosions / orbs flying nearby add chaos
	for _, o := range g.Orbs {
		if o.Pos.Dist(b.Pos) < 14 {
			s += 0.12
			break
		}
	}
	if s > 1 {
		s = 1
	}
	return s
}

// botAimError is the scatter for the bot's next shot. It grows with target
// speed and distance, the bot's own movement, and stress — a calm bot at
// rest is decent; a panicking one in a crowd is not.
func (g *Game) botAimError(b, tgt *Actor, sk Skill) float64 {
	err := sk.AimError
	if tgt != nil {
		tsp := math.Hypot(tgt.Vel.X, tgt.Vel.Y)
		if tsp > 12 {
			tsp = 12
		}
		err *= 1 + tsp/11.0 // a sprinting target is ~1.7x harder to hit
		d := b.Pos.Dist(tgt.Pos)
		err *= 1 + d/70.0
		if !tgt.OnGround {
			err *= 1.12 // airborne targets are awkward
		}
	}
	bsp := math.Hypot(b.Vel.X, b.Vel.Y)
	if bsp > 12 {
		bsp = 12
	}
	err *= 1 + bsp/26.0 // moving while shooting is harder
	err *= 1 + 0.85*b.AI.Stress
	return err
}

// botWallPlay: deliberate wall-running. Bots jump toward a nearby wall when
// moving fast, and kick off it with a wall jump when engaged.
func (g *Game) botWallPlay(b *Actor, sk Skill, sees bool, edist float64) bool {
	if b.AI.WallTries > 0 {
		b.AI.WallTries -= 1.0 / 60.0
		return false
	}
	if b.WallRun {
		// on a wall: kick off after a bit (aimed at the enemy when visible)
		p := 0.05 * (1 + sk.DashProb*20)
		if sees && edist < 34 {
			p *= 2
		}
		if g.Rng.Float64() < p {
			b.AI.WallTries = 0.5
			return true // wall jump (fresh press)
		}
		return false
	}
	// in the air next to a wall with speed: the engine attaches automatically,
	// so nothing to do here. On the ground: leap at a wall to start a run.
	if b.OnGround && sees && edist < 30 {
		sp := math.Hypot(b.Vel.X, b.Vel.Y)
		if sp > 4.0 && g.Rng.Float64() < 0.02*(1+sk.DashProb*30) {
			if _, _, ok := wallProbe(g.World, b); ok {
				b.AI.WallTries = 1.6
				return true // jump -> will attach to the wall
			}
		}
	}
	return false
}
