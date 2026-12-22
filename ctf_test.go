package ratratrat

import (
	"math/rand"
	"testing"
)

func TestCTFTeamsBalanced(t *testing.T) {
	for _, n := range []int{1, 2, 3, 5, 8} {
		g := NewSoloGame(Config{Mode: MODE_CTF, Bots: n, Difficulty: 1, FragLim: 5, Team: 0}, rand.New(rand.NewSource(1)))
		red, blue := 0, 0
		for _, a := range g.Actors {
			if a.Team == 0 {
				red++
			} else if a.Team == 1 {
				blue++
			}
		}
		if blue == 0 {
			t.Errorf("bots=%d: no blue bots (red=%d blue=%d)", n, red, blue)
		}
		if red-blue > 1 {
			t.Errorf("bots=%d: unbalanced red=%d blue=%d", n, red, blue)
		}
		t.Logf("bots=%d red=%d blue=%d", n, red, blue)
	}
	// player on blue
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 1, Difficulty: 1, FragLim: 5, Team: 1}, rand.New(rand.NewSource(2)))
	if g.Player.Team != 1 {
		t.Errorf("player team = %d, want 1", g.Player.Team)
	}
	for _, a := range g.Actors {
		if a.IsBot && a.Team != 0 {
			t.Errorf("single bot should be on red, got team %d", a.Team)
		}
	}
}
