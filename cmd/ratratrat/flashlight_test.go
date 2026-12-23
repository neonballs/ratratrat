package main

import (
	"image"
	"image/png"
	"math/rand"
	"os"
	"testing"

	rr "ratratrat"
)

func TestImpactFlashLightsScene(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0, Darkness: 0.92}, rng)
	g.Player.Pos = rr.V3(-90, -30, 0.2)
	g.Player.Yaw = 3.14159
	g.Player.Pitch = -0.1
	dir := g.Player.Facing()

	mean := func() float64 {
		renderGame(g)
		postProcess()
		s := 0.0
		for i := 0; i < SW*SH; i++ {
			o := i * 4
			s += float64(fb[o]) + float64(fb[o+1]) + float64(fb[o+2])
		}
		return s / float64(SW*SH*3)
	}

	base := mean()
	g.OrbImpactAt(g.Player.Pos.Add(dir.Mul(6)).Add(rr.V3(0, 0, 0.5)))
	flash := mean()
	// advance 0.5s: still lit
	for i := 0; i < 30; i++ {
		g.Update(1.0 / 60.0)
	}
	mid := mean()
	// advance 1.5s: gone
	for i := 0; i < 90; i++ {
		g.Update(1.0 / 60.0)
	}
	after := mean()
	t.Logf("mean lum: base=%.1f flash=%.1f +0.5s=%.1f +2s=%.1f", base, flash, mid, after)
	if flash <= base*1.5 {
		t.Errorf("orb impact flash did not light the scene: %.1f vs %.1f", flash, base)
	}
	if mid <= base*1.2 {
		t.Errorf("flash did not last long enough: %.1f vs %.1f", mid, base)
	}
	if after > base*1.1 {
		t.Errorf("flash did not fade: %.1f vs %.1f", after, base)
	}

	// same for a grenade blast
	g.ExplodeGrenade(g.Player.Pos.Add(dir.Mul(7)).Add(rr.V3(0, 0, 0.5)), g.Player)
	boom := mean()
	t.Logf("grenade blast mean lum=%.1f", boom)
	if boom <= base*1.5 {
		t.Errorf("grenade blast did not light the scene: %.1f vs %.1f", boom, base)
	}

	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = fb[i], fb[i+1], fb[i+2], 255
		}
	}
	f, _ := os.Create("/tmp/rr_boomflash.png")
	defer f.Close()
	png.Encode(f, img)
}
