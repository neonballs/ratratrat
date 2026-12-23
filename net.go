package ratratrat

// Input is one tick of client input sent to the server.
type Input struct {
	Yaw, Pitch   float64
	WishX, WishY float64
	Jump, Dash   bool
	Fire, Orb    bool
	Weapon       int
	Grenade      bool
	Flashlight   bool // toggle request
	Zoom         bool // zoom held (client-side view effect)
	Use          bool // USE held (bomb defuse: plant / defuse)
	Drop         bool // drop the bomb (defuse)
	Build        bool // builder: place a wall
	ClassHold    bool // hold respawn while the class picker is open
	Slide        bool // slide request (crouch-dash)
	GrenadeType  int  // -1 = leave as is, else GREN_*
	JumpPress    bool // jump pressed this tick (wall jump)
}

// ActorState is one actor inside a snapshot.
type ActorState struct {
	ID           int
	Pos          [3]float64
	Vel          [3]float64
	Yaw          float64
	Pitch        float64
	Health       int
	Alive        bool
	Weapon       int
	Team         int
	Frags        int
	Deaths       int
	Carrying     int
	HurtFlash    float64
	Name         string
	Color        [3]byte
	Collar       [3]byte
	Flashlight   bool
	Class        int
	MustPick     bool
	Sliding      bool
	Blind        float64
	GrenadeAmmo  int
	GrenadeRegen float64
	RailStreak   int
	RailFree     int
	WallRun      bool
	WallRoll     float64
	MaxHealth    int
	Loadout      []int
	IsBot        bool
	// Cool is the per-weapon cooldown. The server owns it: the client's
	// predicted cooldown is overwritten every snapshot so the two agree on
	// when the next shot is actually allowed.
	Cool [NUMW]float64
}

type OrbState struct {
	Pos [3]float64
}

type LightState struct {
	Pos      [3]float64
	Life     float64
	Max      float64
	Radius   float64
	Strength float64
	Col      [3]byte
}

type GrenadeState struct {
	Pos    [3]float64
	Fuse   float64
	Kind   int
	Armed  bool // C4 planted, waiting to be detonated
	Stuck  bool
	Radius float64
}

type SmokeState struct {
	Pos    [3]float64
	Radius float64
	Life   float64
	Max    float64
}

type FlagState struct {
	Pos     [3]float64
	AtBase  bool
	Carrier int
	Team    int
}

// Snapshot is the full authoritative world state sent to clients.
type Snapshot struct {
	Tick       uint64
	Mode       int
	Time       float64
	Wave       int
	FragLim    int
	DefFragLim int
	Winner     string
	Over       bool
	Scores     [2]int
	Actors     []ActorState
	Orbs       []OrbState
	Gren       []GrenadeState
	Lights     []LightState
	Flags      [2]FlagState
	Events     []Event
	Msg        string
	MsgT       float64
	Feed       []FeedMsg
	Flashlight bool
	Darkness   float64
	Fog        float64
	ClassMode  bool
	MapName    string
	NoNametags bool
	NoRegen    bool
	ScoreFlash float64
	ScoreTeam  int
	Fires      []FireState
	Smokes     []SmokeState
	Defuse     DefuseSnap
}

type FireState struct {
	Pos    [3]float64
	Radius float64
	Life   float64
	Max    float64
}

// MakeSnapshot captures the current world state into a freshly allocated
// Snapshot. Convenience wrapper around MakeSnapshotInto for callers that
// keep the result (tests, offline clients).
func (g *Game) MakeSnapshot(tick uint64, events []Event) Snapshot {
	var s Snapshot
	g.MakeSnapshotInto(&s, tick, events)
	return s
}

// MakeSnapshotInto fills *s with the current world state, reusing the
// snapshot's existing slice capacity. The server calls this every broadcast
// on one persistent Snapshot so the tick loop allocates no garbage.
// The returned slices are only valid until the next call with the same *s.
func (g *Game) MakeSnapshotInto(s *Snapshot, tick uint64, events []Event) {
	// keep the existing slice capacity across calls
	actors := s.Actors[:0]
	orbs := s.Orbs[:0]
	gren := s.Gren[:0]
	smokes := s.Smokes[:0]
	fires := s.Fires[:0]
	lights := s.Lights[:0]
	*s = Snapshot{
		Tick:       tick,
		Mode:       g.Mode,
		Time:       g.Time,
		Wave:       g.Wave,
		FragLim:    g.FragLim,
		DefFragLim: g.DefFragLim,
		Winner:     g.Winner,
		Over:       g.Over,
		Scores:     g.Scores,
		Events:     events,
		Msg:        g.Msg,
		MsgT:       g.MsgT,
		Feed:       g.Feed,
		Flashlight: g.Flashlight,
		Darkness:   g.Darkness,
		Fog:        g.Fog,
		ClassMode:  g.ClassMode,
		MapName:    g.MapName,
		NoNametags: !g.Nametags,
		NoRegen:    g.NoRegen,
		ScoreFlash: g.ScoreFlash,
		ScoreTeam:  g.ScoreTeam,
		Defuse:     g.defuseSnap(),
	}
	for _, a := range g.Actors {
		actors = append(actors, ActorState{
			ID:           a.ID,
			Pos:          [3]float64{a.Pos.X, a.Pos.Y, a.Pos.Z},
			Vel:          [3]float64{a.Vel.X, a.Vel.Y, a.Vel.Z},
			Yaw:          a.Yaw,
			Pitch:        a.Pitch,
			Health:       a.Health,
			Alive:        a.Alive,
			Weapon:       a.Weapon,
			Team:         a.Team,
			Frags:        a.Frags,
			Deaths:       a.Deaths,
			Carrying:     a.Carrying,
			HurtFlash:    a.HurtFlash,
			Name:         a.Name,
			Color:        a.Color,
			Collar:       a.Collar,
			Flashlight:   a.Flashlight,
			Class:        a.Class,
			MustPick:     a.MustPick,
			Sliding:      a.Sliding,
			Blind:        a.Blind,
			GrenadeAmmo:  a.GrenadeAmmo,
			GrenadeRegen: a.GrenadeRegen,
			RailStreak:   a.RailStreak,
			RailFree:     a.RailFree,
			WallRun:      a.WallRun,
			WallRoll:     a.WallRoll,
			MaxHealth:    a.MaxHealth,
			Loadout:      a.Loadout,
			IsBot:        a.IsBot,
			Cool:         a.Cool,
		})
	}
	s.Actors = actors
	for _, o := range g.Orbs {
		orbs = append(orbs, OrbState{Pos: [3]float64{o.Pos.X, o.Pos.Y, o.Pos.Z}})
	}
	s.Orbs = orbs
	for _, gr := range g.Grenades {
		gren = append(gren, GrenadeState{
			Pos: [3]float64{gr.Pos.X, gr.Pos.Y, gr.Pos.Z}, Fuse: gr.Fuse,
			Kind: gr.Kind, Armed: gr.Armed, Stuck: gr.Stuck, Radius: gr.Radius,
		})
	}
	s.Gren = gren
	for _, s2 := range g.Smokes {
		smokes = append(smokes, SmokeState{
			Pos: [3]float64{s2.Pos.X, s2.Pos.Y, s2.Pos.Z}, Radius: s2.Radius, Life: s2.Life, Max: s2.Max,
		})
	}
	s.Smokes = smokes
	for _, f := range g.Fires {
		fires = append(fires, FireState{
			Pos: [3]float64{f.Pos.X, f.Pos.Y, f.Pos.Z}, Radius: f.Radius, Life: f.Life, Max: f.Max,
		})
	}
	s.Fires = fires
	for _, L := range g.Lights {
		lights = append(lights, LightState{
			Pos: [3]float64{L.Pos.X, L.Pos.Y, L.Pos.Z}, Life: L.Life, Max: L.Max,
			Radius: L.Radius, Strength: L.Strength, Col: L.Col,
		})
	}
	s.Lights = lights
	for i := 0; i < 2; i++ {
		f := g.Flags[i]
		if f == nil {
			continue
		}
		car := 0
		if f.Carrier != nil {
			car = f.Carrier.ID
		}
		s.Flags[i] = FlagState{
			Pos:     [3]float64{f.Pos.X, f.Pos.Y, f.Pos.Z},
			AtBase:  f.AtBase,
			Carrier: car,
			Team:    f.Team,
		}
	}
}

// ApplySnapshot folds a server snapshot into the local view.
// The actor with localID keeps its predicted position (softly corrected).
// siteListFromSnap converts the snapshot's site list to world positions.
func siteListFromSnap(in [][3]float64) []Vec3 {
	out := make([]Vec3, len(in))
	for i, s := range in {
		out[i] = V3(s[0], s[1], s[2])
	}
	return out
}

func (g *Game) ApplySnapshot(s Snapshot, localID int) {
	g.Mode = s.Mode
	g.Time = s.Time
	g.Wave = s.Wave
	g.FragLim = s.FragLim
	g.DefFragLim = s.DefFragLim
	g.Winner = s.Winner
	g.Over = s.Over
	g.Scores = s.Scores
	g.Msg = s.Msg
	g.MsgT = s.MsgT
	g.Feed = s.Feed
	g.Flashlight = s.Flashlight
	g.Darkness = s.Darkness
	g.Fog = s.Fog
	g.ClassMode = s.ClassMode
	g.Nametags = !s.NoNametags
	g.NoRegen = s.NoRegen
	g.ScoreFlash = s.ScoreFlash
	g.ScoreTeam = s.ScoreTeam
	g.Def = DefuseState{
		Phase: s.Defuse.Phase, Round: s.Defuse.Round,
		PhaseT: s.Defuse.PhaseT, RoundT: s.Defuse.RoundT,
		RoundWin: s.Defuse.RoundWin, SiteR: s.Defuse.SiteR,
		Sites: siteListFromSnap(s.Defuse.Sites),
		Bomb: BombState{
			Pos:  V3(s.Defuse.BombPos[0], s.Defuse.BombPos[1], s.Defuse.BombPos[2]),
			Site: s.Defuse.BombSite, State: s.Defuse.BombState,
			Fuse: s.Defuse.Fuse, Arm: s.Defuse.Arm, Defuse: s.Defuse.Defuse,
			Carrier: s.Defuse.Carrier, Defuser: s.Defuse.Defuser,
		},
	}

	seen := map[int]bool{}
	for _, as := range s.Actors {
		seen[as.ID] = true
		a := g.ActorByID(as.ID)
		if a == nil {
			a = &Actor{ID: as.ID}
			a.Pos = V3(as.Pos[0], as.Pos[1], as.Pos[2])
			a.NetPrev = a.Pos
			a.NetTarget = a.Pos
			g.Actors = append(g.Actors, a)
		}
		a.Name = as.Name
		a.Color = as.Color
		a.Collar = as.Collar
		a.Flashlight = as.Flashlight
		a.Class = as.Class
		a.MustPick = as.MustPick
		a.Blind = as.Blind
		a.GrenadeAmmo = as.GrenadeAmmo
		a.GrenadeRegen = as.GrenadeRegen
		a.RailStreak = as.RailStreak
		a.RailFree = as.RailFree
		if as.ID != localID {
			a.WallRun = as.WallRun
			a.WallRoll = as.WallRoll
			// remote actors: mirror the server's slide state
			a.Sliding = as.Sliding
			if as.Sliding {
				a.BodyH = SLIDE_HEIGHT
				a.BodyR = SLIDE_RADIUS
			} else if a.BodyH != PH {
				a.BodyH = PH
				a.BodyR = PR
			}
		}
		a.MaxHealth = as.MaxHealth
		a.Loadout = as.Loadout
		a.IsBot = as.IsBot
		if as.ID == localID {
			// The local player predicts its own shots, so it owns its
			// cooldown: a snapshot taken before the server processed our
			// shot still says Cool=0 and would reset it, letting the client
			// fire a second time (double-predicted shot -> double recoil, and
			// the server ends up firing with the recoiled aim). Only let the
			// server raise the cooldown, and take it verbatim when dead so a
			// respawn resets it.
			if !as.Alive {
				a.Cool = as.Cool
			} else {
				for i := range a.Cool {
					if as.Cool[i] > a.Cool[i] {
						a.Cool[i] = as.Cool[i]
					}
				}
			}
		} else {
			a.Cool = as.Cool
		}
		a.Team = as.Team
		a.Health = as.Health
		a.Alive = as.Alive
		a.Weapon = as.Weapon
		a.Frags = as.Frags
		a.Deaths = as.Deaths
		a.Carrying = as.Carrying
		a.HurtFlash = as.HurtFlash
		// The local player owns its view angles: the server's copy is a
		// round trip behind, and overwriting them every snapshot cancelled
		// the mouse delta before it could accumulate (you couldn't turn).
		if as.ID != localID {
			a.Yaw = as.Yaw
			a.Pitch = as.Pitch
		}
		target := V3(as.Pos[0], as.Pos[1], as.Pos[2])
		if as.ID == localID {
			// The client predicts its own movement; the server's copy is
			// always one round trip behind. Only correct real divergence —
			// dragging toward a stale position every snapshot is what makes
			// movement feel laggy.
			err := a.Pos.Dist(target)
			if !a.Alive || err > 2.0 {
				a.Pos = target
				a.Vel = V3(as.Vel[0], as.Vel[1], as.Vel[2])
			} else if err > 0.15 {
				a.Pos = a.Pos.Add(target.Sub(a.Pos).Mul(0.12))
			}
			a.NetPrev = a.Pos
			a.NetTarget = a.Pos
		} else {
			a.NetPrev = a.Pos
			a.NetTarget = target
		}
	}
	// drop actors no longer in the snapshot
	for i := 0; i < len(g.Actors); {
		if !seen[g.Actors[i].ID] {
			g.Actors = append(g.Actors[:i], g.Actors[i+1:]...)
		} else {
			i++
		}
	}
	// orbs
	g.Orbs = g.Orbs[:0]
	for _, os := range s.Orbs {
		g.Orbs = append(g.Orbs, &Orb{Pos: V3(os.Pos[0], os.Pos[1], os.Pos[2])})
	}
	// smoke clouds
	g.Smokes = g.Smokes[:0]
	for _, ss := range s.Smokes {
		g.Smokes = append(g.Smokes, &SmokeArea{
			Pos: V3(ss.Pos[0], ss.Pos[1], ss.Pos[2]), Radius: ss.Radius, Life: ss.Life, Max: ss.Max,
		})
	}
	// fire areas
	g.Fires = g.Fires[:0]
	for _, fs := range s.Fires {
		g.Fires = append(g.Fires, &FireArea{
			Pos: V3(fs.Pos[0], fs.Pos[1], fs.Pos[2]), Radius: fs.Radius, Life: fs.Life, Max: fs.Max,
		})
	}
	// flash lights
	g.Lights = g.Lights[:0]
	for _, ls := range s.Lights {
		g.Lights = append(g.Lights, &Light{
			Pos: V3(ls.Pos[0], ls.Pos[1], ls.Pos[2]), Life: ls.Life, Max: ls.Max,
			Radius: ls.Radius, Strength: ls.Strength, Col: ls.Col,
		})
	}
	// grenades
	g.Grenades = g.Grenades[:0]
	for _, gs := range s.Gren {
		g.Grenades = append(g.Grenades, &Grenade{
			Pos: V3(gs.Pos[0], gs.Pos[1], gs.Pos[2]), Fuse: gs.Fuse,
			Kind: gs.Kind, Armed: gs.Armed, Stuck: gs.Stuck, Radius: gs.Radius,
		})
	}
	// flags
	for i := 0; i < 2; i++ {
		if g.Flags[i] == nil {
			g.Flags[i] = &Flag{Team: i}
		}
		f := g.Flags[i]
		f.Pos = V3(s.Flags[i].Pos[0], s.Flags[i].Pos[1], s.Flags[i].Pos[2])
		f.AtBase = s.Flags[i].AtBase
		f.Team = s.Flags[i].Team
		f.Carrier = nil
		if s.Flags[i].Carrier != 0 {
			f.Carrier = g.ActorByID(s.Flags[i].Carrier)
		}
	}
}

// InterpActorsFrom blends remote actors between two explicit position sets
// (keyed by actor id), at t in 0..1. The net client feeds it the two
// snapshots that bracket its render time, which is what absorbs arrival
// jitter: the pair stays put while a late packet is in flight instead of
// freezing on the newest position.
func (g *Game) InterpActorsFrom(prev, cur map[int][3]float64, t float64, localID int) {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	for _, a := range g.Actors {
		if a.ID == localID {
			continue
		}
		p1, ok1 := prev[a.ID]
		p2, ok2 := cur[a.ID]
		switch {
		case ok1 && ok2:
			a.Pos = V3(
				lerp(p1[0], p2[0], t),
				lerp(p1[1], p2[1], t),
				lerp(p1[2], p2[2], t),
			)
		case ok2:
			a.Pos = V3(p2[0], p2[1], p2[2])
		case ok1:
			a.Pos = V3(p1[0], p1[1], p1[2])
		}
	}
}

// InterpActors blends remote actors between the previous and latest snapshot.
// t is 0..1 progress through the snapshot interval.
func (g *Game) InterpActors(t float64, localID int) {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	for _, a := range g.Actors {
		if a.ID == localID {
			continue
		}
		a.Pos = V3(
			lerp(a.NetPrev.X, a.NetTarget.X, t),
			lerp(a.NetPrev.Y, a.NetTarget.Y, t),
			lerp(a.NetPrev.Z, a.NetTarget.Z, t),
		)
	}
}
