package main

import (
	"image"
	"image/png"
	"math/rand"
	"os"
	"testing"

	rr "ratratrat"
)

func TestMolotovFireVisible(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0, Darkness: 0.85}, rng)
	g.Player.Pos = rr.V3(-90, -30, 0.2)
	g.Player.Yaw = 3.14159
	g.Player.Pitch = -0.1
	dir := g.Player.Facing()
	fp := g.Player.Pos.Add(dir.Mul(6))
	fp.Z = 0.2
	g.Fires = append(g.Fires, &rr.FireArea{Pos: fp, Radius: 3.5, Life: 3, Max: 4})

	render := func(withFire bool) []byte {
		if !withFire {
			saved := g.Fires
			g.Fires = nil
			renderGame(g)
			postProcess()
			g.Fires = saved
		} else {
			renderGame(g)
			postProcess()
		}
		out := make([]byte, len(fb))
		copy(out, fb)
		return out
	}
	no := render(false)
	yes := render(true)
	diff := 0
	for i := 0; i < SW*SH; i++ {
		o := i * 4
		if yes[o] != no[o] || yes[o+1] != no[o+1] || yes[o+2] != no[o+2] {
			diff++
		}
	}
	t.Logf("fire changed %d pixels (%.1f%% of frame)", diff, float64(diff)*100/float64(SW*SH))
	if diff < SW*SH/20 {
		t.Errorf("molotov fire is barely visible: %d px", diff)
	}
	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = yes[i], yes[i+1], yes[i+2], 255
		}
	}
	f, _ := os.Create("/tmp/rr_fire.png")
	defer f.Close()
	png.Encode(f, img)
}
