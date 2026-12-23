package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestSmoothTexturesBlur(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	settings.Sharpness = 0
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0}, rng)
	g.Player.Pos = rr.V3(-90, -30, 0.2)
	g.Player.Yaw = 3.14159
	g.Player.Pitch = -0.05

	hf := func(buf []byte) float64 {
		s, n := 0.0, 0
		for y := 150; y < 260; y++ {
			for x := 0; x < SW; x++ {
				o := (y*SW + x) * 4
				o2 := (y*SW + (x+1)%SW) * 4
				d := float64(buf[o]) - float64(buf[o2])
				if d < 0 {
					d = -d
				}
				s += d
				n++
			}
		}
		return s / float64(n)
	}
	settings.SmoothTextures = false
	renderGame(g)
	postProcess()
	sharp := hf(fb)
	settings.SmoothTextures = true
	renderGame(g)
	postProcess()
	blurry := hf(fb)
	t.Logf("high-freq energy: sharp=%.2f blurry=%.2f", sharp, blurry)
	if blurry >= sharp {
		t.Errorf("smooth textures did not blur: %.2f vs %.2f", blurry, sharp)
	}
}
