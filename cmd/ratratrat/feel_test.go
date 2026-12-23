package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

// A kill gives hitstop + a kill flash; a death does not.
func TestKillHitstopAndFlash(t *testing.T) {
	loadSettings()
	hitstop, killFlash, killStreak = 0, 0, 0
	rng := rand.New(rand.NewSource(1))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 1, Difficulty: 1, FragLim: 15}, rng)
	p := g.Player
	var bot *rr.Actor
	for _, a := range g.Actors {
		if a.IsBot {
			bot = a
		}
	}
	g.DamageForTest(bot, 9999, p)
	ev := g.DrainEvents()
	playEvents(g, ev, p)
	if hitstop <= 0 {
		t.Error("no hitstop on kill")
	}
	if killFlash <= 0 {
		t.Error("no kill flash on kill")
	}
	if killLabel != "BITE" {
		t.Errorf("kill label = %q", killLabel)
	}
	// a second quick kill upgrades the label
	g2 := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 2, Difficulty: 1, FragLim: 15}, rng)
	for _, a := range g2.Actors {
		if a.IsBot && a.Alive {
			g2.DamageForTest(a, 9999, g2.Player)
			playEvents(g2, g2.DrainEvents(), g2.Player)
			break
		}
	}
	if killLabel != "DOUBLE BITE" {
		t.Errorf("second kill label = %q, want DOUBLE BITE", killLabel)
	}
	// the player dying is not a kill
	killFlash = 0
	g.DamageForTest(p, 9999, bot)
	playEvents(g, g.DrainEvents(), p)
	if killFlash != 0 {
		t.Error("player death counted as a kill")
	}
}
