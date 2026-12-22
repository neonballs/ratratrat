package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestDeathBurstSpawnsLight(t *testing.T) {
	loadSettings()
	settings.DeathColorOn = true
	settings.DeathColor = [3]int{0, 255, 0}
	settings.DeathColorStrength = 1.0
	rng := rand.New(rand.NewSource(3))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 1, Difficulty: 1, FragLim: 15}, rng)
	// kill the bot
	var bot *rr.Actor
	for _, a := range g.Actors {
		if a.IsBot {
			bot = a
		}
	}
	if bot == nil {
		t.Fatal("no bot")
	}
	g.DamageForTest(bot, 999, g.Player)
	ev := g.DrainEvents()
	before := len(g.Lights)
	playEvents(g, ev, g.Player)
	if len(g.Lights) <= before {
		t.Fatal("death event did not spawn a light")
	}
	last := g.Lights[len(g.Lights)-1]
	if last.Col != [3]byte{0, 255, 0} {
		t.Errorf("death light colour = %v, want green", last.Col)
	}

	// toggled off: no light
	settings.DeathColorOn = false
	g2 := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 1, Difficulty: 1, FragLim: 15}, rng)
	var bot2 *rr.Actor
	for _, a := range g2.Actors {
		if a.IsBot {
			bot2 = a
		}
	}
	g2.DamageForTest(bot2, 999, g2.Player)
	ev2 := g2.DrainEvents()
	playEvents(g2, ev2, g2.Player)
	if len(g2.Lights) != 0 {
		t.Errorf("death burst spawned %d lights while off", len(g2.Lights))
	}
}
