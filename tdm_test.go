package ratratrat

import (
	"math/rand"
	"testing"
)

func TestTDMMode(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_TDM, Bots: 4, Difficulty: DIFF_NORMAL, FragLim: 10}, rand.New(rand.NewSource(1)))
	if g.World == nil || g.World.Name != "tdm" {
		t.Fatalf("TDM map not loaded: %v", g.World)
	}
	// both teams present, spawning on their own side
	red, blue := 0, 0
	for _, a := range g.Actors {
		switch a.Team {
		case 0:
			red++
			if a.Pos.X > 0 {
				t.Errorf("red actor %s spawned on the blue side (x=%.0f)", a.Name, a.Pos.X)
			}
		case 1:
			blue++
			if a.Pos.X < 0 {
				t.Errorf("blue actor %s spawned on the red side (x=%.0f)", a.Name, a.Pos.X)
			}
		default:
			t.Errorf("actor %s has no team in TDM", a.Name)
		}
	}
	if red == 0 || blue == 0 {
		t.Errorf("teams missing: red=%d blue=%d", red, blue)
	}
	// team colours
	for _, a := range g.Actors {
		c := g.SkinColor(a)
		if a.Team == 0 && c != [3]byte{220, 70, 70} {
			t.Errorf("red skin = %v", c)
		}
		if a.Team == 1 && c != [3]byte{70, 120, 230} {
			t.Errorf("blue skin = %v", c)
		}
	}
	// killing an enemy scores for your team
	a := g.AddPlayerID(900, "A", 0)
	b := g.AddPlayerID(901, "B", 1)
	g.SpawnAtForTest(a, g.World.RedBase)
	g.SpawnAtForTest(b, g.World.BluBase)
	g.damage(b, 9999, a)
	if g.Scores[0] != 1 {
		t.Errorf("red score after a kill = %d, want 1", g.Scores[0])
	}
	// killing a teammate must not score
	c := g.AddPlayerID(902, "C", 0)
	g.SpawnAtForTest(c, g.World.RedBase)
	g.damage(c, 9999, a)
	if g.Scores[0] != 1 {
		t.Errorf("teamkill scored: %d", g.Scores[0])
	}
}

func TestTDMBotsFight(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_TDM, Bots: 7, Difficulty: DIFF_NORMAL, FragLim: 10}, rand.New(rand.NewSource(2)))
	for i := 0; i < 60*60 && !g.Over; i++ {
		g.Update(1.0 / 60.0)
	}
	total := g.Scores[0] + g.Scores[1]
	t.Logf("60s TDM: scores=%v over=%v", g.Scores, g.Over)
	if total == 0 {
		t.Error("no team scored in 60s of TDM")
	}
}

func TestTDMExplicitBotTeams(t *testing.T) {
	cfg := Config{Mode: MODE_TDM, Bots: 5, BotTeams: []int{0, 0, 0, 1, 1}, Difficulty: DIFF_NORMAL}
	g := NewSoloGame(cfg, rand.New(rand.NewSource(3)))
	red, blue := 0, 0
	for _, a := range g.Actors {
		if !a.IsBot {
			continue
		}
		if a.Team == 0 {
			red++
		} else {
			blue++
		}
	}
	if red != 3 || blue != 2 {
		t.Errorf("bot teams = red %d blue %d, want 3/2", red, blue)
	}
}
