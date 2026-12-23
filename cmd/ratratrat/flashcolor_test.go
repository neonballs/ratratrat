package main

import (
	"image"
	"image/png"
	"math"
	"math/rand"
	"os"
	"testing"

	rr "ratratrat"
)

// The flashlight must restore colour in the cone, not just add grey:
// the lit-dark render should be close to the normally-lit render.
func TestFlashlightRestoresColour(t *testing.T) {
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
		Darkness: 0.85, Flashlight: true}, rng)
	g.Player.Pos = rr.V3(-90, -30, 0.2)
	g.Player.Yaw = 3.14159
	g.Player.Pitch = -0.05

	save := func() []byte {
		renderGame(g)
		postProcess()
		out := make([]byte, len(fb))
		copy(out, fb)
		return out
	}
	// normal, un-darkened reference
	g.Darkness = 0
	g.Player.Flashlight = false
	normal := save()

	// darkened with the torch on
	g.Darkness = 0.85
	g.Player.Flashlight = true
	lit := save()

	// darkened, torch off
	g.Player.Flashlight = false
	dark := save()

	// mean RGB in the centre region
	meanRGB := func(buf []byte) (float64, float64, float64) {
		var sr, sg, sb float64
		n := 0.0
		for y := SH/2 - 40; y < SH/2+40; y++ {
			for x := SW/2 - 40; x < SW/2+40; x++ {
				o := (y*SW + x) * 4
				sr += float64(buf[o])
				sg += float64(buf[o+1])
				sb += float64(buf[o+2])
				n++
			}
		}
		return sr / n, sg / n, sb / n
	}
	nr, ng, nb := meanRGB(normal)
	lr, lg, lb := meanRGB(lit)
	dr, dg, db := meanRGB(dark)
	dist := func(r1, g1, b1, r2, g2, b2 float64) float64 {
		return math.Sqrt((r1-r2)*(r1-r2) + (g1-g2)*(g1-g2) + (b1-b2)*(b1-b2))
	}
	dLit := dist(lr, lg, lb, nr, ng, nb)
	dDark := dist(dr, dg, db, nr, ng, nb)
	t.Logf("normal=(%.0f,%.0f,%.0f) lit=(%.0f,%.0f,%.0f) dark=(%.0f,%.0f,%.0f)",
		nr, ng, nb, lr, lg, lb, dr, dg, db)
	t.Logf("distance to normal: lit=%.1f dark=%.1f", dLit, dDark)
	if dLit >= dDark*0.6 {
		t.Errorf("flashlight did not bring the centre close to normal: lit %.1f vs dark %.1f", dLit, dDark)
	}

	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = lit[i], lit[i+1], lit[i+2], 255
		}
	}
	f, _ := os.Create("/tmp/rr_flash_colour.png")
	defer f.Close()
	png.Encode(f, img)
}
