package main

import (
	"math/rand"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"

	rr "ratratrat"
)

// The HUD must draw in every mode: DM, CTF, TDM, WAVES and DEFUSE, including
// the scoreboard, objective line and opening how-to card.
func TestHUDAllModes(t *testing.T) {
	initUI()
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	screenImg = ebiten.NewImage(SW, SH)

	for _, mode := range []int{rr.MODE_DM, rr.MODE_CTF, rr.MODE_TDM, rr.MODE_WAVES, rr.MODE_DEFUSE} {
		cfg := rr.Config{Mode: mode, Bots: 3, Difficulty: 1, FragLim: 15, Team: 0}
		g := rr.NewSoloGame(cfg, rand.New(rand.NewSource(3)))
		if g.Player == nil {
			t.Fatalf("mode %d: no player", mode)
		}
		hudCam = &Camera{Pos: rr.V3(0, 0, 1.6), Yaw: 0, Pitch: 0}
		g.Time = 1.0 // inside the how-to card window
		drawHUD(g, screenImg)
		g.Time = 30.0 // card gone
		drawHUD(g, screenImg)
	}
}
