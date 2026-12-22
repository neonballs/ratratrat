package main

import (
	"math"
	"math/rand"
)

type FeedMsg struct {
	Text string
	Life float64
}

type Orb struct {
	Pos, Vel Vec3
	Life     float64
	Owner    *Actor
}

type Beam struct {
	A, B  Vec3
	Life  float64
	Max   float64
	Color [3]byte
}

type Particle struct {
	Pos, Vel Vec3
	Life     float64
	Max      float64
	Color    [3]byte
	Size     float64
}

type Flag struct {
	Pos     Vec3
	Carrier *Actor
	AtBase  bool
	Team    int // 0 red, 1 blue
}

const (
	MODE_DM = iota
	MODE_CTF
	MODE_WAVES
)

type Game struct {
	World   *World
	Actors  []*Actor
	Player  *Actor
	Mode    int
	Orbs    []*Orb
	Beams   []*Beam
	Parts   []*Particle
	Flags   [2]*Flag
	Time    float64
	Wave    int
	WaveT   float64
	FragLim int
	Winner  string
	Over    bool
	Bots    int
	Scores  [2]int
	HitMark float64
	Feed    []FeedMsg
	Msg     string
	MsgT    float64
	Rng     *rand.Rand
}

func (g *Game) sfxAt(name string, p Vec3, base float64) {
	if g.Player == nil {
		return
	}
	d := g.Player.Pos.Dist(p)
	v := base * clamp(1-d/70.0, 0, 1)
	if v > 0.01 {
		playSFX(name, v)
	}
}

func (g *Game) setMsg(s string) {
	g.Msg = s
	g.MsgT = 2.5
}

func NewGame(mode int, rng *rand.Rand) *Game {
	g := &Game{Mode: mode, Rng: rng, FragLim: 15}
	switch mode {
	case MODE_DM:
		g.World = mapArena()
		g.Bots = 7
	case MODE_CTF:
		g.World = mapCTF()
		g.Bots = 7
	case MODE_WAVES:
		g.World = mapWaves()
		g.Bots = 0
	}
	p := &Actor{IsBot: false, Name: "YOU", Color: [3]byte{80, 200, 120}, Alive: true, Health: 100}
	g.Player = p
	g.Actors = append(g.Actors, p)
	g.spawnAt(p, g.World.Spawns[0])
	if mode == MODE_CTF {
		p.Team = 0
		g.Flags[0] = &Flag{Pos: g.World.RedBase, AtBase: true, Team: 0}
		g.Flags[1] = &Flag{Pos: g.World.BluBase, AtBase: true, Team: 1}
		for i := 0; i < g.Bots; i++ {
			g.addBot(i%2)
		}
	} else if mode == MODE_DM {
		for i := 0; i < g.Bots; i++ {
			g.addBot(-1)
		}
	} else {
		g.Wave = 0
		g.WaveT = 2.0
	}
	return g
}

var botColors = [][3]byte{
	{220, 70, 70}, {70, 120, 230}, {230, 180, 60}, {200, 80, 210},
	{70, 200, 200}, {230, 120, 60}, {150, 220, 90}, {240, 240, 240},
}

func (g *Game) addBot(team int) *Actor {
	names := []string{"REX", "MOTH", "VOID", "KILO", "ZED", "RUST", "HALO", "BRICK"}
	used := map[string]bool{}
	for _, o := range g.Actors {
		used[o.Name] = true
	}
	pick := "BOT"
	for i := 0; i < len(names); i++ {
		n := names[(i+g.Rng.Intn(len(names)))%len(names)]
		if !used[n] {
			pick = n
			break
		}
	}
	b := &Actor{
		IsBot: true, Alive: true, Health: 100,
		Name:  pick,
		Color: botColors[g.Rng.Intn(len(botColors))],
		Team:  team,
	}
	g.Actors = append(g.Actors, b)
	g.spawnAt(b, g.pickSpawn(b))
	return b
}

func (g *Game) pickSpawn(a *Actor) Vec3 {
	best := g.World.Spawns[0]
	bd := -1.0
	for _, s := range g.World.Spawns {
		d := 1e9
		for _, o := range g.Actors {
			if o == a || !o.Alive {
				continue
			}
			dd := s.Dist(o.Pos)
			if dd < d {
				d = dd
			}
		}
		if d > bd {
			bd = d
			best = s
		}
	}
	return best
}

func (g *Game) spawnAt(a *Actor, p Vec3) {
	a.Pos = V3(p.X, p.Y, p.Z)
	a.Vel = Vec3{}
	a.Yaw = g.Rng.Float64() * math.Pi * 2
	a.Pitch = 0
	a.Health = 100
	a.Alive = true
	a.OnGround = true
	a.Carrying = 0
	for i := range a.Cool {
		a.Cool[i] = 0
	}
	a.OrbCD = 0
	a.DashCD = 0
	a.Respawn = 0
}

func (g *Game) respawn(a *Actor) {
	g.spawnAt(a, g.pickSpawn(a))
	if a.IsBot {
		a.Weapon = g.Rng.Intn(NUMW)
	}
}

func (g *Game) damage(t *Actor, dmg int, by *Actor) {
	if !t.Alive {
		return
	}
	t.Health -= dmg
	t.HurtFlash = 0.25
	if t == g.Player {
		playSFX("hurt", 0.8)
	} else {
		g.sfxAt("hurt", t.Pos, 0.5)
	}
	if t.Health <= 0 {
		t.Health = 0
		t.Alive = false
		t.Deaths++
		t.Respawn = 2.0
		if by != nil && by != t {
			by.Frags++
			g.Feed = append(g.Feed, FeedMsg{Text: by.Name + "  >>  " + t.Name, Life: 4.0})
		}
		if t.Carrying != 0 {
			g.dropFlag(t)
		}
		if g.Mode == MODE_DM && by == g.Player && by.Frags >= g.FragLim {
			g.Over = true
			g.Winner = "YOU WIN"
		}
		if t == g.Player {
			g.setMsg("YOU DIED")
			playSFX("death", 0.9)
		} else {
			g.sfxAt("death", t.Pos, 0.6)
		}
	}
}

// hitscan casts a ray, hitting the nearest actor.
func (g *Game) hitscan(shooter *Actor, dir Vec3, dmg int, w *WeaponDef) bool {
	o := shooter.eyePos()
	maxT := 200.0
	tw, _, hitW := g.World.rayWorld(o, dir, maxT)
	if hitW {
		maxT = tw
	}
	var bestT = maxT
	var victim *Actor
	for _, a := range g.Actors {
		if a == shooter || !a.Alive {
			continue
		}
		if g.Mode == MODE_CTF && a.Team == shooter.Team {
			continue
		}
		if g.Mode == MODE_WAVES && shooter.IsBot && a != g.Player {
			continue // rats don't shoot each other
		}
		mn, mx := a.aabb()
		// expand a little for generous hitbox
		mn = mn.Sub(V3(0.12, 0.12, 0))
		mx = mx.Add(V3(0.12, 0.12, 0))
		t, _, ok := rayBox(o, dir, Box{Min: mn, Max: mx}, bestT)
		if ok && t < bestT {
			bestT = t
			victim = a
		}
	}
	end := o.Add(dir.Mul(bestT))
	if victim != nil {
		if shooter == g.Player {
			g.HitMark = 0.16
		}
		g.damage(victim, dmg, shooter)
		if dmg >= 1000 {
			g.beam(o, end, [3]byte{120, 255, 160}, 0.25)
		} else {
			g.beam(o, end, [3]byte{255, 240, 160}, 0.06)
		}
		g.sparks(end, 4)
		return true
	}
	if hitW {
		g.sparks(end, 3)
	}
	if w != nil && dmg >= 1000 {
		g.beam(o, end, [3]byte{120, 255, 160}, 0.25)
	}
	return false
}

func (g *Game) beam(a, b Vec3, c [3]byte, life float64) {
	g.Beams = append(g.Beams, &Beam{A: a, B: b, Life: life, Max: life, Color: c})
}

func (g *Game) sparks(p Vec3, n int) {
	for i := 0; i < n; i++ {
		v := V3(g.Rng.Float64()*2-1, g.Rng.Float64()*2-1, g.Rng.Float64()*2-1).Norm().Mul(4 + g.Rng.Float64()*6)
		g.Parts = append(g.Parts, &Particle{
			Pos: p, Vel: v, Life: 0.35, Max: 0.35,
			Color: [3]byte{255, 220, 120}, Size: 0.09,
		})
	}
}

func (g *Game) fireWeapon(a *Actor) {
	if a.Cool[a.Weapon] > 0 {
		return
	}
	w := &weapons[a.Weapon]
	a.Cool[a.Weapon] = w.CD
	switch a.Weapon {
	case W_RAIL:
		g.sfxAt("rail", a.Pos, 0.8)
	case W_SHOTGUN:
		g.sfxAt("shotgun", a.Pos, 0.9)
	case W_MGUN:
		g.sfxAt("mgun", a.Pos, 0.6)
	}
	dir := a.aimDir()
	if a.Weapon == W_RAIL {
		g.hitscan(a, dir, w.Damage, w)
		return
	}
	hitAny := false
	for i := 0; i < w.Pellets; i++ {
		d := dir
		if w.Spread > 0 {
			d = V3(
				dir.X+(g.Rng.Float64()-0.5)*w.Spread*2,
				dir.Y+(g.Rng.Float64()-0.5)*w.Spread*2,
				dir.Z+(g.Rng.Float64()-0.5)*w.Spread*2,
			).Norm()
		}
		if g.hitscan(a, d, w.Damage, nil) {
			hitAny = true
		}
	}
	_ = hitAny
}

func (g *Game) fireOrb(a *Actor) {
	if a.OrbCD > 0 {
		return
	}
	a.OrbCD = 0.55
	playSFX("orb", 0.5)
	d := a.aimDir()
	g.Orbs = append(g.Orbs, &Orb{
		Pos:   a.eyePos().Add(d.Mul(0.6)),
		Vel:   d.Mul(42),
		Life:  4.0,
		Owner: a,
	})
}

// orbImpact applies a radial push (no damage) away from the impact point.
func (g *Game) orbImpact(p Vec3) {
	g.sfxAt("orbhit", p, 0.9)
	g.sparks(p, 14)
	g.beam(p, p.Add(V3(0, 0, 0.2)), [3]byte{120, 200, 255}, 0.2)
	for _, a := range g.Actors {
		if !a.Alive {
			continue
		}
		// closest point on actor AABB to impact
		mn, mx := a.aabb()
		cp := V3(clamp(p.X, mn.X, mx.X), clamp(p.Y, mn.Y, mx.Y), clamp(p.Z, mn.Z, mx.Z))
		d := cp.Sub(p)
		dist := d.Len()
		if dist > 11 || dist < 1e-4 {
			continue
		}
		dir := d.Norm()
		// stronger the closer you are
		strength := 20.0 * (1.0 - dist/11.0)
		strength = math.Max(strength, 2.0)
		// upward bias so you actually launch
		dir.Z = math.Max(dir.Z, 0.35)
		dir = dir.Norm()
		a.Vel = a.Vel.Add(dir.Mul(strength))
		if a == g.Player {
			a.OnGround = false
		}
	}
}

func (g *Game) updateOrbs(dt float64) {
	n := g.Orbs[:0]
	for _, o := range g.Orbs {
		o.Life -= dt
		if o.Life <= 0 {
			continue
		}
		step := o.Vel.Mul(dt)
		dist := step.Len()
		if dist > 1e-6 {
			dir := step.Mul(1 / dist)
			t, _, ok := g.World.rayWorld(o.Pos, dir, dist)
			if ok {
				hit := o.Pos.Add(dir.Mul(t))
				g.orbImpact(hit)
				continue
			}
		}
		o.Vel.Z -= 10 * dt
		o.Pos = o.Pos.Add(step)
		n = append(n, o)
	}
	g.Orbs = n
}
