package main

import "math"

func (g *Game) updateBot(b *Actor, dt float64) {
	if !b.Alive {
		b.Respawn -= dt
		if b.Respawn <= 0 {
			g.respawn(b)
		}
		return
	}
	b.AI.Think -= dt
	if b.AI.Think <= 0 {
		b.AI.Think = 0.2 + g.Rng.Float64()*0.2
		var best *Actor
		bd := 1e9
		for _, a := range g.Actors {
			if a == b || !a.Alive {
				continue
			}
			if g.Mode == MODE_CTF && a.Team == b.Team {
				continue
			}
			d := a.Pos.Dist(b.Pos)
			if d < bd {
				bd = d
				best = a
			}
		}
		b.AI.Target = -1
		for i, a := range g.Actors {
			if a == best {
				b.AI.Target = i
			}
		}
		b.AI.StrafeTime -= 0.2
		if b.AI.StrafeTime <= 0 {
			b.AI.StrafeTime = 0.6 + g.Rng.Float64()*1.2
			b.AI.StrafeDir = 1
			if g.Rng.Intn(2) == 0 {
				b.AI.StrafeDir = -1
			}
		}
		if g.Mode == MODE_CTF && b.Team == 1 && b.Carrying == 0 && g.Flags[0].Carrier == nil {
			b.AI.HasGoal = true
			b.AI.Goal = g.Flags[0].Pos
		} else if g.Mode == MODE_CTF && b.Carrying != 0 {
			b.AI.HasGoal = true
			b.AI.Goal = g.World.BluBase
		} else {
			b.AI.HasGoal = false
		}
	}
	var tgt *Actor
	if b.AI.Target >= 0 && b.AI.Target < len(g.Actors) {
		tgt = g.Actors[b.AI.Target]
	}
	if tgt == nil || !tgt.Alive {
		tgt = g.Player
	}

	to := tgt.Pos.Sub(b.Pos)
	dist := math.Hypot(to.X, to.Y)
	if b.AI.HasGoal {
		to = b.AI.Goal.Sub(b.Pos)
		dist = math.Hypot(to.X, to.Y)
	}
	if dist < 1e-3 {
		dist = 1e-3
	}
	wantYaw := math.Atan2(to.Y, to.X)
	// turn toward target
	dy := wantYaw - b.Yaw
	for dy > math.Pi {
		dy -= 2 * math.Pi
	}
	for dy < -math.Pi {
		dy += 2 * math.Pi
	}
	b.Yaw += clamp(dy, -6*dt, 6*dt)
	b.Pitch = clamp(math.Atan2(to.Z+1.2, dist), -0.8, 0.8)

	// wish direction: advance + strafe
	fwd := V3(math.Cos(b.Yaw), math.Sin(b.Yaw), 0)
	right := V3(math.Sin(b.Yaw), -math.Cos(b.Yaw), 0)
	wish := fwd.Mul(1)
	if dist < 14 {
		wish = fwd.Mul(0.3).Add(right.Mul(b.AI.StrafeDir))
	}
	if dist > 40 {
		wish = fwd.Mul(1)
	}
	if wish.Len() > 0.01 {
		wish = wish.Norm()
	}
	// occasional jump + dash
	b.AI.JumpTimer -= dt
	jump := false
	if b.AI.JumpTimer <= 0 {
		b.AI.JumpTimer = 0.8 + g.Rng.Float64()*1.8
		jump = g.Rng.Float64() < 0.55
	}
	stepActor(b, g.World, wish, jump, dt)
	if b.DashCD <= 0 && dist > 12 && g.Rng.Float64() < 0.02 {
		b.Vel = b.Vel.Add(fwd.Mul(17))
		b.DashCD = 1.0
	}

	// shoot when roughly aimed and LOS
	aim := b.aimDir()
	o := b.eyePos()
	tw, _, hitW := g.World.rayWorld(o, aim, 120)
	los := true
	if hitW && tw < b.Pos.Dist(tgt.Pos) {
		los = false
	}
	if los && dist < 45 {
		ang := math.Acos(clamp(aim.Dot(tgt.eyePos().Sub(o).Norm()), -1, 1))
		if ang < 0.35 {
			g.fireWeapon(b)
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
			if f.Carrier.Pos.Dist(home) < 4 {
				// captured
				scorer := f.Carrier
				if f.Team == 1 {
					g.Scores[0]++
				} else {
					g.Scores[1]++
				}
				scorer.Carrying = 0
				f.Carrier = nil
				f.AtBase = true
				f.Pos = g.flagHome(i)
				if g.Scores[0] >= 5 || g.Scores[1] >= 5 {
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
		// pickup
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
				if a == g.Player {
					g.setMsg("FLAG TAKEN")
					playSFX("pickup", 0.8)
				} else {
					g.sfxAt("pickup", a.Pos, 0.5)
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

func (g *Game) updateWaves(dt float64) {
	if g.Mode != MODE_WAVES {
		return
	}
	alive := 0
	for _, a := range g.Actors {
		if a.IsBot && a.Alive {
			alive++
		}
	}
	if alive == 0 {
		g.WaveT -= dt
		if g.WaveT <= 0 {
			g.Wave++
			n := 2 + g.Wave*2
			if n > 14 {
				n = 14
			}
			for i := 0; i < n; i++ {
				b := g.addBot(-1)
				// stagger spawns by pushing them far
				s := g.World.Spawns[g.Rng.Intn(len(g.World.Spawns))]
				b.Pos = s
				b.Weapon = g.Rng.Intn(NUMW)
			}
			g.setMsg("WAVE " + itoa(g.Wave))
			playSFX("wave", 0.8)
			g.WaveT = 3.0
		}
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}
