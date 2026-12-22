package ratratrat

import (
	"math/rand"
	"testing"
)

func TestFogReducesBotSight(t *testing.T) {
	mk := func(fog, dark float64, flash bool) float64 {
		g := NewGameWith(Config{Mode: MODE_DM, Bots: 0, Difficulty: DIFF_HARD, Fog: fog, Darkness: dark}, rand.New(rand.NewSource(1)))
		p := g.AddPlayerID(1, "P", -1)
		b := g.AddBot(-1)
		p.Flashlight = flash
		// walk the player away until the bot can't see them
		max := 0.0
		for d := 1.0; d < 60; d += 0.5 {
			b.Pos = V3(-34, -30, 0.1)
			p.Pos = V3(-34+d, -30, 0.1)
			b.Yaw = 0 // looking +X toward the player
			b.Pitch = 0
			if g.botCanSee(b, p) {
				max = d
			}
		}
		return max
	}
	clear := mk(0, 0, false)
	foggy := mk(0.8, 0, false)
	dark := mk(0, 0.8, false)
	lit := mk(0.8, 0, true)
	t.Logf("sight: clear=%.1f fog=%.1f dark=%.1f fog+flashlight=%.1f", clear, foggy, dark, lit)
	if foggy >= clear {
		t.Errorf("fog did not reduce sight: %v vs %v", foggy, clear)
	}
	if dark >= clear {
		t.Errorf("darkness did not reduce sight: %v vs %v", dark, clear)
	}
	if lit <= foggy {
		t.Errorf("flashlight did not extend visibility in fog: %v vs %v", lit, foggy)
	}
}

func TestBotsToggleFlashlight(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 4, Difficulty: DIFF_HARD, Flashlight: true}, rand.New(rand.NewSource(2)))
	toggles := 0
	prev := map[int]bool{}
	for i := 0; i < 60*20; i++ {
		g.Update(1.0 / 60.0)
		for _, a := range g.Actors {
			if a.IsBot {
				if prev[a.ID] != a.Flashlight {
					toggles++
				}
				prev[a.ID] = a.Flashlight
			}
		}
	}
	t.Logf("flashlight toggles in 20s: %d", toggles)
	if toggles == 0 {
		t.Error("bots never changed their flashlight state")
	}
}
