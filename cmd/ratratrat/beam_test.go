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

// A beam fired behind a wall must not show through the wall.
func TestBeamOccludedByWall(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0, Difficulty: 1, FragLim: 15}, rng)
	// stand in front of the raised centre platform, looking straight at it
	g.Player.Pos = rr.V3(-12, -12, 0.2)
	g.Player.Yaw = math.Atan2(1, 1) // toward the platform centre
	g.Player.Pitch = 0.05
	renderGame(g) // no beams: baseline
	base := make([]byte, len(fb))
	copy(base, fb)

	// a beam far behind a wall: put it at the far side of the arena
	// a beam on the far side of the platform, directly in the line of sight
	g.Beams = append(g.Beams, &rr.Beam{
		A: rr.V3(8, 8, 1.5), B: rr.V3(12, 12, 3.5),
		Life: 1, Max: 1, Color: [3]byte{120, 255, 160},
	})
	renderGame(g)
	diff := 0
	for i := 0; i < SW*SH; i++ {
		o := i * 4
		if fb[o] != base[o] || fb[o+1] != base[o+1] || fb[o+2] != base[o+2] {
			diff++
		}
	}
	if diff > 0 {
		t.Errorf("%d pixels changed — beam drawn through a wall", diff)
	}

	// and a beam right in front of the camera must be visible
	dir := g.Player.Facing()
	a := g.Player.EyePos().Add(dir.Mul(2))
	b := a.Add(dir.Mul(6))
	// perpendicular to the view so it covers plenty of pixels
	b = a.Add(rr.V3(-dir.Y, dir.X, 0).Mul(4))
	g.Beams = []*rr.Beam{{A: a, B: b, Life: 1, Max: 1, Color: [3]byte{120, 255, 160}}}
	renderGame(g)
	diff = 0
	for i := 0; i < SW*SH; i++ {
		o := i * 4
		if fb[o] != base[o] || fb[o+1] != base[o+1] || fb[o+2] != base[o+2] {
			diff++
		}
	}
	if diff == 0 {
		t.Error("beam in front of the camera was not drawn at all")
	}
	t.Logf("visible beam pixels: %d", diff)

	img := image.NewRGBA(image.Rect(0, 0, SW, SH))
	for y := 0; y < SH; y++ {
		for x := 0; x < SW; x++ {
			i := (y*SW + x) * 4
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = fb[i], fb[i+1], fb[i+2], 255
		}
	}
	f, _ := os.Create("/tmp/rr_beam.png")
	defer f.Close()
	png.Encode(f, img)
}
