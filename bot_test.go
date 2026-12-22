package main

import (
	"math"
	"math/rand"
	"testing"
)

func TestWavesBotsOnlyHuntPlayer(t *testing.T) {
	initFog()
	buildTextures()
	rng := rand.New(rand.NewSource(3))
	g := NewGame(MODE_WAVES, rng)
	for i := 0; i < 600 && len(g.Actors) < 4; i++ {
		g.update(1.0 / 60.0)
	}
	if len(g.Actors) < 4 {
		t.Fatalf("no bots spawned, actors=%d", len(g.Actors))
	}
	prevBotDeaths := 0
	prevPlayerFrags := 0
	for i := 0; i < 60*30; i++ {
		g.update(1.0 / 60.0)
		botDeaths := 0
		for _, a := range g.Actors {
			if a.IsBot {
				botDeaths += a.Deaths
			}
		}
		if botDeaths > prevBotDeaths && g.Player.Frags == prevPlayerFrags {
			t.Fatalf("a bot died without the player getting a frag (bot-vs-bot kill)")
		}
		prevBotDeaths = botDeaths
		prevPlayerFrags = g.Player.Frags
	}
	t.Logf("30s sim: player frags=%d hp=%d botdeaths=%d", g.Player.Frags, g.Player.Health, prevBotDeaths)
}

func TestBotsNeedSight(t *testing.T) {
	initFog()
	buildTextures()
	rng := rand.New(rand.NewSource(5))
	g := NewGame(MODE_DM, rng)
	b := g.Actors[1]
	b.Pos = V3(0, -20, 0.1)
	g.Player.Pos = V3(0, -30, 0.1)
	// facing away from the player
	b.Yaw = math.Atan2(-20-(-30), 0) // +Y, away
	if g.botCanSee(b, g.Player) {
		t.Error("bot should not see player while facing away")
	}
	// face the player directly
	b.Yaw = math.Atan2(-30-(-20), 0) // -Y, toward
	if !g.botCanSee(b, g.Player) {
		t.Error("bot should see player when facing them in the open")
	}
	// too far away
	g.Player.Pos = V3(0, 60, 0.1)
	if g.botCanSee(b, g.Player) {
		t.Error("bot should not see player beyond sight range")
	}
}
