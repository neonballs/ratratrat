package main

import (
	"math"
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestNameTagProjection(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	rng := rand.New(rand.NewSource(5))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 1, Difficulty: 1, FragLim: 15}, rng)
	var bot *rr.Actor
	for _, a := range g.Actors {
		if a.IsBot {
			bot = a
		}
	}
	// put the bot in the open, 8 units in front of the player
	g.Player.Pos = rr.V3(-40, -60, 0.1)
	g.Player.Yaw = 0
	g.Player.Pitch = 0
	bot.Pos = rr.V3(-40+8, -60, 0.1)
	renderGame(g)
	sx, sy, ok := nameTagPos(g, bot)
	if !ok {
		t.Fatal("name tag not projected for a bot directly in view")
	}
	if sx < float64(SCRW)*0.3 || sx > float64(SCRW)*0.7 {
		t.Errorf("name tag x off-centre: %.0f", sx)
	}
	if sy < 0 || sy > float64(SCRH) {
		t.Errorf("name tag y off-screen: %.0f", sy)
	}
	t.Logf("name tag at (%.0f, %.0f)", sx, sy)

	// behind the player: no tag
	g.Player.Yaw = math.Pi
	renderGame(g)
	if _, _, ok := nameTagPos(g, bot); ok {
		t.Error("name tag visible for a bot behind the camera")
	}

	// behind a wall: no tag (the central platform blocks the line of sight)
	g.Player.Pos = rr.V3(-20, 0, 0.1)
	g.Player.Yaw = 0
	bot.Pos = rr.V3(0, 0, 0.1)
	renderGame(g)
	if _, _, ok := nameTagPos(g, bot); ok {
		t.Error("name tag visible through a wall")
	}
}
