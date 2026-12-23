package main

import (
	"math"
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestMipsBuiltAndUsed(t *testing.T) {
	buildTextures()
	for i, tex := range textures {
		if len(tex.Mips) != 6 {
			t.Errorf("texture %d: %d mip levels, want 6 (32..1)", i, len(tex.Mips))
			continue
		}
		if tex.Mips[0].N != TS || tex.Mips[5].N != 1 {
			t.Errorf("texture %d: mip sizes wrong: %d..%d", i, tex.Mips[0].N, tex.Mips[5].N)
		}
	}
	// render a scene and confirm distant triangles get lod > 0
	initFog()
	loadSettings()
	applyResolution()
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0}, rng)
	g.Player.Pos = rr.V3(-60, -60, 0.2)
	g.Player.Yaw = 0.785
	renderGame(g)
	lods := map[int]int{}
	for i, n := range lodCounts {
		if n > 0 {
			lods[i] = n
		}
	}
	t.Logf("tri lods: %v", lods)
	if len(lods) < 2 {
		t.Errorf("all triangles used the same mip level: %v", lods)
	}
	_ = math.Abs
}
