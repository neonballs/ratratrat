package main

import (
	"math"
	"math/rand"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	rr "ratratrat"
)

// The defuse HUD must draw in every phase and bomb state without panicking.
func TestDefuseHUDDraws(t *testing.T) {
	initUI()
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: 1, FragLim: 8, Team: 0},
		rand.New(rand.NewSource(1)))
	screenImg = ebiten.NewImage(SW, SH)
	screen := screenImg
	hudCam = &Camera{Pos: rr.V3(-60, 0, 1.6), Yaw: 0, Pitch: 0}
	// freeze
	drawHUD(g, screen)
	// live, carried by the player, standing in a site
	g.Def.Phase = rr.DEF_LIVE
	g.Def.Bomb.State = rr.BOMB_CARRIED
	g.Def.Bomb.Carrier = g.Player.ID
	g.Player.Pos = rr.V3(g.Def.Sites[0].X, g.Def.Sites[0].Y, 0.05)
	drawHUD(g, screen)
	// planted, defender defusing
	g.Def.Bomb.State = rr.BOMB_PLANTED
	g.Def.Bomb.Site = 1
	g.Def.Bomb.Fuse = 12
	g.Player.Team = rr.DEF_DEF
	g.Player.Pos = rr.V3(g.Def.Sites[1].X, g.Def.Sites[1].Y, 0.05)
	drawHUD(g, screen)
	// dropped / defused / exploded
	for _, st := range []int{rr.BOMB_DROPPED, rr.BOMB_DEFUSED, rr.BOMB_EXPLODED} {
		g.Def.Bomb.State = st
		drawHUD(g, screen)
	}
	// markers when the camera looks away from the sites (edge clamping)
	hudCam = &Camera{Pos: rr.V3(-60, 0, 1.6), Yaw: math.Pi, Pitch: 0}
	g.Def.Bomb.State = rr.BOMB_CARRIED
	drawHUD(g, screen)
}

// CTF must draw base + flag markers and the objective line.
func TestCTFMarkersDraw(t *testing.T) {
	initUI()
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_CTF, Map: "ctf", Bots: 2, Difficulty: 1, FragLim: 5, Team: 0},
		rand.New(rand.NewSource(2)))
	screenImg = ebiten.NewImage(SW, SH)
	hudCam = &Camera{Pos: rr.V3(0, 0, 1.6), Yaw: 0, Pitch: 0}
	drawHUD(g, screenImg)
	// carrying the enemy flag
	g.Player.Carrying = 1
	drawHUD(g, screenImg)
	// and looking the other way (markers clamp to the edge)
	hudCam = &Camera{Pos: rr.V3(0, 0, 1.6), Yaw: math.Pi / 2, Pitch: 0}
	drawHUD(g, screenImg)
}

// The dead spectate camera must actually move when cycled, in defuse and in
// limited-lives DM/TDM.
func TestSpectateCycleMoves(t *testing.T) {
	initUI()
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()

	// defuse: 3 living teammates, all in a line at different distances
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DEFUSE, Map: "defuse_street", Bots: 8, Difficulty: 1, FragLim: 8, Team: 0},
		rand.New(rand.NewSource(7)))
	g.Update(1.0 / 60)
	p := g.Player
	p.Alive = false
	for _, a := range g.Actors {
		a.Alive = true
	}
	// put every living teammate somewhere distinct
	i := 0
	for _, a := range g.Actors {
		if a == p || !a.Alive {
			continue
		}
		a.Pos = rr.V3(float64(i)*12, 0, 0.1)
		a.Yaw = float64(i) * 0.5
		i++
	}
	list := g.SpectateList(p)
	if len(list) < 2 {
		t.Fatalf("need 2+ teammates to cycle, got %d", len(list))
	}
	spectateIdx = 0
	first := spectateTarget(g, p)
	if first == nil {
		t.Fatal("no spectate target")
	}
	cycleSpectate(g, p, 1)
	second := spectateTarget(g, p)
	if second == nil {
		t.Fatal("no second target")
	}
	if second == first {
		t.Errorf("cycling did not change the target (still %s)", first.Name)
	}
	// cycling all the way round returns to the start
	for n := 0; n < len(list)-1; n++ {
		cycleSpectate(g, p, 1)
	}
	if back := spectateTarget(g, p); back != first {
		t.Errorf("full cycle landed on %v, want %v", back, first)
	}

	// limited-lives DM: same cycling, over all living actors
	g2 := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 3, Difficulty: 1, FragLim: 99, Lives: 3},
		rand.New(rand.NewSource(8)))
	g2.Update(1.0 / 60)
	p2 := g2.Player
	p2.Alive = false
	p2.Out = true
	list2 := g2.SpectateList(p2)
	if len(list2) < 2 {
		t.Fatalf("dm spectate list = %d", len(list2))
	}
	spectateIdx = 0
	a := spectateTarget(g2, p2)
	cycleSpectate(g2, p2, 1)
	b := spectateTarget(g2, p2)
	if a == b {
		t.Errorf("dm cycling did not change target (still %s)", a.Name)
	}
}
