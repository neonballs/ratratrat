package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestViewShakeFromHurtAndFire(t *testing.T) {
	loadSettings()
	settings.ShakeScale = 1.0
	viewShake = 0
	rng := rand.New(rand.NewSource(1))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 1, Difficulty: 1, FragLim: 15}, rng)
	p := g.Player

	// being hit raises the shake
	viewShake = 0
	playEvents(g, []rr.Event{{Kind: "hurt", Actor: p.ID, Pos: p.Pos}}, p)
	if viewShake < 0.5 {
		t.Errorf("hurt shake too small: %v", viewShake)
	}
	hurtShake := viewShake

	// firing raises a smaller shake
	viewShake = 0
	playEvents(g, []rr.Event{{Kind: "shotgun", Actor: p.ID, Pos: p.Pos}}, p)
	fireShake := viewShake
	if fireShake <= 0 {
		t.Error("firing gave no shake")
	}
	if fireShake >= hurtShake {
		t.Errorf("fire shake (%v) should be smaller than hurt shake (%v)", fireShake, hurtShake)
	}
	// someone else's event does not shake you
	viewShake = 0
	playEvents(g, []rr.Event{{Kind: "hurt", Actor: 99999, Pos: p.Pos}}, p)
	if viewShake != 0 {
		t.Errorf("other player's hurt shook us: %v", viewShake)
	}
	t.Logf("hurt=%v fire=%v", hurtShake, fireShake)
}

func TestShakeScaleSlider(t *testing.T) {
	loadSettings()
	settings.ShakeScale = 0
	if settings.ShakeScale != 0 {
		t.Fatal("slider did not set 0")
	}
	// sanity: default is 1
	settings.ShakeScale = 1.0
	def := defaultSettings()
	if def.ShakeScale != 1.0 {
		t.Errorf("default shake scale = %v", def.ShakeScale)
	}
}

// The shake must fade back to zero on its own.
func TestViewShakeDecays(t *testing.T) {
	viewShake = 0.75
	dt := 1.0 / 60.0
	for i := 0; i < 30; i++ {
		decayViewShake(dt)
	}
	if viewShake != 0 {
		t.Errorf("shake did not decay to zero: %v", viewShake)
	}
	// and stays at zero
	decayViewShake(dt)
	if viewShake != 0 {
		t.Errorf("shake went negative: %v", viewShake)
	}
}

// Distant explosions must not shake the player; nearby ones should.
func TestExplosionShakeIsDistanceBased(t *testing.T) {
	loadSettings()
	viewShake = 0
	rng := rand.New(rand.NewSource(2))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 0, Difficulty: 1, FragLim: 15}, rng)
	p := g.Player

	// far explosion (40 units away): no shake
	viewShake = 0
	playEvents(g, []rr.Event{{Kind: "explode", Pos: p.Pos.Add(rr.V3(40, 0, 0))}}, p)
	if viewShake != 0 {
		t.Errorf("far explosion shook the player: %v", viewShake)
	}

	// close explosion (3 units): strong shake
	playEvents(g, []rr.Event{{Kind: "explode", Pos: p.Pos.Add(rr.V3(3, 0, 0))}}, p)
	if viewShake < 0.5 {
		t.Errorf("near explosion shake too weak: %v", viewShake)
	}
	t.Logf("near explosion shake=%v", viewShake)
}
