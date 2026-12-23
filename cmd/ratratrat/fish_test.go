package main

import (
	"image"
	"image/png"
	"math/rand"
	"os"
	"testing"

	rr "ratratrat"
)

func TestFisheye(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0, Difficulty: 1, FragLim: 15}, rng)
	g.Player.Pos = rr.V3(-90, -30, 0.2)
	g.Player.Yaw = 3.14159
	g.Player.Pitch = -0.05

	settings.Fisheye = 0
	renderGame(g)
	postProcess()
	flat := make([]byte, len(fb))
	copy(flat, fb)

	settings.Fisheye = 0.8
	renderGame(g)
	postProcess()
	dist := make([]byte, len(fb))
	copy(dist, fb)

	diff := 0
	for i := 0; i < SW*SH; i++ {
		o := i * 4
		if flat[o] != dist[o] || flat[o+1] != dist[o+1] || flat[o+2] != dist[o+2] {
			diff++
		}
	}
	t.Logf("fisheye changed %d pixels", diff)
	if diff < 1000 {
		t.Errorf("fisheye had almost no effect: %d", diff)
	}

	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = dist[i], dist[i+1], dist[i+2], 255
		}
	}
	f, _ := os.Create("/tmp/rr_fisheye.png")
	defer f.Close()
	png.Encode(f, img)
}
