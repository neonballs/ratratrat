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

func TestWallRunModelRoll(t *testing.T) {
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
	// bot wall-running along the -X wall, facing +Y (wall on its left)
	bot.Pos = rr.V3(-38.45, -14, 3.2)
	bot.Yaw = math.Pi / 2
	bot.WallRun = true
	bot.WallRoll = -1.35
	// look at the bot from the open side (+X), slightly behind
	g.Player.Pos = rr.V3(-30, -20, 3.2)
	d := bot.Pos.Sub(g.Player.Pos)
	g.Player.Yaw = math.Atan2(d.Y, d.X)
	g.Player.Pitch = -0.05
	renderGame(g)
	postProcess()
	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = fb[i], fb[i+1], fb[i+2], 255
		}
	}
	f, _ := os.Create("/tmp/rr_wallrun.png")
	defer f.Close()
	png.Encode(f, img)
}
