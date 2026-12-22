package main

import (
	"image"
	"image/png"
	"math"
	"math/rand"
	"os"
)

// headlessShot renders one frame of the game to a PNG without opening a window.
func headlessShot(path string, mode int, frames int) {
	initFog()
	buildTextures()
	rng := rand.New(rand.NewSource(7))
	g := newGame(mode, rng)
	// place player somewhere interesting
	g.Player.Pos = V3(-10, -14, 0.2)
	g.Player.Yaw = 0.6
	g.Player.Pitch = -0.05
	for i := 0; i < frames; i++ {
		g.Update(1.0 / 60.0)
	}
	// freeze the player view for the shot
	g.Player.Yaw = 0.6
	g.Player.Pitch = -0.05
	g.Player.Pos = V3(-10, -14, 0.2)
	if len(g.Actors) > 1 {
		// debug: frame the first rat up close
		b := g.Actors[1]
		g.Player.Pos = b.Pos.Add(V3(-4, -1, 0.2))
		d := b.Pos.Sub(g.Player.Pos)
		g.Player.Yaw = math.Atan2(d.Y, d.X)
		g.Player.Pitch = -0.12
		b.Yaw = g.Player.Yaw + 2.4
	}
	renderGame(g)
	postProcess()
	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i] = fb[i]
			img.Pix[i+1] = fb[i+1]
			img.Pix[i+2] = fb[i+2]
			img.Pix[i+3] = 255
		}
	}
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	png.Encode(f, img)
}
