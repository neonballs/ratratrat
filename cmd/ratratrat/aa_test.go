package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

// AA must smooth high-contrast edges.
func TestAASmoothsEdges(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	settings.Sharpness = 0
	settings.Fisheye = 0
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0}, rng)
	g.Player.Pos = rr.V3(-90, -30, 0.2)
	g.Player.Yaw = 3.14159
	g.Player.Pitch = -0.05

	edge := func(buf []byte) float64 {
		s, n := 0.0, 0
		for y := 100; y < 250; y++ {
			for x := 0; x < SW-1; x++ {
				o := (y*SW + x) * 4
				d := float64(buf[o]) - float64(buf[o+4])
				if d < 0 {
					d = -d
				}
				s += d
				n++
			}
		}
		return s / float64(n)
	}
	settings.AA = 0
	renderGame(g)
	postProcess()
	off := edge(fb)
	settings.AA = 2
	renderGame(g)
	postProcess()
	on := edge(fb)
	t.Logf("edge energy: AA off=%.2f AA high=%.2f", off, on)
	if on >= off {
		t.Errorf("AA did not smooth edges: %.2f vs %.2f", on, off)
	}
}
