package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestRomanNumerals(t *testing.T) {
	cases := map[int]string{1: "I", 2: "II", 3: "III", 4: "IV", 5: "V", 6: "VI", 9: "IX", 10: "X", 11: "XI", 14: "XIV", 15: "XV", 19: "XIX", 20: "XX"}
	for n, want := range cases {
		if got := romanNumeral(n); got != want {
			t.Errorf("romanNumeral(%d) = %q, want %q", n, got, want)
		}
	}
	if romanNumeral(0) != "" {
		t.Error("romanNumeral(0) should be empty")
	}
}

func TestStreakMilestones(t *testing.T) {
	want := map[int]string{3: "KILLING SPREE", 5: "RAMPAGE", 7: "UNSTOPPABLE", 10: "GODLIKE", 15: "LEGENDARY", 20: "RAT GOD"}
	for n, w := range want {
		got, ok := streakMilestone(n)
		if !ok || got != w {
			t.Errorf("streakMilestone(%d) = %q, %v; want %q", n, got, ok, w)
		}
	}
	for _, n := range []int{1, 2, 4, 6, 8, 9, 11} {
		if _, ok := streakMilestone(n); ok {
			t.Errorf("streakMilestone(%d) should not fire", n)
		}
	}
}

// Killing three times without dying shows a streak message; dying resets it.
func TestKillStreakCountsAndResets(t *testing.T) {
	loadSettings()
	hitstop, killFlash, killStreak = 0, 0, 0
	streak, streakMsg, streakMsgT = 0, "", 0
	hitCombo, hitComboT = 0, 0
	rng := rand.New(rand.NewSource(1))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 3, Difficulty: 1, FragLim: 50}, rng)
	p := g.Player
	var bot *rr.Actor
	for _, a := range g.Actors {
		if a.IsBot {
			bot = a
			break
		}
	}
	for i := 0; i < 3; i++ {
		bot.Alive = true
		bot.Health = 100
		g.DamageForTest(bot, 9999, p)
		playEvents(g, g.DrainEvents(), p)
	}
	if streak != 3 {
		t.Errorf("streak = %d, want 3", streak)
	}
	if streakMsg != "KILLING SPREE" {
		t.Errorf("streak message = %q, want KILLING SPREE", streakMsg)
	}
	if streakMsgT <= 0 {
		t.Error("streak message timer not set")
	}
	// dying resets the streak
	g.DamageForTest(p, 9999, bot)
	playEvents(g, g.DrainEvents(), p)
	if streak != 0 {
		t.Errorf("streak after death = %d, want 0", streak)
	}
	if streakMsg != "" {
		t.Errorf("streak message not cleared on death: %q", streakMsg)
	}
}

// Hit marks from a grenade bump the client-side combo counter (roman numeral).
func TestClientHitCombo(t *testing.T) {
	loadSettings()
	hitCombo, hitComboT = 0, 0
	streak, streakMsg, streakMsgT = 0, "", 0
	killFlash = 0
	rng := rand.New(rand.NewSource(2))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 2, Difficulty: 1, FragLim: 50}, rng)
	p := g.Player
	for _, a := range g.Actors {
		if a.IsBot {
			g.DamageForTest(a, 1, p) // non-lethal hits
		}
	}
	playEvents(g, g.DrainEvents(), p)
	if hitCombo == 0 {
		t.Error("hitmarks did not bump the combo counter")
	}
	if hitComboT <= 0 {
		t.Error("combo timer not set")
	}
}
