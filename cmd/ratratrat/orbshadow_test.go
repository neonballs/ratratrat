package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

// A light behind a pillar must not light the wall on the camera's side.
func TestOrbLightOccludedByPillar(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0, Darkness: 0.92}, rng)
	// stand facing the central platform, orb placed behind it
	g.Player.Pos = rr.V3(-30, -30, 0.2)
	g.Player.Yaw = 0.785
	g.Player.Pitch = 0
	dir := g.Player.Facing()
	front := g.Player.Pos.Add(dir.Mul(6)).Add(rr.V3(0, 0, 1.5))
	behind := g.Player.Pos.Add(dir.Mul(40)).Add(rr.V3(0, 0, 1.5))

	lum := func(orbAt *rr.Vec3) float64 {
		g.Orbs = nil
		if orbAt != nil {
			g.Orbs = append(g.Orbs, &rr.Orb{Pos: *orbAt})
		}
		renderGame(g)
		postProcess()
		s := 0.0
		for i := 0; i < SW*SH; i++ {
			o := i * 4
			s += float64(fb[o]) + float64(fb[o+1]) + float64(fb[o+2])
		}
		return s / float64(SW*SH*3)
	}
	base := lum(nil)
	inFront := lum(&front)
	hidden := lum(&behind)
	t.Logf("mean lum: none=%.1f orb in front=%.1f orb behind platform=%.1f", base, inFront, hidden)
	if inFront <= base*1.5 {
		t.Errorf("orb in front did not light the scene: %.1f vs %.1f", inFront, base)
	}
	if hidden > base*1.15 {
		t.Errorf("orb behind the platform leaked light: %.1f vs %.1f", hidden, base)
	}
}
