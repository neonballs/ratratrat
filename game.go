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
	Count int // optional count (e.g. how many actors a flash blinded)
}

// Light is a short-lived point light (explosion / impact flash).
type Light struct {
	Pos      Vec3
	Life     float64
	Max      float64
	Radius   float64
	Strength float64
	Col      [3]byte
}

type Grenade struct {
	Pos, Vel Vec3
	Fuse     float64
	Owner    *Actor
	Blink    float64
	Kind     int     // WK_ROCKET / WK_ARROW / WK_THROW / WK_STICKY / WK_MOLOTOV
	Damage   int     // impact damage (arrow / knife)
	Radius   float64 // explosion / fire radius
	Stuck    bool    // sticky: attached to a surface
	C4       bool    // C4: no fuse; explodes when its owner detonates it
	Armed    bool    // C4: planted and waiting for the detonation
	Detonate bool    // C4: detonate on the next update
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
	Owner int // actor ID that fired it (0 = world effect)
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
	MODE_TDM
	MODE_DEFUSE
)

// CtzWinScore is the exported form of ctfWinScore (HUD use).
func (g *Game) CtzWinScore() int { return g.ctfWinScore() }

// ctfWinScore is how many captures win a CTF match (FragLim, or 5).
func (g *Game) ctfWinScore() int {
	if g.FragLim > 0 {
		return g.FragLim
	}
	return 5
}

// IsTeamMode reports whether a mode uses red/blue teams.
func IsTeamMode(mode int) bool { return mode == MODE_CTF || mode == MODE_TDM || mode == MODE_DEFUSE }

const (
	DIFF_EASY = iota
	DIFF_NORMAL
	DIFF_HARD
)

// Config describes how a game is created.
type Config struct {
	Mode          int
	Bots          int
	Difficulty    int
	FragLim       int
	DefFragLim    int     // defuse: team frags that win the match (0 = default)
	Team          int     // -1 auto, 0 red, 1 blue (team modes)
	BotTeams      []int   // explicit team per bot (team modes); empty = balanced
	Flashlight    bool    // flashlight mode on/off (modifier)
	Darkness      float64 // 0..1, darkens the baked lighting
	Fog           float64 // 0..1, fog density
	ClassMode     bool    // class mode modifier
	Orb           bool    // jump orb ability enabled (off by default)
	Lives         int     // respawns per player before elimination (0 = unlimited)
	NoNametags    bool    // server-side: hide name tags for everyone
	NoRegen       bool    // disable health regeneration
	GrenadeType   int     // -1 = players choose, else forced GREN_*
	CustomLoadout []int   // non-empty: replace the standard loadout (weapon ids)
	Map           string  // map id (empty = default for the mode)
}

type Game struct {
	World         *World
	Actors        []*Actor
	Player        *Actor // local player (offline play only; nil on a server)
	Mode          int
	Orbs          []*Orb
	Grenades      []*Grenade
	Lights        []*Light
	Beams         []*Beam
	Parts         []*Particle
	Flags         [2]*Flag
	Def           DefuseState
	nav           *NavGrid
	navWorld      *World
	Time          float64
	Wave          int
	WaveT         float64
	WaveCleared   bool // the cleared banner has fired for this wave
	FragLim       int
	DefFragLim    int // defuse: team frags that win the match (0 = off)
	Winner        string
	Over          bool
	Bots          int
	Scores        [2]int
	HitMark       float64
	HitCombo      int     // hits landed in the current combo window (roman numeral)
	HitComboT     float64 // seconds left in the combo window
	Feed          []FeedMsg
	Msg           string
	MsgT          float64
	Rng           *rand.Rand
	Events        []Event
	Difficulty    int
	NextID        int
	Shake         float64
	ScoreFlash    float64 // seconds left of the "team scored" banner
	ScoreTeam     int     // team that last scored
	Flashlight    bool
	Darkness      float64
	Fog           float64
	ClassMode     bool
	Orb           bool // jump orb ability enabled (off by default)
	Lives         int  // respawns per player before elimination (0 = unlimited)
	Nametags      bool
	NoRegen       bool
	MapName       string // map id
	GrenadeType   int    // forced grenade type, -1 = free choice
	CustomLoadout []int  // non-empty: overrides the standard loadout
	Fires         []*FireArea
	Smokes        []*SmokeArea
	NoSim         bool         // client view: skip bot AI / world simulation
	Intel         [2]TeamIntel // per-team last known enemy contact (bots share it)
}

func (g *Game) emit(kind string, p Vec3, actor int) {
	g.Events = append(g.Events, Event{Kind: kind, Pos: p, Actor: actor})
}

// emitCount is emit() with a count attached (flash: number of actors blinded).
func (g *Game) emitCount(kind string, p Vec3, actor, count int) {
	g.Events = append(g.Events, Event{Kind: kind, Pos: p, Actor: actor, Count: count})
}

// addLight spawns a short-lived flash light.
func (g *Game) addLight(p Vec3, radius, strength, life float64, col [3]byte) {
	g.Lights = append(g.Lights, &Light{Pos: p, Life: life, Max: life, Radius: radius, Strength: strength, Col: col})
}

func (g *Game) setMsg(s string) {
	g.Msg = s
	g.MsgT = 2.5
}

func newBaseGame(mode int, rng *rand.Rand) *Game {
	return newBaseGameMap(mode, "", rng)
}

// newBaseGameMap builds the base game on a specific map (empty = default).
func newBaseGameMap(mode int, mapName string, rng *rand.Rand) *Game {
	g := &Game{Mode: mode, Rng: rng, FragLim: 15, Difficulty: DIFF_NORMAL, NextID: 1, Nametags: true}
	g.World = BuildMap(mapName, mode)
	g.MapName = g.World.Name
	if mode == MODE_DEFUSE {
		g.Def = newDefuseState(g.World)
		g.FragLim = 8      // round wins needed for the match
		g.DefFragLim = 20  // team frags that win the match outright
		g.ClassMode = true // defuse always uses the defuse class set
	}
	if mode == MODE_CTF {
		g.Flags[0] = &Flag{Pos: g.World.RedBase, AtBase: true, Team: 0}
		g.Flags[1] = &Flag{Pos: g.World.BluBase, AtBase: true, Team: 1}
	}
	if mode == MODE_WAVES {
		g.WaveT = 2.0
	}
	g.World.BakeLights()
	return g
}

// NewGame builds an offline single-player game (local player + bots).
func NewGame(mode int, rng *rand.Rand) *Game {
	return NewSoloGame(Config{Mode: mode, Bots: 7, Difficulty: DIFF_NORMAL, FragLim: 15}, rng)
}

// NewSoloGame builds an offline game with a local player and the given options.
func NewSoloGame(cfg Config, rng *rand.Rand) *Game {
	g := newBaseGameMap(cfg.Mode, cfg.Map, rng)
	g.Difficulty = cfg.Difficulty
	g.Flashlight = cfg.Flashlight
	g.Darkness = cfg.Darkness
	g.Fog = cfg.Fog
	g.ClassMode = cfg.ClassMode || cfg.Mode == MODE_DEFUSE
	g.Nametags = !cfg.NoNametags
	g.NoRegen = cfg.NoRegen
	g.Orb = cfg.Orb
	g.Lives = cfg.Lives
	// offline play: the player picks their grenade in settings (the client
	// sends it with every input); only the server can force a type
	g.GrenadeType = -1
	g.CustomLoadout = cfg.CustomLoadout
	if cfg.FragLim > 0 {
		g.FragLim = cfg.FragLim
	}
	if cfg.DefFragLim > 0 {
		g.DefFragLim = cfg.DefFragLim
	}
	p := g.AddPlayer("YOU", cfg.Team)
	p.Color = [3]byte{80, 200, 120}
	g.Player = p
	g.Bots = cfg.Bots
	if IsTeamMode(cfg.Mode) {
		if len(cfg.BotTeams) > 0 {
			for _, t := range cfg.BotTeams {
				g.AddBot(t)
			}
			g.Bots = len(cfg.BotTeams)
		} else {
			// spread the bots over both teams, always against the player first
			for i := 0; i < g.Bots; i++ {
				g.AddBot(g.balancedTeam(p.Team))
			}
		}
	} else if cfg.Mode == MODE_DM {
		for i := 0; i < g.Bots; i++ {
			g.AddBot(-1)
		}
	}
	return g
}

// balancedTeam returns the team with fewer actors, preferring the team
// opposite to `enemyOf` (so solo CTF always gives you opponents).
func (g *Game) balancedTeam(enemyOf int) int {
	red, blue := 0, 0
	for _, a := range g.Actors {
		if a.Team == 0 {
			red++
		} else if a.Team == 1 {
			blue++
		}
	}
	if enemyOf == 0 {
		if blue <= red {
			return 1
		}
		return 0
	}
	if enemyOf == 1 {
		if red <= blue {
			return 0
		}
		return 1
	}
	if red <= blue {
		return 0
	}
	return 1
}

// NewGameWith builds a headless/server game with no local player.
func NewGameWith(cfg Config, rng *rand.Rand) *Game {
	g := newBaseGameMap(cfg.Mode, cfg.Map, rng)
	g.Difficulty = cfg.Difficulty
	g.Flashlight = cfg.Flashlight
	g.Darkness = cfg.Darkness
	g.Fog = cfg.Fog
	g.ClassMode = cfg.ClassMode || cfg.Mode == MODE_DEFUSE
	g.NoRegen = cfg.NoRegen
	g.Orb = cfg.Orb
	g.Lives = cfg.Lives
	g.Nametags = !cfg.NoNametags
	g.GrenadeType = cfg.GrenadeType
	g.CustomLoadout = cfg.CustomLoadout
	if cfg.FragLim > 0 {
		g.FragLim = cfg.FragLim
	}
	if cfg.DefFragLim > 0 {
		g.DefFragLim = cfg.DefFragLim
	}
	if IsTeamMode(cfg.Mode) && len(cfg.BotTeams) > 0 {
		for _, t := range cfg.BotTeams {
			g.AddBot(t)
		}
		g.Bots = len(cfg.BotTeams)
	} else {
		for i := 0; i < cfg.Bots; i++ {
			if IsTeamMode(cfg.Mode) {
				g.AddBot(g.balancedTeam(-1))
			} else {
				g.AddBot(-1)
			}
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
	if IsTeamMode(g.Mode) && (team < 0 || team > 1) {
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
	if g.Mode == MODE_WAVES {
		team = 0
	}
	if g.Mode == MODE_DM {
		team = -1
	}
	a := &Actor{
		ID:         id,
		Name:       name,
		Team:       team,
		Color:      botColors[g.Rng.Intn(len(botColors))],
		Collar:     [3]byte{235, 235, 235},
		Flashlight: g.Flashlight,
		Class:      -1,
	}
	// limited lives: every actor starts with the match allowance
	a.LivesLeft = g.Lives
	g.Actors = append(g.Actors, a)
	if g.ClassMode {
		// class mode: start dead and wait for the player to pick a class
		a.MustPick = true
		a.HoldRespawn = true
		a.Alive = false
		a.Respawn = 0
		a.Pos = g.pickSpawn(a)
		a.MaxHealth = 100
		a.Health = 0
		a.Loadout = nil
		return a
	}
	g.spawnAt(a, g.pickSpawn(a))
	return a
}

// RequireClassPick puts an actor into the "pick a class to spawn" state.
func (g *Game) RequireClassPick(a *Actor) {
	if a == nil {
		return
	}
	a.MustPick = true
	a.HoldRespawn = true
	a.Alive = false
	a.Respawn = 0
	a.Health = 0
	a.Class = -1
	a.Loadout = nil
}

// RequireClassPickAll forces every human player to pick a class again
// (used when class mode is switched on mid-session).
func (g *Game) RequireClassPickAll() {
	for _, a := range g.Actors {
		if !a.IsBot {
			g.RequireClassPick(a)
		}
	}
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
	if IsTeamMode(g.Mode) && (team < 0 || team > 1) {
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
	if g.Mode == MODE_WAVES {
		team = 1
	}
	if g.Mode == MODE_DM {
		team = -1
	}
	b := &Actor{
		ID:         g.NextID,
		IsBot:      true,
		Alive:      true,
		Health:     100,
		Name:       pick,
		Color:      botColors[g.Rng.Intn(len(botColors))],
		Collar:     botColors[g.Rng.Intn(len(botColors))],
		Team:       team,
		Flashlight: g.Flashlight,
		Class:      -1,
	}
	if g.ClassMode {
		b.Class = g.Rng.Intn(len(Classes))
	}
	b.LivesLeft = g.Lives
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
	if !IsTeamMode(g.Mode) {
		return false
	}
	if team < 0 || team > 1 {
		return false
	}
	if a.Carrying != 0 {
		g.dropFlag(a)
	}
	// a bomb carrier who changes sides drops it where they stand
	if g.Mode == MODE_DEFUSE && g.Def.Bomb.State == BOMB_CARRIED && g.Def.Bomb.Carrier == a.ID {
		g.dropBomb(a)
	}
	a.Team = team
	if g.Mode == MODE_DEFUSE && a.Class >= 0 && !g.ClassPickable(team, a.Class) {
		// the old class belongs to the other side: reset to a legal one
		if picks := g.pickableClasses(team); len(picks) > 0 {
			a.Class = picks[0]
		}
		g.applyClass(a)
	}
	g.spawnAt(a, g.pickSpawn(a))
	return true
}

// SkinColor is the body colour: team colour in CTF/WAVES, own colour in DM.
func (g *Game) SkinColor(a *Actor) [3]byte {
	switch g.Mode {
	case MODE_CTF, MODE_TDM, MODE_DEFUSE:
		if a.Team == 0 {
			return [3]byte{220, 70, 70} // red
		}
		return [3]byte{70, 120, 230} // blue
	case MODE_WAVES:
		if a.IsBot {
			return [3]byte{200, 70, 60} // rat
		}
		return [3]byte{80, 200, 120} // human
	}
	return a.Color
}

func (g *Game) pickSpawn(a *Actor) Vec3 {
	// CTF: spawn on your own side of the map
	if IsTeamMode(g.Mode) && (a.Team == 0 || a.Team == 1) {
		own := g.World.RedBase
		if a.Team == 1 {
			own = g.World.BluBase
		}
		best := own
		bd := -1.0
		found := false
		for _, s := range g.World.Spawns {
			// a spawn belongs to the team whose base it is nearer to
			if s.Dist(own) > s.Dist(g.otherBase(a.Team)) {
				continue
			}
			found = true
			d := 1e9
			for _, o := range g.Actors {
				if o == a || !o.Alive || o.Team != a.Team {
					continue // only avoid teammates crowding
				}
				dd := s.Dist(o.Pos)
				if dd < d {
					d = dd
				}
			}
			// also prefer the spawn furthest from enemies
			for _, o := range g.Actors {
				if o == a || !o.Alive || o.Team == a.Team {
					continue
				}
				dd := s.Dist(o.Pos)
				if dd < d {
					d = dd * 0.5
				}
			}
			if d > bd {
				bd = d
				best = s
			}
		}
		if found {
			return best
		}
	}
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

// CaptureRadius is how close a carrier must get to their own flag to
// deposit the enemy flag: literally touching it (body radius is 0.42).
const CaptureRadius = 1.0

// otherBase returns the enemy base for a CTF team.
func (g *Game) otherBase(team int) Vec3 {
	if team == 0 {
		return g.World.BluBase
	}
	return g.World.RedBase
}

func (g *Game) spawnAt(a *Actor, p Vec3) {
	a.Pos = V3(p.X, p.Y, p.Z)
	a.Vel = Vec3{}
	a.Yaw = g.Rng.Float64() * math.Pi * 2
	a.Pitch = 0
	g.applyClass(a)
	if g.GrenadeType >= 0 && g.GrenadeType < NUM_GREN {
		a.GrenadeType = g.GrenadeType
	}
	a.Health = a.MaxHealth
	a.SinceHurt = 0
	a.RegenAcc = 0
	a.Alive = true
	a.OnGround = true
	a.Carrying = 0
	for i := range a.Cool {
		a.Cool[i] = 0
	}
	a.OrbCD = 0
	a.DashCD = 0
	a.GrenadeCD = 0
	a.GrenadeAmmo = GRENADE_MAX
	a.GrenadeRegen = 0
	a.RailStreak = 0
	a.RailFree = 0
	a.Blind = 0
	a.C4Weapon = a.Weapon
	a.Respawn = 0
	a.HoldRespawn = false
	a.BurstLeft = 0
	a.MustPick = false
	a.Sliding = false
	a.Slamming = false
	a.SlamLanded = false
	a.WallRun = false
	a.WallJumped = false
	a.WallLeft = false
	a.Coyote = 0
	a.JumpBuf = 0
	a.WallRoll = 0
	a.LastWallNormal = Vec3{}
	a.WallRunJustStarted = false
	a.WallJumpedNow = false
	a.JumpPress = false
	a.SlideT = 0
	a.SlideCD = 0
	a.BodyH = PH
	a.BodyR = PR
}

func (g *Game) respawn(a *Actor) {
	if g.ClassMode && a.IsBot {
		// bots pick a fresh class each spawn — from the classes their team
		// may actually use, so a defuse bot never ends up in a foreign class
		picks := g.pickableClasses(a.Team)
		if len(picks) > 0 {
			a.Class = picks[g.Rng.Intn(len(picks))]
		} else {
			a.Class = g.Rng.Intn(len(Classes))
		}
	}
	g.spawnAt(a, g.pickSpawn(a))
	// in class mode the class owns the weapon: never re-roll it out from
	// under the class (that is how a "SNIPER" ended up holding a machine gun)
	if a.IsBot && !g.ClassMode {
		if len(a.Loadout) > 1 {
			a.Weapon = a.Loadout[1+g.Rng.Intn(len(a.Loadout)-1)]
		} else {
			a.Weapon = a.Loadout[0]
		}
	}
}

// applyClass sets health, speed and loadout from the actor's class.
func (g *Game) applyClass(a *Actor) {
	cl := g.classList()
	if !g.ClassMode || a.Class < 0 || a.Class >= len(cl) {
		a.Class = -1
		a.SpeedMult = 1
		a.MaxHealth = 100
		if len(g.CustomLoadout) > 0 {
			a.Loadout = append([]int(nil), g.CustomLoadout...)
		} else {
			a.Loadout = StandardLoadout
		}
		if len(a.Loadout) > 0 && !g.hasWeapon(a, a.Weapon) {
			a.Weapon = a.Loadout[0]
		}
		return
	}
	c := cl[a.Class]
	a.SpeedMult = c.Speed
	a.MaxHealth = int(float64(100)*c.Health + 0.5)
	a.Loadout = []int{W_KNIFE, c.Weapon}
	a.Weapon = c.Weapon
}

// hasWeapon reports whether the actor's loadout contains weapon w.
func (g *Game) hasWeapon(a *Actor, w int) bool {
	for _, x := range a.Loadout {
		if x == w {
			return true
		}
	}
	return false
}

// PickClass assigns a class to an actor and (if dead) queues a respawn.
// In BOMB DEFUSE the class must be legal for the actor's team, and picking
// releases the round-start hold.
func (g *Game) PickClass(a *Actor, class int) {
	if a == nil || class < 0 || class >= len(g.classList()) {
		return
	}
	if g.Mode == MODE_DEFUSE && !g.ClassPickable(a.Team, class) {
		return
	}
	a.Class = class
	g.applyClass(a)
	a.MustPick = false
	a.HoldRespawn = false
	if g.Mode == MODE_DEFUSE {
		// defuse has no respawn timer: the round-start pick revives you.
		// A dead player does NOT come back mid-round — they spectate.
		if !a.Alive && a.MustPick {
			g.spawnAt(a, a.Pos)
		} else if a.Alive {
			a.Health = a.MaxHealth
		}
		return
	}
	if !a.Alive {
		a.Respawn = 0
	} else {
		// alive: top up health to the new class max and switch weapon
		a.Health = a.MaxHealth
	}
}

// friendlyFire reports whether damage from by to t must be ignored: in a
// team mode you cannot hurt your own side.
func (g *Game) friendlyFire(by, t *Actor) bool {
	if by == nil || t == nil || by == t {
		return false
	}
	if !IsTeamMode(g.Mode) {
		return false
	}
	return by.Team == t.Team
}

func (g *Game) damage(t *Actor, dmg int, by *Actor) {
	if g.friendlyFire(by, t) {
		return
	}
	if !t.Alive {
		return
	}
	// defuse tank classes soak a third of every hit
	if g.abilityOf(t) == ABIL_ARMOR {
		dmg = int(float64(dmg)*ArmorScale + 0.5)
		if dmg < 1 {
			dmg = 1
		}
	}
	t.Health -= dmg
	t.HurtFlash = 0.25
	t.SinceHurt = 0
	// remember who shot us and from where, even through walls
	if by != nil && by != t {
		t.LastHit = true
		t.LastHitBy = by.ID
		t.LastHitPos = by.Pos
		t.LastHitT = g.Time
		if t.IsBot {
			// a hit is a contact report: tell the rest of the team
			g.reportIntel(t.Team, by.Pos, t.ID)
		}
	}
	t.RegenAcc = 0
	g.emit("hurt", t.Pos, t.ID)
	// The client's local prediction (NoSim) must not show a hit marker: only
	// the server decides whether the hit registered, so an unconfirmed
	// predicted hit can never look like a real one.
	if by != nil && by != t && !g.NoSim {
		if g.Player == nil && !by.IsBot {
			// server: tell the shooter's client the hit is confirmed
			g.emit("hitmark", t.Pos, by.ID)
		}
	}
	// the local player landing a hit: hit marker + combo counter (grenades too)
	if g.Player != nil && by == g.Player && by != t && !g.NoSim {
		g.HitMark = 0.18
		if g.HitComboT > 0 {
			g.HitCombo++
		} else {
			g.HitCombo = 1
		}
		g.HitComboT = 1.6
		g.emit("hitmark", t.Pos, by.ID)
	}
	if t.Health <= 0 {
		t.Health = 0
		t.Alive = false
		t.Deaths++
		t.Respawn = 2.0
		g.onDeath(t)
		if by != nil && by != t {
			by.Frags++
			g.Feed = append(g.Feed, FeedMsg{Text: by.Name + "  >>  " + t.Name, Life: 4.0})
			g.emit("kill", t.Pos, by.ID)
		}
		// suicide: lose a frag
		if by == t {
			t.Frags--
			g.Feed = append(g.Feed, FeedMsg{Text: t.Name + "  >>  THEMSELVES", Life: 4.0})
		}
		g.emit("death", t.Pos, t.ID)
		g.dropC4(t)
		if t.Carrying != 0 {
			g.dropFlag(t)
		}
		if g.Mode == MODE_DM && by != nil && by != t && by.Frags >= g.FragLim {
			g.Over = true
			g.Winner = by.Name + " WINS"
		}
		// TDM: a kill scores for the killer's team
		if g.Mode == MODE_TDM && by != nil && by != t && by.Team != t.Team {
			if by.Team == 0 || by.Team == 1 {
				g.Scores[by.Team]++
				g.ScoreFlash = 1.4
				g.ScoreTeam = by.Team
				if g.Scores[by.Team] >= g.FragLim {
					g.Over = true
					if by.Team == 0 {
						g.Winner = "RED WINS"
					} else {
						g.Winner = "BLUE WINS"
					}
				}
			}
		}
		if t == g.Player {
			g.setMsg("YOU DIED")
		}
	}
}

// hitscan casts a ray, hitting the nearest actor.
func (g *Game) hitscan(shooter *Actor, dir Vec3, dmg int, w *WeaponDef) bool {
	return g.hitscanRange(shooter, dir, dmg, 200.0)
}

// MeleeRange is how far the knife reaches.
const MeleeRange = 3.8

// meleeSwing sweeps a short cone in front of the shooter and hits the
// nearest target inside it (a swing, not a single ray).
func (g *Game) meleeSwing(a *Actor, dir Vec3, dmg int) bool {
	o := a.eyePos()
	// build a small fan of directions around the aim vector
	var perp Vec3
	if math.Abs(dir.Z) < 0.9 {
		perp = V3(-dir.Y, dir.X, 0).Norm()
	} else {
		perp = V3(1, 0, 0).Cross(dir).Norm()
	}
	perp2 := dir.Cross(perp).Norm()
	const spread = 0.16
	offsets := [][2]float64{{0, 0}, {spread, 0}, {-spread, 0}, {0, spread * 0.6}, {0, -spread * 0.6}}
	var best *Actor
	bestT := MeleeRange
	for _, off := range offsets {
		d := dir.Add(perp.Mul(off[0])).Add(perp2.Mul(off[1])).Norm()
		for _, v := range g.Actors {
			if v == a || !v.Alive {
				continue
			}
			if IsTeamMode(g.Mode) && a != nil && v.Team == a.Team {
				continue
			}
			if g.Mode == MODE_WAVES && a.IsBot && v.IsBot {
				continue
			}
			mn, mx := v.aabb()
			mn = mn.Sub(V3(0.12, 0.12, 0))
			mx = mx.Add(V3(0.12, 0.12, 0))
			if t, _, ok := rayBox(o, d, &Box{Min: mn, Max: mx}, bestT); ok && t < bestT {
				bestT = t
				best = v
			}
		}
	}
	// wall check: don't stab through walls
	tw, _, hitW := g.World.rayWorld(o, dir, bestT)
	if hitW && tw < bestT {
		g.impact(o.Add(dir.Mul(tw)), 6, [3]byte{255, 230, 190})
		return false
	}
	if best != nil {
		end := o.Add(dir.Mul(bestT))
		g.damage(best, dmg, a)
		g.emit("thwack", end, a.ID)
		g.impact(end, 22, [3]byte{255, 235, 200})
		g.beamOwner(o, end, [3]byte{255, 255, 240}, 0.07, a.ID)
		g.puff(end, [3]byte{255, 90, 70})
		return true
	}
	return false
}

// hitscanRange is hitscan with a maximum range (melee).
func (g *Game) hitscanRange(shooter *Actor, dir Vec3, dmg int, maxRange float64) bool {
	o := shooter.eyePos()
	maxT := maxRange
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
		if IsTeamMode(g.Mode) && a.Team == shooter.Team {
			continue
		}
		if g.Mode == MODE_WAVES && shooter.IsBot && a.IsBot {
			continue // rats don't shoot each other
		}
		mn, mx := a.aabb()
		mn = mn.Sub(V3(0.12, 0.12, 0))
		mx = mx.Add(V3(0.12, 0.12, 0))
		t, _, ok := rayBox(o, dir, &Box{Min: mn, Max: mx}, bestT)
		if ok && t < bestT {
			bestT = t
			victim = a
		}
	}
	end := o.Add(dir.Mul(bestT))
	melee := maxRange <= 3.5
	if victim != nil {
		g.damage(victim, dmg, shooter)
		if melee {
			// melee hit: a chunky slash burst and a thwack sound
			g.emit("thwack", end, shooter.ID)
			g.impact(end, 22, [3]byte{255, 235, 200})
			g.beamOwner(o, end, [3]byte{255, 255, 240}, 0.07, shooter.ID)
		} else if dmg >= 1000 {
			g.beamOwner(o, end, [3]byte{120, 255, 160}, 0.25, shooter.ID)
			g.impact(end, 18, [3]byte{140, 255, 180})
		} else {
			g.beamOwner(o, end, [3]byte{255, 240, 160}, 0.08, shooter.ID)
			g.impact(end, 10, [3]byte{255, 170, 90})
		}
		g.puff(end, [3]byte{255, 90, 70})
		return true
	}
	if hitW {
		if melee {
			g.impact(end, 6, [3]byte{255, 230, 190})
		} else {
			g.beamOwner(o, end, [3]byte{255, 235, 170}, 0.05, shooter.ID)
			g.impact(end, 8, [3]byte{255, 230, 150})
		}
	}
	if dmg >= 1000 {
		g.beamOwner(o, end, [3]byte{120, 255, 160}, 0.25, shooter.ID)
	}
	return false
}

// impact bursts a cone of sparks off a surface.
func (g *Game) impact(p Vec3, n int, c [3]byte) {
	for i := 0; i < n; i++ {
		v := V3(g.Rng.Float64()*2-1, g.Rng.Float64()*2-1, g.Rng.Float64()*2-1).Norm().Mul(3 + g.Rng.Float64()*9)
		g.Parts = append(g.Parts, &Particle{
			Pos: p, Vel: v, Life: 0.28 + g.Rng.Float64()*0.2, Max: 0.48,
			Color: c, Size: 0.10 + g.Rng.Float64()*0.06,
		})
	}
}

// puff adds a short-lived expanding flash sprite (used on hits and explosions).
func (g *Game) puff(p Vec3, c [3]byte) {
	g.Parts = append(g.Parts, &Particle{
		Pos: p, Vel: Vec3{}, Life: 0.12, Max: 0.12, Color: c, Size: 0.55,
	})
}

func (g *Game) beam(a, b Vec3, c [3]byte, life float64) {
	g.Beams = append(g.Beams, &Beam{A: a, B: b, Life: life, Max: life, Color: c})
}

// beamOwner is beam() with the firing actor recorded.
func (g *Game) beamOwner(a, b Vec3, c [3]byte, life float64, owner int) {
	g.Beams = append(g.Beams, &Beam{A: a, B: b, Life: life, Max: life, Color: c, Owner: owner})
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

// scatterDir perturbs dir by a random angle up to err radians.
func (g *Game) scatterDir(dir Vec3, err float64) Vec3 {
	// pick a random direction perpendicular to dir
	var perp Vec3
	if math.Abs(dir.Z) < 0.9 {
		perp = V3(-dir.Y, dir.X, 0).Norm()
	} else {
		perp = V3(1, 0, 0).Cross(dir).Norm()
	}
	perp2 := dir.Cross(perp).Norm()
	ang := (g.Rng.Float64()*2 - 1) * err
	roll := g.Rng.Float64() * 2 * math.Pi
	off := perp.Mul(math.Cos(roll)).Add(perp2.Mul(math.Sin(roll))).Mul(math.Tan(ang))
	return dir.Add(off).Norm()
}

// fireShot fires one projectile/pellet spread for the actor's current
// weapon. It does no cooldown bookkeeping (see fireWeapon / stepBurst).
// fireShot fires one shot and reports whether it hit an actor.
func (g *Game) fireShot(a *Actor, dir Vec3, err float64) bool {
	w := &Weapons[a.Weapon]
	a.Recoil = 1
	a.Muzzle = 0.075
	switch a.Weapon {
	case W_RAIL:
		a.Muzzle = 0.14
		g.emit("rail", a.Pos, a.ID)
	case W_SHOTGUN, W_DBLBARREL:
		a.Muzzle = 0.11
		g.emit("shotgun", a.Pos, a.ID)
	case W_MGUN, W_AR:
		g.emit("mgun", a.Pos, a.ID)
	case W_KNIFE:
		g.emit("knife", a.Pos, a.ID)
	case W_ROCKET, W_STICKY, W_MOLOTOV:
		g.emit("launch", a.Pos, a.ID)
	case W_BOW, W_KNIVES:
		g.emit("bow", a.Pos, a.ID)
	}
	if err > 0 {
		dir = g.scatterDir(dir, err)
	}
	switch w.Kind {
	case WK_MELEE:
		return g.meleeSwing(a, dir, w.Damage)
	case WK_ROCKET, WK_ARROW, WK_THROW, WK_STICKY, WK_MOLOTOV:
		gr := &Grenade{
			Pos:    a.eyePos().Add(dir.Mul(0.6)),
			Vel:    dir.Mul(w.Speed).Add(a.Vel.Mul(0.35)),
			Fuse:   6.0,
			Owner:  a,
			Kind:   w.Kind,
			Damage: w.Damage,
			Radius: w.Radius,
		}
		switch w.Kind {
		case WK_STICKY:
			gr.Fuse = 2.2
		case WK_MOLOTOV:
			gr.Fuse = 1.6
		case WK_ARROW:
			gr.Fuse = 4.0
		case WK_THROW:
			gr.Fuse = 1.6
		}
		g.Grenades = append(g.Grenades, gr)
		return false
	}
	if w.Pellets <= 1 {
		return g.hitscan(a, dir, w.Damage, w)
	}
	hitAny := false
	for i := 0; i < w.Pellets; i++ {
		d := dir
		if w.Spread > 0 {
			if err > 0 {
				d = g.scatterDir(d, w.Spread)
			} else {
				d = V3(
					dir.X+(g.Rng.Float64()-0.5)*w.Spread*2,
					dir.Y+(g.Rng.Float64()-0.5)*w.Spread*2,
					dir.Z+(g.Rng.Float64()-0.5)*w.Spread*2,
				).Norm()
			}
		}
		if g.hitscan(a, d, w.Damage, nil) {
			hitAny = true
		}
	}
	return hitAny
}

// fireWeapon starts a trigger pull: fires the first shot and schedules any
// burst shots, then sets the cooldown.
func (g *Game) fireWeapon(a *Actor) {
	if a.Cool[a.Weapon] > 0 {
		return
	}
	w := &Weapons[a.Weapon]
	if a.Weapon == W_RAIL {
		g.fireRail(a, a.aimDir(), 0, w)
		return
	}
	g.fireShot(a, a.aimDir(), 0)
	if w.Burst > 1 {
		a.BurstLeft = w.Burst - 1
		a.Cool[a.Weapon] = w.BurstDelay
	} else {
		a.BurstLeft = 0
		a.Cool[a.Weapon] = w.CD
	}
}

// fireRail fires the instagib and applies the streak rule: a hit banks free
// shots (1, 2, 3, then 4 max); a miss clears everything. A free shot fires
// with a tiny delay instead of the full 2 s cooldown.
func (g *Game) fireRail(a *Actor, dir Vec3, err float64, w *WeaponDef) {
	free := a.RailFree > 0
	hit := g.fireShot(a, dir, err)
	if free {
		a.RailFree--
	}
	if a.RailStreak >= RAIL_MAX_STREAK {
		// Golden state: once the streak is maxed a miss no longer resets it.
		// The banked shots are still consumed one per shot; a hit refreshes
		// the bank back to full. When the bank hits 0 the golden state ends
		// and a fresh combo must be built from scratch.
		if hit {
			a.RailFree = RAIL_MAX_STREAK
		}
		if a.RailFree <= 0 {
			a.RailStreak = 0
		}
	} else if hit {
		a.RailStreak++
		if a.RailStreak > RAIL_MAX_STREAK {
			a.RailStreak = RAIL_MAX_STREAK
		}
		a.RailFree = a.RailStreak
	} else {
		a.RailStreak = 0
		a.RailFree = 0
	}
	if free {
		a.Cool[a.Weapon] = RAIL_FREE_CD
	} else {
		a.Cool[a.Weapon] = w.CD
	}
}

// fireWeaponScattered is fireWeapon with a random aim error (bot aim).
func (g *Game) fireWeaponScattered(a *Actor, err float64) {
	if err <= 0 {
		g.fireWeapon(a)
		return
	}
	if a.Cool[a.Weapon] > 0 {
		return
	}
	w := &Weapons[a.Weapon]
	if a.Weapon == W_RAIL {
		g.fireRail(a, a.aimDir(), err, w)
		return
	}
	g.fireShot(a, a.aimDir(), err)
	if w.Burst > 1 {
		a.BurstLeft = w.Burst - 1
		a.Cool[a.Weapon] = w.BurstDelay
	} else {
		a.BurstLeft = 0
		a.Cool[a.Weapon] = w.CD
	}
}

// stepBurst fires any pending burst shots once the short delay elapses.
func (g *Game) stepBurst(a *Actor, dt float64) {
	if a.BurstLeft <= 0 || a.Cool[a.Weapon] > 0 {
		return
	}
	w := &Weapons[a.Weapon]
	a.BurstLeft--
	err := 0.0
	if a.IsBot {
		err = Skills[g.Difficulty].AimError
	}
	g.fireShot(a, a.aimDir(), err)
	if a.BurstLeft > 0 {
		a.Cool[a.Weapon] = w.BurstDelay
	} else {
		a.Cool[a.Weapon] = w.CD
	}
}

func (g *Game) fireOrb(a *Actor) {
	if !g.Orb || a.OrbCD > 0 {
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

// OrbImpactAt is the exported orb impact entry point.
func (g *Game) OrbImpactAt(p Vec3) { g.orbImpact(p) }

// orbImpact applies a radial push (no damage) away from the impact point.
func (g *Game) orbImpact(p Vec3) {
	g.emit("orbhit", p, 0)
	g.addLight(p.Add(V3(0, 0, 0.4)), 16, 2.6, 0.9, [3]byte{140, 210, 255})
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
// StepPlayer applies one tick of input. It reports whether a weapon shot
// actually happened this tick (used for view recoil).
func (g *Game) StepPlayer(a *Actor, in Input, dt float64) bool {
	if !a.Alive {
		return false
	}
	a.Use = in.Use

	if g.Mode == MODE_DEFUSE {
		if a.MustPick {
			// still choosing a class: frozen, no input accepted
			a.Yaw = in.Yaw
			a.Pitch = clamp(in.Pitch, -1.5, 1.5)
			return false
		}
		// drop the bomb on the drop key
		if in.Drop && g.Def.Bomb.State == BOMB_CARRIED && g.Def.Bomb.Carrier == a.ID {
			g.dropBomb(a)
		}

	}
	if g.Mode == MODE_DEFUSE && g.Def.Phase != DEF_LIVE {
		// freeze / round over: look only, no movement or shooting
		a.Yaw = in.Yaw
		a.Pitch = clamp(in.Pitch, -1.5, 1.5)
		return false
	}
	a.Yaw = in.Yaw
	a.Pitch = clamp(in.Pitch, -1.5, 1.5)
	a.JumpPress = in.JumpPress
	if in.Weapon >= 0 && in.Weapon < NUMW && !g.C4Locked(a) {
		a.Weapon = in.Weapon
	}
	if in.GrenadeType >= 0 && in.GrenadeType < NUM_GREN {
		if g.GrenadeType < 0 {
			a.GrenadeType = in.GrenadeType
		}
	}
	wish := V3(in.WishX, in.WishY, 0)
	if wish.Len() > 0.01 {
		wish = wish.Norm()
	}
	if in.Slide {
		if a.OnGround {
			if !a.Sliding {
				a.startSlide(wish)
			}
		} else if !a.Slamming {
			a.startSlam()
		}
	} else {
		a.ReleaseSlide(g.World)
	}
	StepActor(a, g.World, wish, in.Jump, dt)
	if a.WallJumpedNow {
		g.emit("walljump", a.Pos, a.ID)
	}
	if a.SlamLanded {
		a.SlamLanded = false
		g.emit("slam", a.Pos, a.ID)
		g.impact(a.Pos.Add(V3(0, 0, 0.1)), 18, [3]byte{220, 220, 230})
	}
	// no dashing while sliding
	if in.Dash && a.DashCD <= 0 && !a.Sliding {
		f := a.facing()
		// heavy classes get a shorter shove and a longer wait between dashes
		w := a.weightOf()
		imp := 19 * (1 - 0.7*w)
		if imp < 0 {
			imp = 0
		}
		a.Vel = a.Vel.Add(f.Mul(imp))
		if a.Vel.Z < 1.2 {
			a.Vel.Z = 1.2
		}
		a.DashCD = 0.75 * (1 + 1.1*w)
		a.OnGround = false
	}
	locked := g.C4Locked(a)
	if locked {
		// hold the current weapon: only the detonator works
		a.Weapon = a.C4Weapon
	}
	fired := false
	if in.Fire && a.Cool[a.Weapon] <= 0 && !locked {
		g.fireWeapon(a)
		fired = true
	}
	if in.Orb {
		g.fireOrb(a)
	}
	if in.Grenade {
		g.fireGrenade(a)
	}
	if in.Flashlight && g.Flashlight {
		// the torch can only be toggled while flashlight mode is on
		a.Flashlight = !a.Flashlight
		g.emit("flashlight", a.Pos, a.ID)
	}
	return fired
}

// fireGrenade throws the actor's grenade type. For C4 the same key detonates
// a planted charge (and the actor cannot use other weapons while it is armed).
func (g *Game) fireGrenade(a *Actor) {
	if a.GrenadeType == GREN_C4 {
		if armed := g.armedC4(a); armed != nil {
			armed.Detonate = true
			a.GrenadeCD = 0.4
			return
		}
	}
	if a.GrenadeCD > 0 || a.GrenadeAmmo <= 0 {
		return
	}
	wasFull := a.GrenadeAmmo == GRENADE_MAX
	a.GrenadeAmmo--
	if wasFull {
		a.GrenadeRegen = 0 // the 7 s recharge starts from this throw
	}
	a.GrenadeCD = GRENADE_THROW_CD
	g.emit("throw", a.Pos, a.ID)
	d := a.aimDir()
	pos := a.eyePos().Add(d.Mul(0.5))
	vel := d.Mul(17).Add(a.Vel.Mul(0.5))
	switch a.GrenadeType {
	case GREN_STICKY:
		g.Grenades = append(g.Grenades, &Grenade{
			Pos: pos, Vel: vel, Fuse: 2.2, Owner: a,
			Kind: WK_STICKY, Damage: int(GREN_STICKY_DAMAGE), Radius: GREN_STICKY_RADIUS,
		})
	case GREN_MOLOTOV:
		g.Grenades = append(g.Grenades, &Grenade{
			Pos: pos, Vel: vel, Fuse: 1.6, Owner: a,
			Kind: WK_MOLOTOV, Damage: int(GREN_MOLOTOV_DAMAGE), Radius: GREN_MOLOTOV_RADIUS,
		})
	case GREN_FLASH:
		g.Grenades = append(g.Grenades, &Grenade{
			Pos: pos, Vel: vel, Fuse: 1.5, Owner: a,
			Kind: WK_FLASH, Damage: 0, Radius: GREN_FLASH_RADIUS,
		})
	case GREN_SMOKE:
		g.Grenades = append(g.Grenades, &Grenade{
			Pos: pos, Vel: vel, Fuse: 1.3, Owner: a,
			Kind: WK_SMOKE, Damage: 0, Radius: GREN_SMOKE_RADIUS,
		})
	case GREN_C4:
		// sticks where it lands; no fuse — detonated by its owner
		a.C4Weapon = a.Weapon
		g.Grenades = append(g.Grenades, &Grenade{
			Pos: pos, Vel: vel, Fuse: 1e9, Owner: a,
			Kind: WK_STICKY, Damage: int(GREN_C4_DAMAGE), Radius: GREN_C4_RADIUS,
			C4: true,
		})
	default: // GREN_FRAG
		g.Grenades = append(g.Grenades, &Grenade{
			Pos: pos, Vel: vel, Fuse: 2.1, Owner: a,
			Kind: WK_FRAG, Damage: int(GREN_DAMAGE), Radius: GREN_RADIUS,
		})
	}
}

// armedC4 returns the actor's planted C4 charge, if any.
func (g *Game) armedC4(a *Actor) *Grenade {
	for _, gr := range g.Grenades {
		if gr.C4 && gr.Armed && gr.Owner == a {
			return gr
		}
	}
	return nil
}

// dropC4 removes any C4 charge owned by the actor (on death/respawn).
func (g *Game) dropC4(a *Actor) {
	out := g.Grenades[:0]
	for _, gr := range g.Grenades {
		if gr.C4 && gr.Owner == a {
			continue
		}
		out = append(out, gr)
	}
	g.Grenades = out
}

// C4Locked reports whether an actor is holding an armed C4 (cannot use other
// weapons until it is detonated).
func (g *Game) C4Locked(a *Actor) bool { return g.armedC4(a) != nil }

// ExplodeGrenade is the exported entry point used by tests/tools.
func (g *Game) ExplodeGrenade(p Vec3, owner *Actor) { g.explodeGrenade(p, owner) }

// explodeGrenade damages and pushes everything near p.
func (g *Game) explodeGrenade(p Vec3, owner *Actor) {
	g.explodeAt(p, owner, GREN_RADIUS, GREN_DAMAGE)
}

// explodeAt is a radius-damage blast with visuals, shake and knockback.
func (g *Game) explodeAt(p Vec3, owner *Actor, radius, damage float64) {
	g.emit("explode", p, 0)
	g.Shake = 1.0
	g.addLight(p.Add(V3(0, 0, 0.5)), 24, 3.4, 1.2, [3]byte{255, 200, 120})
	g.Parts = append(g.Parts,
		&Particle{Pos: p, Vel: Vec3{}, Life: 0.22, Max: 0.22, Color: [3]byte{255, 250, 220}, Size: 3.2},
		&Particle{Pos: p, Vel: Vec3{}, Life: 0.34, Max: 0.34, Color: [3]byte{255, 150, 60}, Size: 4.6},
		&Particle{Pos: p, Vel: Vec3{}, Life: 0.5, Max: 0.5, Color: [3]byte{120, 60, 30}, Size: 6.0},
	)
	for i := 0; i < 48; i++ {
		v := V3(g.Rng.Float64()*2-1, g.Rng.Float64()*2-1, g.Rng.Float64()*2-1).Norm().Mul(6 + g.Rng.Float64()*16)
		g.Parts = append(g.Parts, &Particle{
			Pos: p, Vel: v, Life: 0.5 + g.Rng.Float64()*0.5, Max: 1.0,
			Color: [3]byte{255, 190, 80}, Size: 0.16 + g.Rng.Float64()*0.12,
		})
	}
	for i := 0; i < 20; i++ {
		ang := float64(i) / 20 * 2 * math.Pi
		dir := V3(math.Cos(ang), math.Sin(ang), 0.15)
		g.Parts = append(g.Parts, &Particle{
			Pos: p, Vel: dir.Mul(22), Life: 0.35, Max: 0.35,
			Color: [3]byte{255, 120, 60}, Size: 0.5,
		})
	}
	for _, a := range g.Actors {
		if !a.Alive {
			continue
		}
		mn, mx := a.aabb()
		cp := V3(clamp(p.X, mn.X, mx.X), clamp(p.Y, mn.Y, mx.Y), clamp(p.Z, mn.Z, mx.Z))
		d := cp.Sub(p)
		dist := d.Len()
		if dist > radius {
			continue
		}
		f := 1 - dist/radius
		dmg := int(damage*f + 0.5)
		if dmg > 0 && !g.friendlyFire(owner, a) {
			by := owner
			if g.Mode == MODE_WAVES && a.IsBot && owner != nil && owner.IsBot {
				by = nil
			}
			g.damage(a, dmg, by)
		}
		dir := d.Norm()
		if dist < 0.05 {
			dir = V3(0, 0, 1)
		}
		dir.Z = math.Max(dir.Z, 0.35)
		dir = dir.Norm()
		a.Vel = a.Vel.Add(dir.Mul(14 * f))
		a.OnGround = false
	}
}

func (g *Game) updateGrenades(dt float64) {
	n := g.Grenades[:0]
	for _, gr := range g.Grenades {
		gr.Blink += dt
		if gr.Detonate {
			g.explodeAt(gr.Pos, gr.Owner, gr.Radius, float64(gr.Damage))
			continue
		}
		if gr.C4 && gr.Stuck {
			// planted: armed and waiting for the owner to detonate it
			gr.Armed = true
			n = append(n, gr)
			continue
		}
		gr.Fuse -= dt
		if gr.Stuck {
			if gr.Fuse <= 0 {
				g.explodeAt(gr.Pos, gr.Owner, gr.Radius, 100)
				continue
			}
			n = append(n, gr)
			continue
		}
		if gr.Fuse <= 0 {
			if gr.Kind == WK_FLASH {
				g.flashAt(gr.Pos, gr.Owner, gr.Radius)
				continue
			}
			if gr.Kind == WK_SMOKE {
				g.smokeAt(gr.Pos, gr.Radius)
				continue
			}
			g.projectileExpire(gr)
			continue
		}
		// gravity per projectile kind
		switch gr.Kind {
		case WK_ROCKET, WK_THROW:
			// flies straight
		case WK_ARROW:
			gr.Vel.Z -= GRAV * 0.25 * dt
		default:
			gr.Vel.Z -= GRAV * 0.85 * dt
		}
		step := gr.Vel.Mul(dt)
		dist := step.Len()
		if dist > 1e-6 {
			dir := step.Mul(1 / dist)
			// projectile hitting an actor (frag grenades pass through)
			if gr.Kind != WK_FRAG {
				if v := g.rayActor(gr.Owner, gr.Pos, dir, dist+0.15); v != nil {
					g.projectileHitActor(gr, v)
					continue
				}
			}
			t, nrm, ok := g.World.rayWorld(gr.Pos, dir, dist+0.05)
			if ok {
				hit := gr.Pos.Add(dir.Mul(math.Max(t-0.05, 0)))
				switch gr.Kind {
				case WK_ROCKET:
					g.explodeAt(hit, gr.Owner, gr.Radius, float64(gr.Damage))
					continue
				case WK_ARROW, WK_THROW:
					g.impact(hit, 5, [3]byte{255, 220, 150})
					continue
				case WK_STICKY:
					gr.Pos = hit.Add(nrm.Mul(0.06))
					gr.Vel = Vec3{}
					gr.Stuck = true
					gr.Fuse = 1.5
					n = append(n, gr)
					continue
				case WK_MOLOTOV:
					g.spawnFire(hit, gr.Owner, gr.Radius)
					continue
				case WK_SMOKE:
					g.smokeAt(hit, gr.Radius)
					continue
				}
				// frag grenade: bounce
				vn := gr.Vel.Dot(nrm)
				gr.Vel = gr.Vel.Sub(nrm.Mul(2 * vn)).Mul(0.55)
				gr.Pos = hit.Add(nrm.Mul(0.06))
				if gr.Vel.Len() < 1.5 {
					gr.Vel = Vec3{}
				}
				n = append(n, gr)
				continue
			}
		}
		gr.Pos = gr.Pos.Add(step)
		n = append(n, gr)
	}
	g.Grenades = n
}

// updateFires ticks burning areas (molotov) and damages anyone standing in them.
func (g *Game) updateFires(dt float64) {
	n := g.Fires[:0]
	for _, f := range g.Fires {
		f.Life -= dt
		if f.Life <= 0 {
			continue
		}
		f.Tick -= dt
		if f.Tick <= 0 {
			f.Tick = 0.25
			for _, a := range g.Actors {
				if !a.Alive {
					continue
				}
				d := a.Pos.Sub(f.Pos)
				if d.X*d.X+d.Y*d.Y < f.Radius*f.Radius && a.Pos.Z < f.Pos.Z+2.2 {
					if g.friendlyFire(f.Owner, a) {
						continue
					}
					by := f.Owner
					if g.Mode == MODE_WAVES && a.IsBot && f.Owner != nil && f.Owner.IsBot {
						by = nil
					}
					g.damage(a, 5, by)
				}
			}
		}
		n = append(n, f)
	}
	g.Fires = n
}

// Update advances the world: respawns, timers, bots, orbs, flags, waves, effects.
// Human player movement is applied separately (StepPlayer) before calling this.
func (g *Game) Update(dt float64) {
	g.Time += dt
	if g.ScoreFlash > 0 {
		g.ScoreFlash -= dt
	}
	if g.Shake > 0 {
		g.Shake -= dt * 3.5
		if g.Shake < 0 {
			g.Shake = 0
		}
	}
	if g.MsgT > 0 {
		g.MsgT -= dt
	}
	if g.HitMark > 0 {
		g.HitMark -= dt
	}
	if g.HitComboT > 0 {
		g.HitComboT -= dt
		if g.HitComboT <= 0 {
			g.HitCombo = 0
		}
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
		if a.GrenadeCD > 0 {
			a.GrenadeCD -= dt
		}
		// grenade charges regenerate one at a time
		if a.GrenadeAmmo < GRENADE_MAX {
			a.GrenadeRegen += dt
			if a.GrenadeRegen >= GRENADE_REGEN {
				a.GrenadeRegen -= GRENADE_REGEN
				a.GrenadeAmmo++
				if a.GrenadeAmmo > GRENADE_MAX {
					a.GrenadeAmmo = GRENADE_MAX
				}
			}
		} else {
			a.GrenadeRegen = 0
		}
		g.stepBurst(a, dt)
		if a.HurtFlash > 0 {
			a.HurtFlash -= dt
		}
		if a.Blind > 0 {
			a.Blind -= dt
			if a.Blind < 0 {
				a.Blind = 0
			}
		}
		// health regeneration: wait a pause after the last hit, then tick up
		if a.Alive {
			a.SinceHurt += dt
			if !g.NoRegen && a.SinceHurt >= RegenDelay && a.Health < a.MaxHealth {
				// accumulate fractional HP so the rate is honoured exactly
				a.RegenAcc += RegenRate * dt
				if a.RegenAcc >= 1 {
					add := int(a.RegenAcc)
					a.RegenAcc -= float64(add)
					a.Health += add
					if a.Health > a.MaxHealth {
						a.Health = a.MaxHealth
					}
				}
			} else if a.Health >= a.MaxHealth {
				a.RegenAcc = 0
			}
		}
		if a.Recoil > 0 {
			a.Recoil -= dt * 7
			if a.Recoil < 0 {
				a.Recoil = 0
			}
		}
		if a.Muzzle > 0 {
			a.Muzzle -= dt
		}
		if !a.Alive && !g.NoSim && !a.HoldRespawn && g.Mode != MODE_DEFUSE {
			a.Respawn -= dt
			if a.Respawn <= 0 {
				switch {
				case g.Mode == MODE_WAVES && a.IsBot:
					// wave rats are gone for good once killed
					a.Dead = true
				case a.Out:
					// limited lives: eliminated, no more respawns
					a.Dead = true
				default:
					g.respawn(a)
				}
			}
		}
	}
	// drop wave rats that finished dying
	if g.Mode == MODE_WAVES {
		keep := g.Actors[:0]
		for _, a := range g.Actors {
			if !a.Dead {
				keep = append(keep, a)
			}
		}
		g.Actors = keep
	}
	if !g.NoSim {
		for _, a := range g.Actors {
			g.checkVoid(a)
		}
		for _, a := range g.Actors {
			if a.IsBot && a.Alive {
				g.updateBot(a, dt)
			}
		}
		g.updateOrbs(dt)
		g.updateGrenades(dt)
		g.updateFires(dt)
		g.updateSmokes(dt)
		nl := g.Lights[:0]
		for _, L := range g.Lights {
			L.Life -= dt
			if L.Life > 0 {
				nl = append(nl, L)
			}
		}
		g.Lights = nl
		g.updateFlags(dt)
		g.updateWaves(dt)
		if g.Mode == MODE_DEFUSE {
			g.updateDefuse(dt)
		}
		if g.Lives > 0 && (g.Mode == MODE_DM || g.Mode == MODE_TDM) {
			g.checkLivesWin()
		}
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

// VoidDepth is how far below the map's lowest floor an actor must fall
// before the void claims them.
const VoidDepth = 10.0

// checkVoid kills any actor that has fallen out of the arena.
func (g *Game) checkVoid(a *Actor) {
	if !a.Alive || a.Dead {
		return
	}
	if a.Pos.Z > g.World.VoidZ() {
		return
	}
	g.voidKill(a)
}

// onDeath spends one of the actor's lives. When the allowance runs out the
// actor is out of the match: no more respawns, and in a limited-lives match
// the elimination can decide the game.
func (g *Game) onDeath(a *Actor) {
	if a == nil || g.Lives <= 0 {
		return
	}
	if a.LivesLeft > 0 {
		a.LivesLeft--
	}
	if a.LivesLeft <= 0 {
		a.Out = true
		a.Respawn = 0
	}
}

// checkLivesWin ends a limited-lives match when only one side is left.
func (g *Game) checkLivesWin() {
	if g.Over {
		return
	}
	if g.Mode == MODE_TDM {
		r, b := g.aliveWithLives(0), g.aliveWithLives(1)
		switch {
		case r == 0 && b == 0:
			g.Over = true
			g.Winner = "DRAW"
		case r == 0:
			g.Over = true
			g.Winner = "BLUE WINS"
		case b == 0:
			g.Over = true
			g.Winner = "RED WINS"
		}
		return
	}
	if g.Mode == MODE_DM {
		var last *Actor
		n := 0
		for _, a := range g.Actors {
			if a.Out || a.Dead {
				continue
			}
			if a.Alive || a.LivesLeft > 0 {
				n++
				last = a
			}
		}
		if n <= 1 {
			g.Over = true
			if last != nil {
				g.Winner = last.Name + " WINS"
			} else {
				g.Winner = "DRAW"
			}
		}
	}
}

// SpectateList returns the actors a dead player may watch: living teammates
// in a team mode, any living actor in free-for-all.
func (g *Game) SpectateList(p *Actor) []*Actor {
	var out []*Actor
	teamMode := IsTeamMode(g.Mode)
	for _, a := range g.Actors {
		if a == p || !a.Alive || a.Dead {
			continue
		}
		if teamMode && a.Team != p.Team {
			continue
		}
		out = append(out, a)
	}
	if len(out) == 0 && !teamMode {
		for _, a := range g.Actors {
			if a != p && !a.Dead && !a.Out {
				out = append(out, a)
			}
		}
	}
	return out
}

// AliveWithLives is the exported count of actors still in the match.
func (g *Game) AliveWithLives(team int) int { return g.aliveWithLives(team) }

// LivesMode reports whether the match is limited-lives (and elimination
// can decide it).
func (g *Game) LivesMode() bool { return g.Lives > 0 }

// aliveWithLives counts actors still in the match (alive, or able to respawn).
func (g *Game) aliveWithLives(team int) int {
	n := 0
	for _, a := range g.Actors {
		if team >= 0 && a.Team != team {
			continue
		}
		if a.Out || a.Dead {
			continue
		}
		if a.Alive || a.LivesLeft > 0 {
			n++
		}
	}
	return n
}

// voidKill is a death with no killer: it counts as a death, awards no frags,
// and a carried flag goes straight home instead of dropping into the void.
func (g *Game) voidKill(a *Actor) {
	carried := a.Carrying
	a.Health = 0
	a.Alive = false
	a.Deaths++
	a.Respawn = 2.0
	g.onDeath(a)
	g.dropC4(a)
	if carried != 0 {
		g.returnFlag(a)
	}
	g.Feed = append(g.Feed, FeedMsg{Text: a.Name + "  >>  THE VOID", Life: 4.0})
	g.emit("death", a.Pos, a.ID)
	if a == g.Player {
		g.setMsg("YOU DIED")
	}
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
