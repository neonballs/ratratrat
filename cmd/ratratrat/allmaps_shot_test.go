package main

import (
	"math"
	"math/rand"
	"testing"

	rr "ratratrat"
)

// Every map must render a frame without crashing and produce non-black pixels.
func TestAllMapsRender(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	for _, mi := range rr.Maps {
		rng := rand.New(rand.NewSource(3))
		g := rr.NewSoloGame(rr.Config{Mode: mi.Mode, Map: mi.Name, Bots: 0, Difficulty: 1, FragLim: 15}, rng)
		if g.MapName != mi.Name {
			t.Errorf("%s: game map = %q", mi.Name, g.MapName)
		}
		p := g.Player
		p.Pos = g.World.Spawns[0]
		// look toward the middle of the map
		dx := -p.Pos.X
		dy := -p.Pos.Y
		if math.Hypot(dx, dy) < 1 {
			dx, dy = 1, 0
		}
		p.Yaw = math.Atan2(dy, dx)
		p.Pitch = 0.02
		renderGame(g)
		postProcess()
		lit := 0
		for i := 0; i < SW*SH; i++ {
			o := i * 4
			if fb[o]+fb[o+1]+fb[o+2] > 30 {
				lit++
			}
		}
		if lit < SW*SH/10 {
			t.Errorf("%s: render is almost black (%d lit px)", mi.Name, lit)
		}
		t.Logf("%-14s rendered, %d%% lit", mi.Name, lit*100/(SW*SH))
	}
}
