package ratratrat

import (
	"math"
	"math/rand"
)

type FeedMsg struct {
	Text string
	Life float64
}

// Event is a short-lived gameplay notification (used for sound + effects).
type Event struct {
	Kind  string
	Pos   Vec3
	Actor int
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

const (
	DIFF_EASY = iota
	DIFF_NORMAL
	DIFF_HARD
)

// Config describes how a game is created.
type Config struct {
	Mode       int
	Bots       int
	Difficulty int
	FragLim    int
}

type Game struct {
	World      *World
	Actors     []*Actor
	Player     *Actor // local player (offline play only; nil on a server)
	Mode       int
	Orbs       []*Orb
	Beams      []*Beam
	Parts      []*Particle
	Flags      [2]*Flag
	Time       float64
	Wave       int
	WaveT      float64
	FragLim    int
	Winner     string
	Over       bool
	Bots       int
	Scores     [2]int
	HitMark    float64
	Feed       []FeedMsg
	Msg        string
	MsgT       float64
	Rng        *rand.Rand
	Events     []Event
	Difficulty int
	NextID     int
	NoSim      bool // client view: skip bot AI / world simulation
}

func (g *Game) emit(kind string, p Vec3, actor int) {
	g.Events = append(g.Events, Event{Kind: kind, Pos: p, Actor: actor})
}

func (g *Game) setMsg(s string) {
	g.Msg = s
	g.MsgT = 2.5
}

func newBaseGame(mode int, rng *rand.Rand) *Game {
	g := &Game{Mode: mode, Rng: rng, FragLim: 15, Difficulty: DIFF_NORMAL, NextID: 1}
	switch mode {
	case MODE_CTF:
		g.World = mapCTF()
		g.Flags[0] = &Flag{Pos: g.World.RedBase, AtBase: true, Team: 0}
		g.Flags[1] = &Flag{Pos: g.World.BluBase, AtBase: true, Team: 1}
	case MODE_WAVES:
		g.World = mapWaves()
		g.WaveT = 2.0
	default:
		g.World = mapArena()
	}
	return g
}

// NewGame builds an offline single-player game (local player + bots).
func NewGame(mode int, rng *rand.Rand) *Game {
	g := newBaseGame(mode, rng)
	g.Difficulty = DIFF_NORMAL
	p := g.AddPlayer("YOU", 0)
	p.Color = [3]byte{80, 200, 120}
	g.Player = p
	g.Bots = 7
	if mode == MODE_CTF {
		for i := 0; i < g.Bots; i++ {
			g.AddBot(i % 2)
		}
	} else if mode == MODE_DM {
		for i := 0; i < g.Bots; i++ {
			g.AddBot(-1)
		}
	}
	return g
}

// NewGameWith builds a headless/server game with no local player.
func NewGameWith(cfg Config, rng *rand.Rand) *Game {
	g := newBaseGame(cfg.Mode, rng)
	g.Difficulty = cfg.Difficulty
	if cfg.FragLim > 0 {
		g.FragLim = cfg.FragLim
	}
	for i := 0; i < cfg.Bots; i++ {
		if cfg.Mode == MODE_CTF {
			g.AddBot(i % 2)
		} else {
			g.AddBot(-1)
		}
	}
	return g
}

var botColors = [][3]byte{
	{220, 70, 70}, {70, 120, 230}, {230, 180, 60}, {200, 80, 210},
	{70, 200, 200}, {230, 120, 60}, {150, 220, 90}, {240, 240, 240},
}

// AddPlayer creates a human-controlled actor and spawns it.
func (g *Game) AddPlayer(name string, team int) *Actor {
	id := g.NextID
	g.NextID++
	return g.AddPlayerID(id, name, team)
}

// AddPlayerID creates a human actor with a caller-chosen ID (servers use a
// stable client ID so it survives round restarts).
func (g *Game) AddPlayerID(id int, name string, team int) *Actor {
	if name == "" {
		name = "PLAYER"
	}
	if g.Mode == MODE_CTF && (team < 0 || team > 1) {
		red, blue := 0, 0
		for _, a := range g.Actors {
			if a.Team == 0 {
				red++
			} else if a.Team == 1 {
				blue++
			}
		}
		if red <= blue {
			team = 0
		} else {
			team = 1
		}
	}
	if g.Mode != MODE_CTF {
		team = -1
	}
	a := &Actor{
		ID:    id,
		Name:  name,
		Team:  team,
		Color: botColors[g.Rng.Intn(len(botColors))],
	}
	g.Actors = append(g.Actors, a)
	g.spawnAt(a, g.pickSpawn(a))
	return a
}

// RemoveBots deletes up to n bots (n < 0 removes them all). Returns how many.
func (g *Game) RemoveBots(n int) int {
	removed := 0
	out := g.Actors[:0]
	for _, a := range g.Actors {
		if a.IsBot && (n < 0 || removed < n) {
			removed++
			continue
		}
		out = append(out, a)
	}
	g.Actors = out
	return removed
}

// Say broadcasts a message to all players.
func (g *Game) Say(s string) {
	g.setMsg(s)
}

// RemoveActor deletes an actor by ID (used when a player disconnects).
func (g *Game) RemoveActor(id int) bool {
	for i, a := range g.Actors {
		if a.ID == id {
			if a.Carrying != 0 {
				g.dropFlag(a)
			}
			g.Actors = append(g.Actors[:i], g.Actors[i+1:]...)
			return true
		}
	}
	return false
}

func (g *Game) ActorByID(id int) *Actor {
	for _, a := range g.Actors {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (g *Game) addBot(team int) *Actor {
	names := []string{"REX", "MOTH", "VOID", "KILO", "ZED", "RUST", "HALO", "BRICK", "SLAG", "PEST"}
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
	if g.Mode == MODE_CTF && (team < 0 || team > 1) {
		red, blue := 0, 0
		for _, a := range g.Actors {
			if a.Team == 0 {
				red++
			} else {
				blue++
			}
		}
		if red <= blue {
			team = 0
		} else {
			team = 1
		}
	}
	b := &Actor{
		ID:     g.NextID,
		IsBot:  true,
		Alive:  true,
		Health: 100,
		Name:   pick,
		Color:  botColors[g.Rng.Intn(len(botColors))],
		Team:   team,
	}
	g.NextID++
	g.Actors = append(g.Actors, b)
	g.spawnAt(b, g.pickSpawn(b))
	return b
}

// AddBot is the exported version used by the server console.
func (g *Game) AddBot(team int) *Actor {
	return g.addBot(team)
}

// SetDifficulty changes the difficulty of all existing bots.
func (g *Game) SetDifficulty(d int) {
	if d < 0 || d > 2 {
		return
	}
	g.Difficulty = d
}

// SetTeam moves an actor to a team (CTF only).
func (g *Game) SetTeam(id, team int) bool {
	a := g.ActorByID(id)
	if a == nil {
		return false
	}
	if g.Mode != MODE_CTF {
		return false
	}
	if a.Carrying != 0 {
		g.dropFlag(a)
	}
	a.Team = team
	g.spawnAt(a, g.pickSpawn(a))
	return true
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
	g.emit("hurt", t.Pos, t.ID)
	if t.Health <= 0 {
		t.Health = 0
		t.Alive = false
		t.Deaths++
		t.Respawn = 2.0
		if by != nil && by != t {
			by.Frags++
			g.Feed = append(g.Feed, FeedMsg{Text: by.Name + "  >>  " + t.Name, Life: 4.0})
		}
		g.emit("death", t.Pos, t.ID)
		if t.Carrying != 0 {
			g.dropFlag(t)
		}
		if g.Mode == MODE_DM && by != nil && by != t && by.Frags >= g.FragLim {
			g.Over = true
			g.Winner = by.Name + " WINS"
		}
		if t == g.Player {
			g.setMsg("YOU DIED")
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
		if g.Mode == MODE_WAVES && shooter.IsBot && a.IsBot {
			continue // rats don't shoot each other
		}
		mn, mx := a.aabb()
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
	w := &Weapons[a.Weapon]
	a.Cool[a.Weapon] = w.CD
	switch a.Weapon {
	case W_RAIL:
		g.emit("rail", a.Pos, a.ID)
	case W_SHOTGUN:
		g.emit("shotgun", a.Pos, a.ID)
	case W_MGUN:
		g.emit("mgun", a.Pos, a.ID)
	}
	dir := a.aimDir()
	if a.Weapon == W_RAIL {
		g.hitscan(a, dir, w.Damage, w)
		return
	}
	for i := 0; i < w.Pellets; i++ {
		d := dir
		if w.Spread > 0 {
			d = V3(
				dir.X+(g.Rng.Float64()-0.5)*w.Spread*2,
				dir.Y+(g.Rng.Float64()-0.5)*w.Spread*2,
				dir.Z+(g.Rng.Float64()-0.5)*w.Spread*2,
			).Norm()
		}
		g.hitscan(a, d, w.Damage, nil)
	}
}

func (g *Game) fireOrb(a *Actor) {
	if a.OrbCD > 0 {
		return
	}
	a.OrbCD = 0.55
	g.emit("orb", a.Pos, a.ID)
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
	g.emit("orbhit", p, 0)
	g.sparks(p, 14)
	g.beam(p, p.Add(V3(0, 0, 0.2)), [3]byte{120, 200, 255}, 0.2)
	for _, a := range g.Actors {
		if !a.Alive {
			continue
		}
		mn, mx := a.aabb()
		cp := V3(clamp(p.X, mn.X, mx.X), clamp(p.Y, mn.Y, mx.Y), clamp(p.Z, mn.Z, mx.Z))
		d := cp.Sub(p)
		dist := d.Len()
		if dist > 11 || dist < 1e-4 {
			continue
		}
		dir := d.Norm()
		strength := 20.0 * (1.0 - dist/11.0)
		strength = math.Max(strength, 2.0)
		dir.Z = math.Max(dir.Z, 0.35)
		dir = dir.Norm()
		a.Vel = a.Vel.Add(dir.Mul(strength))
		a.OnGround = false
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

// StepPlayer applies one tick of human input to an actor.
func (g *Game) StepPlayer(a *Actor, in Input, dt float64) {
	if !a.Alive {
		return
	}
	a.Yaw = in.Yaw
	a.Pitch = clamp(in.Pitch, -1.5, 1.5)
	if in.Weapon >= 0 && in.Weapon < NUMW {
		a.Weapon = in.Weapon
	}
	wish := V3(in.WishX, in.WishY, 0)
	if wish.Len() > 0.01 {
		wish = wish.Norm()
	}
	StepActor(a, g.World, wish, in.Jump, dt)
	if in.Dash && a.DashCD <= 0 {
		f := a.facing()
		a.Vel = a.Vel.Add(f.Mul(19))
		if a.Vel.Z < 1.2 {
			a.Vel.Z = 1.2
		}
		a.DashCD = 0.75
		a.OnGround = false
	}
	if in.Fire {
		g.fireWeapon(a)
	}
	if in.Orb {
		g.fireOrb(a)
	}
}

// Update advances the world: respawns, timers, bots, orbs, flags, waves, effects.
// Human player movement is applied separately (StepPlayer) before calling this.
func (g *Game) Update(dt float64) {
	g.Time += dt
	if g.MsgT > 0 {
		g.MsgT -= dt
	}
	if g.HitMark > 0 {
		g.HitMark -= dt
	}
	nf := g.Feed[:0]
	for _, f := range g.Feed {
		f.Life -= dt
		if f.Life > 0 {
			nf = append(nf, f)
		}
	}
	g.Feed = nf
	for _, a := range g.Actors {
		for i := range a.Cool {
			if a.Cool[i] > 0 {
				a.Cool[i] -= dt
			}
		}
		if a.OrbCD > 0 {
			a.OrbCD -= dt
		}
		if a.DashCD > 0 {
			a.DashCD -= dt
		}
		if a.HurtFlash > 0 {
			a.HurtFlash -= dt
		}
		if !a.Alive && !g.NoSim {
			a.Respawn -= dt
			if a.Respawn <= 0 {
				g.respawn(a)
			}
		}
	}
	if !g.NoSim {
		for _, a := range g.Actors {
			if a.IsBot && a.Alive {
				g.updateBot(a, dt)
			}
		}
		g.updateOrbs(dt)
		g.updateFlags(dt)
		g.updateWaves(dt)
	}
	nb := g.Beams[:0]
	for _, b := range g.Beams {
		b.Life -= dt
		if b.Life > 0 {
			nb = append(nb, b)
		}
	}
	g.Beams = nb
	np := g.Parts[:0]
	for _, pt := range g.Parts {
		pt.Life -= dt
		pt.Vel.Z -= 14 * dt
		pt.Pos = pt.Pos.Add(pt.Vel.Mul(dt))
		if pt.Life > 0 {
			np = append(np, pt)
		}
	}
	g.Parts = np
}

// DrainEvents returns and clears the pending event queue.
func (g *Game) DrainEvents() []Event {
	if len(g.Events) == 0 {
		return nil
	}
	ev := g.Events
	g.Events = nil
	return ev
}
