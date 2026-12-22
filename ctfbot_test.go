package ratratrat

import (
	"math/rand"
	"testing"
)

// CTF bots must actually move and play the objective.
func TestCTFBotsPlayObjective(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 7, Difficulty: DIFF_NORMAL, FragLim: 5}, rand.New(rand.NewSource(1)))
	dt := 1.0 / 60.0
	start := map[int]Vec3{}
	for _, a := range g.Actors {
		if a.IsBot {
			start[a.ID] = a.Pos
		}
	}
	pickups, captures := 0, 0
	prevScores := g.Scores
	moved := map[int]bool{}
	for i := 0; i < 60*60; i++ {
		g.Update(dt)
		for _, a := range g.Actors {
			if !a.IsBot {
				continue
			}
			if d := a.Pos.Dist(start[a.ID]); d > 6 {
				moved[a.ID] = true
			}
			if a.Carrying != 0 {
				pickups++
			}
		}
		if g.Scores != prevScores {
			captures++
			prevScores = g.Scores
		}
	}
	t.Logf("60s: bots moved=%d/%d, carrying samples=%d, captures=%d, scores=%v", len(moved), len(start), pickups, captures, g.Scores)
	if len(moved) < len(start)/2 {
		t.Errorf("only %d/%d bots moved", len(moved), len(start))
	}
	if pickups == 0 {
		t.Error("no bot ever picked up a flag")
	}
}

// Both teams must get objectives (red should attack the blue flag too).
func TestCTFBothTeamsHaveGoals(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 4, Difficulty: DIFF_NORMAL, FragLim: 5}, rand.New(rand.NewSource(2)))
	dt := 1.0 / 60.0
	for i := 0; i < 30; i++ {
		g.Update(dt)
	}
	for _, a := range g.Actors {
		if !a.IsBot {
			continue
		}
		if !a.AI.HasGoal {
			t.Errorf("bot %s (team %d) has no goal", a.Name, a.Team)
		}
	}
}
