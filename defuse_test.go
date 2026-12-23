package ratratrat

import (
	"math/rand"
	"testing"
)

// ---- defuse maps ----

func TestDefuseMapsValid(t *testing.T) {
	maps := []struct {
		n  string
		mk func() *World
	}{
		{"defuse_street", mapDefuseStreet},
		{"defuse_market", mapDefuseMarket},
		{"defuse_docks", mapDefuseDocks},
		{"defuse_avenue", mapDefuseAvenue},
	}
	for _, m := range maps {
		w := m.mk()
		if w.Name != m.n {
			t.Errorf("%s: Name = %q", m.n, w.Name)
		}
		if w.SiteR <= 0 {
			// default radius applies
			w.SiteR = DefuseSiteR
		}
		var probe Actor
		// bases must be on clear floor
		for _, p := range []struct {
			label string
			pos   Vec3
		}{{"RedBase", w.RedBase}, {"BluBase", w.BluBase}} {
			if !probe.canFit(w, p.pos.X, p.pos.Y, p.pos.Z+0.05) {
				t.Errorf("%s: %s not clear at %v", m.n, p.label, p.pos)
			}
		}
		// both bomb sites must be walkable and inside the room
		if len(w.BombSites) < 3 {
			t.Errorf("%s: %d bomb sites, want 3", w.Name, len(w.BombSites))
		}
		for i, s := range w.BombSites {
			if !probe.canFit(w, s.X, s.Y, 0.05) {
				t.Errorf("%s: site %d not walkable at %v", m.n, i, s)
			}
		}
		// spawns must be clear
		if len(w.Spawns) < 6 {
			t.Errorf("%s: only %d spawns", m.n, len(w.Spawns))
		}
		for i, s := range w.Spawns {
			if !probe.canFit(w, s.X, s.Y, s.Z+0.05) {
				t.Errorf("%s: spawn %d blocked at %v", m.n, i, s)
			}
		}
		// a nav route must exist from each base to each site
		nav := buildNavGrid(w)
		if nav == nil {
			t.Fatalf("%s: no nav grid", m.n)
		}
		for _, from := range []Vec3{w.RedBase, w.BluBase} {
			for i, to := range []Vec3{w.BombSites[0], w.BombSites[1]} {
				if p := nav.Path(from, to); len(p) == 0 {
					t.Errorf("%s: no path from %v to site %d", m.n, from, i)
				}
			}
		}
	}
}

// Every defuse map must be reachable end-to-end by a bot.
func TestDefuseMapBotsReachSite(t *testing.T) {
	for _, m := range []struct {
		n  string
		mk func() *World
	}{
		{"defuse_street", mapDefuseStreet},
		{"defuse_market", mapDefuseMarket},
		{"defuse_docks", mapDefuseDocks},
		{"defuse_avenue", mapDefuseAvenue},
	} {
		g := newBaseGameMap(MODE_DEFUSE, m.n, rand.New(rand.NewSource(1)))
		nav := g.navGrid()
		if nav == nil {
			t.Fatalf("%s: nav nil", m.n)
		}
		p := nav.Path(g.World.RedBase, g.World.BombSites[0])
		if len(p) == 0 {
			t.Fatalf("%s: no route to site A", m.n)
		}
		// every leg of the route must have clear line of sight
		for i := 1; i < len(p); i++ {
			if !nav.losWalk(p[i-1], p[i]) {
				t.Errorf("%s: leg %d has no clear walk", m.n, i)
			}
		}
	}
}

// ---- round logic ----

func newDefuseTestGame(t *testing.T) *Game {
	t.Helper()
	g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: DIFF_NORMAL, FragLim: 8}, rand.New(rand.NewSource(7)))
	return g
}

// pickClasses gives every actor still waiting a team-legal class, the way
// the class overlay / bot picker would.
func pickClasses(g *Game) {
	for _, a := range g.Actors {
		if a.MustPick {
			picks := g.pickableClasses(a.Team)
			if len(picks) > 0 {
				g.PickClass(a, picks[0])
			}
		}
	}
}

func stepDefuse(g *Game, secs float64) {
	dt := 1.0 / 60.0
	for i := 0; i < int(secs*60); i++ {
		pickClasses(g)
		g.Update(dt)
	}
}

func TestDefuseRoundStarts(t *testing.T) {
	g := newDefuseTestGame(t)
	g.AddPlayerID(1, "atk", DEF_ATK)
	g.AddPlayerID(2, "def", DEF_DEF)
	g.Update(1.0 / 60)
	if g.Def.Round != 1 {
		t.Fatalf("round = %d, want 1", g.Def.Round)
	}
	if g.Def.Phase != DEF_FREEZE {
		t.Errorf("phase = %d, want freeze", g.Def.Phase)
	}
	// the carrier must be an attacker
	car := g.ActorByID(g.Def.Bomb.Carrier)
	if car == nil || car.Team != DEF_ATK {
		t.Fatalf("carrier = %v", car)
	}
	// freeze ends
	stepDefuse(g, DefuseFreezeTime+0.2)
	if g.Def.Phase != DEF_LIVE {
		t.Errorf("phase after freeze = %d, want live", g.Def.Phase)
	}
}

func TestDefusePlantAndExplode(t *testing.T) {
	g := newDefuseTestGame(t)
	atk := g.AddPlayerID(1, "atk", DEF_ATK)
	g.AddPlayerID(2, "def", DEF_DEF)
	stepDefuse(g, DefuseFreezeTime+0.1)
	if g.Def.Phase != DEF_LIVE {
		t.Fatalf("not live")
	}
	// put the carrier on site A and hold USE
	atk.Pos = V3(g.Def.Sites[0].X, g.Def.Sites[0].Y, 0.05)
	atk.Alive = true
	g.Def.Bomb.Carrier = atk.ID
	atk.Use = true
	// StepPlayer is what sets Use for humans; drive the bomb directly
	g.updateBomb(1.0 / 60)
	// hold USE by re-setting it each tick (StepPlayer would otherwise clear it)
	for i := 0; i < int(DefusePlantTime*60)+10; i++ {
		atk.Use = true
		atk.Pos = V3(g.Def.Sites[0].X, g.Def.Sites[0].Y, 0.05)
		g.Update(1.0 / 60)
		if g.Def.Bomb.State == BOMB_PLANTED {
			break
		}
	}
	if g.Def.Bomb.State != BOMB_PLANTED {
		t.Fatalf("bomb not planted: state=%d arm=%.2f", g.Def.Bomb.State, g.Def.Bomb.Arm)
	}
	if g.Def.Bomb.Site != 0 {
		t.Errorf("site = %d, want 0", g.Def.Bomb.Site)
	}
	// let the fuse burn: the round ends with an attacker win
	stepDefuse(g, DefuseFuseTime+0.5)
	if g.Def.RoundWin != DEF_ATK {
		t.Errorf("round win = %d, want attackers (%d)", g.Def.RoundWin, DEF_ATK)
	}
	if g.Scores[DEF_ATK] != 1 {
		t.Errorf("attacker score = %d", g.Scores[DEF_ATK])
	}
	if g.Def.Bomb.State != BOMB_EXPLODED {
		t.Errorf("bomb state = %d, want exploded", g.Def.Bomb.State)
	}
}

func TestDefuseDefuseWins(t *testing.T) {
	g := newDefuseTestGame(t)
	g.AddPlayerID(1, "atk", DEF_ATK)
	def := g.AddPlayerID(2, "def", DEF_DEF)
	stepDefuse(g, DefuseFreezeTime+0.1)
	// plant the bomb directly
	g.Def.Bomb.State = BOMB_PLANTED
	g.Def.Bomb.Site = 1
	g.Def.Bomb.Pos = g.Def.Sites[1]
	g.Def.Bomb.Fuse = DefuseFuseTime
	def.Pos = V3(g.Def.Sites[1].X, g.Def.Sites[1].Y, 0.05)
	def.Alive = true
	for i := 0; i < int(DefuseDefuseTime*60)+20; i++ {
		def.Use = true
		def.Pos = V3(g.Def.Sites[1].X, g.Def.Sites[1].Y, 0.05)
		g.Update(1.0 / 60)
		if g.Def.RoundWin >= 0 {
			break
		}
	}
	if g.Def.RoundWin != DEF_DEF {
		t.Fatalf("round win = %d, want defenders", g.Def.RoundWin)
	}
	if g.Def.Bomb.State != BOMB_DEFUSED {
		t.Errorf("bomb state = %d", g.Def.Bomb.State)
	}
	if g.Scores[DEF_DEF] != 1 {
		t.Errorf("defender score = %d", g.Scores[DEF_DEF])
	}
}

func TestDefuseEliminationAndTimer(t *testing.T) {
	// all attackers dead, no plant -> defenders win
	g := newDefuseTestGame(t)
	atk := g.AddPlayerID(1, "atk", DEF_ATK)
	g.AddPlayerID(2, "def", DEF_DEF)
	stepDefuse(g, DefuseFreezeTime+0.1)
	atk.Alive = false
	g.Update(1.0 / 60)
	if g.Def.RoundWin != DEF_DEF {
		t.Errorf("elimination: round win = %d, want defenders", g.Def.RoundWin)
	}

	// timer expiry -> defenders win
	g2 := newDefuseTestGame(t)
	g2.AddPlayerID(1, "atk", DEF_ATK)
	g2.AddPlayerID(2, "def", DEF_DEF)
	stepDefuse(g2, DefuseFreezeTime+0.1)
	g2.Def.RoundT = 0.2
	g2.Update(1.0 / 60)
	stepDefuse(g2, 0.5)
	if g2.Def.RoundWin != DEF_DEF {
		t.Errorf("timer: round win = %d, want defenders", g2.Def.RoundWin)
	}
}

func TestDefuseNextRoundResets(t *testing.T) {
	g := newDefuseTestGame(t)
	a := g.AddPlayerID(1, "atk", DEF_ATK)
	b := g.AddPlayerID(2, "def", DEF_DEF)
	stepDefuse(g, DefuseFreezeTime+0.1)
	a.Alive = false
	g.Update(1.0 / 60)
	if g.Def.RoundWin != DEF_DEF {
		t.Fatalf("round not decided")
	}
	stepDefuse(g, DefuseOverTime+0.2)
	if g.Def.Round != 2 {
		t.Fatalf("round = %d, want 2", g.Def.Round)
	}
	if !a.Alive || !b.Alive {
		t.Errorf("actors not revived: %v %v", a.Alive, b.Alive)
	}
	if g.Def.Bomb.State != BOMB_CARRIED || g.Def.Bomb.Carrier == 0 {
		t.Errorf("bomb not reset: %+v", g.Def.Bomb)
	}
}

func TestDefuseMatchWin(t *testing.T) {
	g := newDefuseTestGame(t)
	g.AddPlayerID(1, "atk", DEF_ATK)
	g.AddPlayerID(2, "def", DEF_DEF)
	g.Scores[DEF_ATK] = g.FragLim - 1
	stepDefuse(g, DefuseFreezeTime+0.1)
	g.Def.Bomb.State = BOMB_PLANTED
	g.Def.Bomb.Pos = g.Def.Sites[0]
	g.Def.Bomb.Fuse = 0.1
	g.Update(1.0 / 60)
	stepDefuse(g, 0.2)
	if !g.Over {
		t.Errorf("match not over at %d round wins", g.Scores[DEF_ATK])
	}
	if g.Winner != "ATTACKERS WIN" {
		t.Errorf("winner = %q", g.Winner)
	}
}

// ---- bot play ----

// Bots on both teams must be able to run the objective: attackers reach a
// site and plant, defenders contest it, and a round resolves.
func TestDefuseBotsPlayTheObjective(t *testing.T) {
	for _, mp := range []string{"defuse_street", "defuse_market", "defuse_docks", "defuse_avenue"} {
		g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: mp, Bots: 8, Difficulty: DIFF_NORMAL, FragLim: 8},
			rand.New(rand.NewSource(11)))
		planted := false
		decided := false
		var firstPlant, firstDecide float64
		dt := 1.0 / 60.0
		for i := 0; i < 60*90; i++ {
			g.Update(dt)
			if !planted && g.Def.Bomb.State == BOMB_PLANTED {
				planted = true
				firstPlant = g.Time
			}
			if !decided && g.Def.RoundWin >= 0 {
				decided = true
				firstDecide = g.Time
			}
			if planted && decided {
				break
			}
			if g.Over {
				break
			}
		}
		if !planted {
			t.Errorf("%s: bots never planted the bomb in 90s (state=%d, round=%d)", mp, g.Def.Bomb.State, g.Def.Round)
		}
		if !decided {
			t.Errorf("%s: no round was decided", mp)
		} else {
			t.Logf("%s: planted at %v (t=%.2f), round decided at %v (win=%d, round=%d, state=%d)", mp, firstPlant, g.Time, firstDecide, g.Def.RoundWin, g.Def.Round, g.Def.Bomb.State)
		}
	}
}

// The human path: StepPlayer must honour Input.Use and the freeze phase must
// lock movement.
func TestDefuseSoloPlantWithUse(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 2, Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK},
		rand.New(rand.NewSource(5)))
	p := g.Player
	if p == nil || p.Team != DEF_ATK {
		t.Fatalf("player team = %v", p)
	}
	// during the freeze, movement input is ignored
	before := p.Pos
	g.StepPlayer(p, Input{WishX: 1, WishY: 0, Yaw: 0, Weapon: -1}, 1.0/60.0)
	if p.Pos != before {
		t.Errorf("player moved during the freeze: %v -> %v", before, p.Pos)
	}
	// advance to live
	stepDefuse(g, DefuseFreezeTime+0.1)
	if g.Def.Phase != DEF_LIVE {
		t.Fatalf("phase = %d", g.Def.Phase)
	}
	// the player takes the bomb and walks into site A
	g.Def.Bomb.Carrier = p.ID
	g.Def.Bomb.State = BOMB_CARRIED
	p.Alive = true
	p.Pos = V3(g.Def.Sites[0].X, g.Def.Sites[0].Y, 0.05)
	for i := 0; i < int(DefusePlantTime*60)+20; i++ {
		g.StepPlayer(p, Input{Use: true, Weapon: -1}, 1.0/60.0)
		g.Update(1.0 / 60)
		if g.Def.Bomb.State == BOMB_PLANTED {
			break
		}
	}
	if g.Def.Bomb.State != BOMB_PLANTED {
		t.Fatalf("solo player did not plant (arm=%.2f)", g.Def.Bomb.Arm)
	}
}

// Defenders must be able to defuse with Input.Use.
func TestDefuseSoloDefuseWithUse(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 2, Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_DEF},
		rand.New(rand.NewSource(6)))
	p := g.Player
	if p == nil || p.Team != DEF_DEF {
		t.Fatalf("player team = %v", p)
	}
	stepDefuse(g, DefuseFreezeTime+0.1)
	g.Def.Bomb.State = BOMB_PLANTED
	g.Def.Bomb.Site = 0
	g.Def.Bomb.Pos = g.Def.Sites[0]
	g.Def.Bomb.Fuse = DefuseFuseTime
	p.Alive = true
	p.Pos = V3(g.Def.Sites[0].X, g.Def.Sites[0].Y, 0.05)
	for i := 0; i < int(DefuseDefuseTime*60)+30; i++ {
		// the point of this test is the USE key, not surviving a firefight:
		// keep the defender on their feet so a stray bot shot cannot end the
		// round before the defuse completes
		p.MaxHealth = 100000
		p.Health = p.MaxHealth
		g.StepPlayer(p, Input{Use: true, Weapon: -1}, 1.0/60.0)
		g.Update(1.0 / 60)
		if g.Def.RoundWin >= 0 {
			break
		}
	}
	if g.Def.RoundWin != DEF_DEF {
		t.Fatalf("defender did not defuse: win=%d state=%d defuse=%.2f", g.Def.RoundWin, g.Def.Bomb.State, g.Def.Bomb.Defuse)
	}
}

// A dropped bomb is picked up by a living attacker walking over it.
func TestDefuseBombDropAndPickup(t *testing.T) {
	g := newDefuseTestGame(t)
	a := g.AddPlayerID(1, "atk", DEF_ATK)
	b := g.AddPlayerID(2, "atk2", DEF_ATK)
	g.AddPlayerID(3, "def", DEF_DEF)
	stepDefuse(g, DefuseFreezeTime+0.1)
	g.Def.Bomb.Carrier = a.ID
	a.Pos = V3(0, 0, 0.05)
	a.Alive = false
	g.updateBomb(1.0 / 60)
	if g.Def.Bomb.State != BOMB_DROPPED {
		t.Fatalf("bomb state = %d, want dropped", g.Def.Bomb.State)
	}
	b.Pos = V3(g.Def.Bomb.Pos.X+0.5, g.Def.Bomb.Pos.Y, 0.05)
	g.updateBomb(1.0 / 60)
	if g.Def.Bomb.State != BOMB_CARRIED || g.Def.Bomb.Carrier != b.ID {
		t.Errorf("bomb not picked up: state=%d carrier=%d", g.Def.Bomb.State, g.Def.Bomb.Carrier)
	}
}

// Each bomb site must be marked in the world: a hazard pad covering the
// capture radius and four corner posts, so it is visible on the map.
func TestDefuseSitesMarkedInWorld(t *testing.T) {
	for _, mk := range []func() *World{mapDefuseStreet, mapDefuseMarket, mapDefuseDocks, mapDefuseAvenue} {
		w := mk()
		for i, s := range []Vec3{w.BombSites[0], w.BombSites[1]} {
			pad, posts := 0, 0
			for _, b := range w.Boxes {
				if b.Max.Z == 0.04 && b.Min.X <= s.X && b.Max.X >= s.X && b.Min.Y <= s.Y && b.Max.Y >= s.Y {
					pad++
				}
				if b.Max.Z == 2.2 && b.Max.X-b.Min.X < 1 && b.Max.Y-b.Min.Y < 1 {
					cx, cy := (b.Min.X+b.Max.X)/2, (b.Min.Y+b.Max.Y)/2
					if dist2(V3(cx, cy, 0), s) < DefuseSiteR*DefuseSiteR*2 {
						posts++
					}
				}
			}
			if pad != 1 {
				t.Errorf("%s site %d: %d pads (want 1)", w.Name, i, pad)
			}
			if posts != 4 {
				t.Errorf("%s site %d: %d corner posts (want 4)", w.Name, i, posts)
			}
		}
	}
}

// Defuse round start: every actor spawns on their own side, at a distinct
// spot, and the teams are 4v4 bots + the player on the chosen side.
func TestDefuseRoundSpawns(t *testing.T) {
	for _, mp := range []string{"defuse_street", "defuse_market", "defuse_docks", "defuse_avenue"} {
		g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: mp, Bots: 8, Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_DEF},
			rand.New(rand.NewSource(9)))
		g.Update(1.0 / 60) // opens round 1
		// everyone must be on their own half
		for _, a := range g.Actors {
			own := g.World.RedBase
			if a.Team == DEF_DEF {
				own = g.World.BluBase
			}
			if a.Pos.Dist(own) > 18 {
				t.Errorf("%s: %s (team %d) spawned %.1f from its base at %v", mp, a.Name, a.Team, a.Pos.Dist(own), a.Pos)
			}
		}
		// no two actors on the same spot
		for i := 0; i < len(g.Actors); i++ {
			for j := i + 1; j < len(g.Actors); j++ {
				if dist2(g.Actors[i].Pos, g.Actors[j].Pos) < 0.5*0.5 {
					t.Errorf("%s: %s and %s spawn on top of each other at %v",
						mp, g.Actors[i].Name, g.Actors[j].Name, g.Actors[i].Pos)
				}
			}
		}
		// the player's team must be the one chosen
		if g.Player == nil || g.Player.Team != DEF_DEF {
			t.Errorf("%s: player team = %v", mp, g.Player)
		}
		// team skins: red for attackers, blue for defenders
		for _, a := range g.Actors {
			c := g.SkinColor(a)
			if a.Team == DEF_ATK && c != [3]byte{220, 70, 70} {
				t.Errorf("%s: attacker %s skin = %v", mp, a.Name, c)
			}
			if a.Team == DEF_DEF && c != [3]byte{70, 120, 230} {
				t.Errorf("%s: defender %s skin = %v", mp, a.Name, c)
			}
		}
	}
}

// Defuse forces the class mode: every actor must end up with a team-legal
// class, and the humans must be asked to pick at the start of every round.
func TestDefuseForcesClasses(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 8, Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK},
		rand.New(rand.NewSource(4)))
	if !g.ClassMode {
		t.Fatal("defuse must force class mode")
	}
	g.Update(1.0 / 60)
	if !g.Player.MustPick {
		t.Error("player was not asked to pick a class")
	}
	if len(g.PickableClasses(DEF_ATK)) != DefuseClassSlots || len(g.PickableClasses(DEF_DEF)) != DefuseClassSlots {
		t.Errorf("pickable: atk %v def %v", g.PickableClasses(DEF_ATK), g.PickableClasses(DEF_DEF))
	}
	// a defender class must be rejected for an attacker
	bad := g.PickableClasses(DEF_DEF)[0]
	g.PickClass(g.Player, bad)
	if g.Player.Class == bad {
		t.Error("attacker picked a defender-only class")
	}
	good := g.PickableClasses(DEF_ATK)[1] // builder
	g.PickClass(g.Player, good)
	if g.Player.Class != good || g.Player.MustPick {
		t.Errorf("pick failed: class=%d mustPick=%v", g.Player.Class, g.Player.MustPick)
	}
	// bots all have a team-legal class
	for _, a := range g.Actors {
		if a.IsBot && !g.ClassPickable(a.Team, a.Class) {
			t.Errorf("bot %s has illegal class %d (team %d)", a.Name, a.Class, a.Team)
		}
	}
	// the three defuse roles are named scout / builder / support per side
	for team := 0; team < 2; team++ {
		want := []string{"SCOUT", "SNIPER", "SUPPORT"}
		for slot, w := range want {
			c := g.ClassDefAt(DefuseClassFor(team, slot))
			if c.Name != w {
				t.Errorf("team %d slot %d = %q, want %q", team, slot, c.Name, w)
			}
			if c.Team != team {
				t.Errorf("team %d slot %d has Team=%d", team, slot, c.Team)
			}
		}
	}
}

// The sniper class: one-shot rail, long sight, and it calls out what it sees.
func TestSniperClass(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK},
		rand.New(rand.NewSource(5)))
	g.Update(1.0 / 60)
	sniper := DefuseClassFor(DEF_ATK, 1)
	g.PickClass(g.Player, sniper)
	c := g.ClassDefAt(sniper)
	if c.Name != "SNIPER" {
		t.Fatalf("class name = %q", c.Name)
	}
	if c.Weapon != W_RAIL {
		t.Errorf("sniper weapon = %d, want rail (%d)", c.Weapon, W_RAIL)
	}
	if g.abilityOf(g.Player) != ABIL_SPOT {
		t.Errorf("sniper ability = %d, want ABIL_SPOT", g.abilityOf(g.Player))
	}
	if g.Player.Weapon != W_RAIL {
		t.Errorf("player weapon = %d, want rail", g.Player.Weapon)
	}
}

// Defenders start blind: intel is false until a defender actually sees the
// carrier, and then the squad knows where it is.
func TestDefuseIntelStartsBlind(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: DIFF_NORMAL, FragLim: 8},
		rand.New(rand.NewSource(31)))
	atk := g.AddPlayerID(1, "atk", DEF_ATK)
	def := g.AddPlayerID(2, "def", DEF_DEF)
	stepDefuse(g, DefuseFreezeTime+0.2)
	if g.Def.Known {
		t.Fatal("defenders started with the bomb location known")
	}
	// put the carrier right in front of the defender, facing them
	g.Def.Bomb.State = BOMB_CARRIED
	g.Def.Bomb.Carrier = atk.ID
	atk.Alive = true
	def.Alive = true
	def.Pos = V3(0, 0, 0.05)
	atk.Pos = V3(6, 0, 0.05)
	def.Yaw = 0 // looking +X at the attacker
	def.Pitch = 0
	g.updateDefuseIntel(1.0 / 60)
	if !g.Def.Known {
		t.Error("defender saw the carrier but did not call it out")
	}
	if g.Def.KnownBy != def.ID {
		t.Errorf("callout by %d, want %d", g.Def.KnownBy, def.ID)
	}
	if dist2(g.Def.KnownPos, atk.Pos) > 1.0 {
		t.Errorf("callout position %v, carrier at %v", g.Def.KnownPos, atk.Pos)
	}
}

// The attacker plan: the squad commits to one site, escorts spread out, and
// the planter only steps in after the squad is set (or the stage clock runs).
func TestDefuseAttackerPlan(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 4, Difficulty: DIFF_NORMAL, FragLim: 8},
		rand.New(rand.NewSource(33)))
	stepDefuse(g, DefuseFreezeTime+0.2)
	d := &g.Def
	if d.AtkSite != 0 && d.AtkSite != 1 {
		t.Fatalf("attacker site = %d", d.AtkSite)
	}
	site := g.defuseSitePos(d.AtkSite)
	carrier := d.Bomb.Carrier
	// the carrier should be aiming at the staging point, not the site, until
	// the squad is set
	stage := g.defuseApproachPoint(site, g.World.BluBase)
	var car *Actor
	for _, a := range g.Actors {
		if a.ID == carrier {
			car = a
		}
	}
	if car == nil {
		t.Fatal("no carrier")
	}
	if d.AtkStage == 0 && car.AI.Goal.Dist(site) < car.AI.Goal.Dist(stage)-1 {
		t.Errorf("carrier already heading straight for the site (goal %v)", car.AI.Goal)
	}
	// escorts must be spread apart, not stacked
	var escorts []*Actor
	for _, a := range g.Actors {
		if a.Alive && a.Team == DEF_ATK && a.ID != carrier {
			escorts = append(escorts, a)
		}
	}
	for i := 0; i < len(escorts); i++ {
		for j := i + 1; j < len(escorts); j++ {
			if escorts[i].AI.Goal.Dist(escorts[j].AI.Goal) < 1.0 {
				t.Errorf("escorts %s and %s share a hold position", escorts[i].Name, escorts[j].Name)
			}
		}
	}
	// the stage clock forces the push eventually
	for i := 0; i < 20*60; i++ {
		g.updateDefuseStage(1.0 / 60)
		if d.AtkStage == 1 {
			break
		}
	}
	if d.AtkStage != 1 {
		t.Error("attacker stage never advanced")
	}
}

// The defence: exactly one scout roams; the rest anchor on a site until
// there is intel.
func TestDefuseDefenderRoles(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 4, Difficulty: DIFF_NORMAL, FragLim: 8},
		rand.New(rand.NewSource(35)))
	stepDefuse(g, DefuseFreezeTime+1.5)
	scouts := 0
	for _, a := range g.Actors {
		if a.Alive && a.Team == DEF_DEF && a.AI.Scout {
			scouts++
		}
	}
	if scouts != 1 {
		t.Errorf("%d scouts on defence, want 1", scouts)
	}
	// with no intel, the site guards must be sitting on their sites
	if g.Def.Known {
		t.Skip("a defender already has intel; the anchor check needs a blind round")
	}
	for _, a := range g.Actors {
		if !a.Alive || a.Team != DEF_DEF || a.AI.Scout {
			continue
		}
		site := g.defuseSitePos(a.AI.Site)
		if dist2(a.AI.Goal, site) > 6*6 {
			t.Errorf("guard %s is %.1f from its site", a.Name, a.AI.Goal.Dist(site))
		}
	}
	// and the guards must cover different sites
	seen := map[int]bool{}
	for _, a := range g.Actors {
		if a.Alive && a.Team == DEF_DEF && !a.AI.Scout {
			if seen[a.AI.Site] {
				t.Errorf("two guards on site %d", a.AI.Site)
			}
			seen[a.AI.Site] = true
		}
	}
}

// The bomb is a physical object: dropping it makes it fall to the floor,
// and any living actor — defender included — can pick it back up.
func TestDefuseBombIsPhysical(t *testing.T) {
	g := newDefuseTestGame(t)
	atk := g.AddPlayerID(1, "atk", DEF_ATK)
	def := g.AddPlayerID(2, "def", DEF_DEF)
	stepDefuse(g, DefuseFreezeTime+0.1)
	g.Def.Bomb.Carrier = atk.ID
	g.Def.Bomb.State = BOMB_CARRIED
	atk.Pos = V3(0, 0, 0.05)
	g.updateBomb(1.0 / 60)
	// drop it
	g.dropBomb(atk)
	if g.Def.Bomb.State != BOMB_DROPPED {
		t.Fatalf("state = %d, want dropped", g.Def.Bomb.State)
	}
	startZ := g.Def.Bomb.Pos.Z
	if g.Def.Bomb.Vel.Len() < 1 {
		t.Errorf("dropped bomb has no throw velocity: %v", g.Def.Bomb.Vel)
	}
	// physics: it falls and comes to rest on the floor
	for i := 0; i < 180; i++ {
		g.updateBombPhysics(1.0 / 60)
	}
	if g.Def.Bomb.Pos.Z > startZ+0.01 || g.Def.Bomb.Pos.Z < -0.05 {
		t.Errorf("bomb z = %.3f after falling (started %.3f)", g.Def.Bomb.Pos.Z, startZ)
	}
	if g.Def.Bomb.Vel.Len() > 0.5 {
		t.Errorf("bomb still moving: %v", g.Def.Bomb.Vel)
	}
	// keep the bomb away from the attacker so the defender can reach it
	atk.Pos = V3(-40, 0, 0.05)
	bp := g.Def.Bomb.Pos
	def.Pos = V3(bp.X+0.4, bp.Y, 0.05)
	def.Alive = true
	g.updateBomb(1.0 / 60)
	if g.Def.Bomb.State != BOMB_CARRIED || g.Def.Bomb.Carrier != def.ID {
		t.Fatalf("defender did not pick up the bomb: state=%d carrier=%d", g.Def.Bomb.State, g.Def.Bomb.Carrier)
	}
	// a defender carrying the bomb cannot plant it
	g.Def.Phase = DEF_LIVE
	def.Use = true
	def.Pos = V3(g.Def.Sites[0].X, g.Def.Sites[0].Y, 0.05)
	for i := 0; i < int(DefusePlantTime*60)+30; i++ {
		def.Use = true
		g.updateBomb(1.0 / 60)
	}
	if g.Def.Bomb.State != BOMB_CARRIED || g.Def.Bomb.Arm != 0 {
		t.Errorf("defender planted the bomb: state=%d arm=%.2f", g.Def.Bomb.State, g.Def.Bomb.Arm)
	}
	// and a defender can drop it too
	g.dropBomb(def)
	if g.Def.Bomb.State != BOMB_DROPPED {
		t.Errorf("defender drop failed: state=%d", g.Def.Bomb.State)
	}
}

// The Drop input drops the bomb from the human player.
func TestDefuseDropInput(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK},
		rand.New(rand.NewSource(8)))
	g.Update(1.0 / 60)
	pickClasses(g)
	stepDefuse(g, DefuseFreezeTime+0.1)
	p := g.Player
	p.Pos = V3(-40, 0, 0.05)
	g.Def.Bomb.Carrier = p.ID
	g.Def.Bomb.State = BOMB_CARRIED
	g.StepPlayer(p, Input{Drop: true, Weapon: -1}, 1.0/60.0)
	if g.Def.Bomb.State != BOMB_DROPPED {
		t.Fatalf("drop input ignored: state=%d", g.Def.Bomb.State)
	}
	// the attacker walks back over it and picks it up
	p.Pos = g.Def.Bomb.Pos
	g.updateBomb(1.0 / 60)
	if g.Def.Bomb.State != BOMB_CARRIED || g.Def.Bomb.Carrier != p.ID {
		t.Errorf("attacker did not pick the bomb back up: state=%d carrier=%d", g.Def.Bomb.State, g.Def.Bomb.Carrier)
	}
}

// Defuse has no builder ability: Build does nothing for a sniper.
func TestDefuseBuildInput(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK},
		rand.New(rand.NewSource(12)))
	g.Update(1.0 / 60)
	g.AddPlayerID(99, "def", DEF_DEF)
	g.PickClass(g.Player, DefuseClassFor(DEF_ATK, 1)) // sniper
	stepDefuse(g, DefuseFreezeTime+0.1)
	g.Player.Pos = V3(-60, 0, 0.05)
	before := len(g.World.Boxes)
	g.StepPlayer(g.Player, Input{Build: true, Weapon: -1}, 1.0/60.0)
	if len(g.World.Boxes) != before {
		t.Error("build input still changed the world")
	}
}

// A sniper bot must give ground when a target is inside its standoff, and
// hold still at range.
func TestDefuseSniperKeepsDistance(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: DIFF_NORMAL, FragLim: 8},
		rand.New(rand.NewSource(41)))
	sniper := g.AddPlayerID(1, "sniper", DEF_ATK)
	enemy := g.AddPlayerID(2, "enemy", DEF_DEF)
	sniper.Class = DefuseClassFor(DEF_ATK, 1) // sniper
	sniper.Alive, enemy.Alive = true, true
	sniper.Pos = V3(0, 0, 0.05)
	enemy.Pos = V3(5, 0, 0.05) // very close
	sniper.Yaw = 0
	right := V3(0, -1, 0)
	drive := V3(1, 0, 0)

	w := g.defuseEngageWish(sniper, enemy, 5, 30, right, drive, false)
	// must move away from the enemy (negative X)
	if w.X >= -0.2 {
		t.Errorf("sniper at 5 units did not back off: wish=%v", w)
	}
	// at standoff range it should not close
	enemy.Pos = V3(SniperStandoff+2, 0, 0.05)
	w = g.defuseEngageWish(sniper, enemy, SniperStandoff+2, 30, right, drive, false)
	if w.X > 0.15 {
		t.Errorf("sniper at standoff still advancing: wish=%v", w)
	}
}

// A non-sniper backs out of its preferred range instead of trading at
// point-blank.
func TestDefuseNonSniperBacksOff(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: DIFF_NORMAL, FragLim: 8},
		rand.New(rand.NewSource(42)))
	scout := g.AddPlayerID(1, "scout", DEF_ATK)
	enemy := g.AddPlayerID(2, "enemy", DEF_DEF)
	scout.Class = DefuseClassFor(DEF_ATK, 0) // scout, pref 14
	scout.Alive, enemy.Alive = true, true
	scout.Pos = V3(0, 0, 0.05)
	enemy.Pos = V3(4, 0, 0.05)
	right := V3(0, -1, 0)
	drive := V3(1, 0, 0)

	w := g.defuseEngageWish(scout, enemy, 4, 14, right, drive, false)
	if w.X >= -0.2 {
		t.Errorf("scout at 4 units did not back off: wish=%v", w)
	}
}

// Two bots on the same target work different sides of it (triangulate).
func TestDefuseBotsTriangulate(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: DIFF_NORMAL, FragLim: 8},
		rand.New(rand.NewSource(43)))
	a := g.AddPlayerID(1, "a", DEF_ATK)
	b := g.AddPlayerID(2, "b", DEF_ATK)
	enemy := g.AddPlayerID(3, "enemy", DEF_DEF)
	for _, x := range []*Actor{a, b, enemy} {
		x.Alive = true
		x.Pos = V3(0, 0, 0.05)
	}
	enemy.Pos = V3(10, 0, 0.05)
	a.AI.Flank, b.AI.Flank = -1, 1
	right := V3(0, -1, 0)
	drive := V3(1, 0, 0)
	wa := g.defuseEngageWish(a, enemy, 10, 14, right, drive, false)
	wb := g.defuseEngageWish(b, enemy, 10, 14, right, drive, false)
	// their lateral components must point opposite ways
	if wa.Y*wb.Y >= 0 {
		t.Errorf("bots did not fan to opposite sides: %v vs %v", wa, wb)
	}
}

// The orb is off unless explicitly enabled, for players and bots.
func TestOrbOffByDefault(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DM, Bots: 2, Difficulty: DIFF_NORMAL, FragLim: 15},
		rand.New(rand.NewSource(44)))
	if g.Orb {
		t.Fatal("orb enabled by default")
	}
	g.Update(1.0 / 60)
	g.Player.Alive = true
	g.Player.OrbCD = 0
	g.fireOrb(g.Player)
	if len(g.Orbs) != 0 {
		t.Errorf("orb fired while disabled: %d", len(g.Orbs))
	}
	// enabled: it works
	g.Orb = true
	g.fireOrb(g.Player)
	if len(g.Orbs) != 1 {
		t.Errorf("orb did not fire when enabled: %d", len(g.Orbs))
	}
	// and every mode honours the flag
	for _, mode := range []int{MODE_DM, MODE_CTF, MODE_TDM, MODE_WAVES, MODE_DEFUSE} {
		gg := NewGameWith(Config{Mode: mode, Bots: 0, FragLim: 15}, rand.New(rand.NewSource(1)))
		if gg.Orb {
			t.Errorf("mode %d: orb on by default", mode)
		}
		gg.Orb = true
		a := gg.AddPlayerID(1, "x", 0)
		a.Alive = true
		a.OrbCD = 0
		gg.fireOrb(a)
		if len(gg.Orbs) != 1 {
			t.Errorf("mode %d: orb did not fire when enabled", mode)
		}
	}
}

// ---- limited lives + spectate ----

// A DM match with lives: dying spends a life, and once out the actor does
// not respawn.
func TestLimitedLivesDM(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 2, Difficulty: DIFF_NORMAL, FragLim: 99, Lives: 2},
		rand.New(rand.NewSource(51)))
	if !g.LivesMode() {
		t.Fatal("LivesMode false")
	}
	a := g.Actors[0]
	if a.LivesLeft != 2 {
		t.Fatalf("LivesLeft = %d, want 2", a.LivesLeft)
	}
	a.Alive = true
	a.Health = 100
	a.MaxHealth = 100
	// first death: one life spent, still can respawn
	g.damage(a, 500, g.Actors[1])
	if a.LivesLeft != 1 || a.Out {
		t.Errorf("after 1st death: lives=%d out=%v", a.LivesLeft, a.Out)
	}
	// second death: out
	a.Alive = true
	a.Health = 100
	g.damage(a, 500, g.Actors[1])
	if a.LivesLeft != 0 || !a.Out {
		t.Errorf("after 2nd death: lives=%d out=%v", a.LivesLeft, a.Out)
	}
	// run the respawn timer out: an eliminated actor must not come back
	for i := 0; i < 60*4; i++ {
		g.Update(1.0 / 60)
	}
	if a.Alive {
		t.Error("eliminated actor respawned")
	}
}

// With no lives configured, behaviour is unchanged.
func TestUnlimitedLivesDefault(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 2, Difficulty: DIFF_NORMAL, FragLim: 99},
		rand.New(rand.NewSource(52)))
	if g.LivesMode() {
		t.Fatal("LivesMode true with Lives=0")
	}
	a := g.Actors[0]
	a.Alive, a.Health = true, 100
	g.damage(a, 500, g.Actors[1])
	if a.Out {
		t.Error("actor marked out in an unlimited-lives match")
	}
	for i := 0; i < 60*4; i++ {
		g.Update(1.0 / 60)
	}
	if !a.Alive {
		t.Error("actor did not respawn in an unlimited-lives match")
	}
}

// Limited lives in TDM: when a team runs out, the other team wins.
func TestLimitedLivesTDMWin(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_TDM, Bots: 2, Difficulty: DIFF_NORMAL, FragLim: 99, Lives: 1},
		rand.New(rand.NewSource(53)))
	// kill every red actor for good
	for _, a := range g.Actors {
		if a.Team == 0 {
			a.Alive, a.Health, a.MaxHealth = true, 100, 100
			g.damage(a, 500, nil)
		}
	}
	for i := 0; i < 60*4; i++ {
		g.Update(1.0 / 60)
	}
	if !g.Over {
		t.Fatalf("match not over after a team was eliminated (red left=%d)", g.aliveWithLives(0))
	}
	if g.Winner != "BLUE WINS" {
		t.Errorf("winner = %q, want BLUE WINS", g.Winner)
	}
}

// Last rat standing in a limited-lives DM takes the match.
func TestLimitedLivesDMLastStanding(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 2, Difficulty: DIFF_NORMAL, FragLim: 99, Lives: 1},
		rand.New(rand.NewSource(54)))
	// kill all but one
	survivor := g.Actors[0]
	for _, a := range g.Actors {
		if a == survivor {
			continue
		}
		a.Alive, a.Health, a.MaxHealth = true, 100, 100
		g.damage(a, 500, survivor)
	}
	for i := 0; i < 60*4; i++ {
		g.Update(1.0 / 60)
	}
	if !g.Over {
		t.Fatal("match not over with one rat left")
	}
	if g.Winner != survivor.Name+" WINS" {
		t.Errorf("winner = %q, want %s WINS", g.Winner, survivor.Name)
	}
}

// spectateList only offers living teammates in a team mode and anyone in DM.
func TestSpectateList(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_TDM, Bots: 3, Difficulty: DIFF_NORMAL, FragLim: 15, Lives: 3},
		rand.New(rand.NewSource(55)))
	p := g.Actors[0]
	for _, a := range g.Actors {
		a.Alive = true
	}
	list := g.SpectateList(p)
	if len(list) == 0 {
		t.Fatal("no spectate targets")
	}
	for _, a := range list {
		if a == p {
			t.Error("spectate list includes the dead player")
		}
		if a.Team != p.Team {
			t.Errorf("spectate list includes an enemy %s", a.Name)
		}
	}
	// nobody alive -> empty list
	for _, a := range g.Actors {
		a.Alive = false
	}
	if got := g.SpectateList(p); len(got) != 0 {
		t.Errorf("spectate list should be empty, got %d", len(got))
	}
}

// In defuse a dead player stays dead: picking a class mid-round must not
// revive them, and only the round reset brings them back.
func TestDefuseDeathDoesNotRespawn(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_DEFUSE, Map: "defuse_street", Bots: 4, Difficulty: DIFF_NORMAL, FragLim: 8, Team: DEF_ATK},
		rand.New(rand.NewSource(61)))
	g.Update(1.0 / 60)
	pickClasses(g)
	stepDefuse(g, DefuseFreezeTime+0.2)
	p := g.Player
	if !p.Alive {
		t.Fatal("player not alive at round start")
	}
	// kill the player
	p.Health = 0
	p.Alive = false
	// the client would not ask for a class, but even if it did, no revive
	g.PickClass(p, g.PickableClasses(p.Team)[0])
	if p.Alive {
		t.Error("picking a class revived a dead player mid-round")
	}
	// several seconds pass: still dead
	for i := 0; i < 60*5; i++ {
		g.Update(1.0 / 60)
		if p.Alive {
			t.Fatal("dead player respawned mid-round")
		}
	}
	// and the spectate list has living teammates to watch
	if list := g.SpectateList(p); len(list) == 0 {
		t.Error("no teammates to spectate")
	}
}
