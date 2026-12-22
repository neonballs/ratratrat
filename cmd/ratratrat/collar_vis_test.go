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

func TestCollarVisible(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	settings.Bloom = 0
	settings.Vignette = 0
	settings.Scanlines = 0
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 1, Difficulty: 1, FragLim: 15}, rng)
	var bot *rr.Actor
	for _, a := range g.Actors {
		if a.IsBot {
			bot = a
		}
	}
	// bright magenta collar so it stands out
	bot.Collar = [3]byte{90, 230, 110}
	// stand the player 5 units away looking at the bot
	bot.Pos = rr.V3(-10, -10, 0.1)
	bot.Yaw = 0.9
	g.Player.Pos = rr.V3(-10+4.5, -10+1.2, 0.1)
	d := bot.Pos.Sub(g.Player.Pos)
	g.Player.Yaw = math.Atan2(d.Y, d.X)
	g.Player.Pitch = -0.08
	renderGame(g)
	postProcess()

	mag := 0
	for i := 0; i < SW*SH; i++ {
		o := i * 4
		r, gg, b := int(fb[o]), int(fb[o+1]), int(fb[o+2])
		if gg > 110 && gg-r > 45 && gg-b > 45 {
			mag++
		}
	}
	t.Logf("magenta collar pixels: %d", mag)
	if mag < 40 {
		t.Errorf("collar not visible: only %d collar pixels", mag)
	}
	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = fb[i], fb[i+1], fb[i+2], 255
		}
	}
	f, _ := os.Create("/tmp/rr_collar.png")
	defer f.Close()
	png.Encode(f, img)
}
