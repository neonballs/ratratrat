package main

import (
	"image"
	"image/png"
	"math/rand"
	"os"
	"testing"

	rr "ratratrat"
)

func TestOrbLightsTheDark(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Saturation = 1.0
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0, Difficulty: 1, FragLim: 15,
		Darkness: 0.9}, rng)
	g.Player.Pos = rr.V3(-90, -30, 0.2)
	g.Player.Yaw = 3.14159
	g.Player.Pitch = -0.05

	render := func(withOrb bool) []byte {
		g.Orbs = nil
		if withOrb {
			dir := g.Player.Facing()
			g.Orbs = append(g.Orbs, &rr.Orb{Pos: g.Player.Pos.Add(dir.Mul(5)).Add(rr.V3(0, 0, 1.5))})
		}
		renderGame(g)
		postProcess()
		out := make([]byte, len(fb))
		copy(out, fb)
		return out
	}
	no := render(false)
	yes := render(true)

	diff, maxd := 0, 0
	for i := 0; i < SW*SH; i++ {
		o := i * 4
		d := int(yes[o]) - int(no[o])
		if d > 0 {
			diff++
			if d > maxd {
				maxd = d
			}
		}
	}
	t.Logf("orb lit %d pixels, max +%d red", diff, maxd)
	if diff < 500 {
		t.Errorf("orb barely lit anything: %d px", diff)
	}

	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = yes[i], yes[i+1], yes[i+2], 255
		}
	}
	f, _ := os.Create("/tmp/rr_orblight.png")
	defer f.Close()
	png.Encode(f, img)
}
