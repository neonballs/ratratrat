package ratratrat

import (
	"math/rand"
	"testing"
)

// CTF spawns must be on your own side of the map.
func TestCTFSpawnsAreOnOwnSide(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 8, Difficulty: DIFF_NORMAL, FragLim: 5}, rand.New(rand.NewSource(1)))
	redBase := g.World.RedBase
	blueBase := g.World.BluBase
	reds, blues := 0, 0
	for _, a := range g.Actors {
		switch a.Team {
		case 0:
			reds++
			if a.Pos.Dist(redBase) > a.Pos.Dist(blueBase) {
				t.Errorf("red actor %s spawned on the blue side (x=%.1f)", a.Name, a.Pos.X)
			}
		case 1:
			blues++
			if a.Pos.Dist(blueBase) > a.Pos.Dist(redBase) {
				t.Errorf("blue actor %s spawned on the red side (x=%.1f)", a.Name, a.Pos.X)
			}
		}
	}
	if reds == 0 || blues == 0 {
		t.Fatalf("teams missing: reds=%d blues=%d", reds, blues)
	}
	// and after several respawns they must still be on their own side
	for i := 0; i < 6; i++ {
		for _, a := range g.Actors {
			g.respawn(a)
			if a.Team == 0 && a.Pos.Dist(redBase) > a.Pos.Dist(blueBase) {
				t.Errorf("red respawn on the wrong side (x=%.1f)", a.Pos.X)
			}
			if a.Team == 1 && a.Pos.Dist(blueBase) > a.Pos.Dist(redBase) {
				t.Errorf("blue respawn on the wrong side (x=%.1f)", a.Pos.X)
			}
		}
	}
	t.Logf("reds=%d blues=%d all on their own side", reds, blues)
}

// Capturing a flag must set the score banner state and emit a score event.
func TestCTFCaptureFeedback(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 0, FragLim: 5}, rand.New(rand.NewSource(2)))
	p := g.Player
	p.Team = 0
	g.SpawnAtForTest(p, g.World.RedBase)
	// carry the blue flag to the red base
	blueFlag := g.Flags[1]
	blueFlag.Carrier = p
	blueFlag.AtBase = false
	p.Carrying = 2
	g.DrainEvents()
	for i := 0; i < 3; i++ {
		g.Update(1.0 / 60.0)
	}
	if g.Scores[0] != 1 {
		t.Fatalf("red score = %d, want 1", g.Scores[0])
	}
	if g.ScoreFlash <= 0 {
		t.Error("no score flash set")
	}
	if g.ScoreTeam != 0 {
		t.Errorf("ScoreTeam = %d, want 0", g.ScoreTeam)
	}
	ev := g.DrainEvents()
	saw := false
	for _, e := range ev {
		if e.Kind == "score" {
			saw = true
			if e.Actor != 0 {
				t.Errorf("score event team = %d, want 0", e.Actor)
			}
		}
	}
	if !saw {
		t.Error("no score event emitted")
	}
	// and the banner decays
	for i := 0; i < 60*4; i++ {
		g.Update(1.0 / 60.0)
	}
	if g.ScoreFlash > 0 {
		t.Errorf("score flash did not decay: %v", g.ScoreFlash)
	}
}

// You must be literally touching your own flag to deposit the enemy flag.
func TestCTFDepositRequiresTouching(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 0, FragLim: 5}, rand.New(rand.NewSource(3)))
	p := g.Player
	p.Team = 0
	g.SpawnAtForTest(p, g.World.RedBase)

	// 2.5 units from the base: NOT a capture any more
	p.Pos = g.World.RedBase.Add(V3(2.5, 0, 0))
	g.Flags[1].Carrier = p
	g.Flags[1].AtBase = false
	p.Carrying = 2
	for i := 0; i < 10; i++ {
		g.Update(1.0 / 60.0)
	}
	if g.Scores[0] != 0 {
		t.Errorf("captured from 2.5 units away (score %d)", g.Scores[0])
	}
	if p.Carrying != 2 {
		t.Errorf("lost the flag without touching the base: carrying=%d", p.Carrying)
	}

	// now touch it
	p.Pos = g.World.RedBase.Add(V3(CaptureRadius*0.5, 0, 0))
	for i := 0; i < 10; i++ {
		g.Update(1.0 / 60.0)
	}
	if g.Scores[0] != 1 {
		t.Errorf("no capture when touching the base (score %d)", g.Scores[0])
	}
	if p.Carrying != 0 {
		t.Errorf("still carrying after capture: %d", p.Carrying)
	}
}

// Blue cannot score while their own flag is away from home.
func TestCTFCannotScoreWithoutOwnFlag(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 0, FragLim: 5}, rand.New(rand.NewSource(4)))
	p := g.Player
	p.Team = 1 // blue
	g.SpawnAtForTest(p, g.World.BluBase)
	// blue has the red flag, but blue's own flag is being carried by an enemy
	redFlag := g.Flags[0]
	redFlag.Carrier = p
	redFlag.AtBase = false
	p.Carrying = 1
	enemy := g.Actors[0]
	if enemy == p {
		enemy = g.AddPlayerID(99, "ENEMY", 0)
	}
	enemy.Team = 0
	g.SpawnAtForTest(enemy, g.World.RedBase)
	blueFlag := g.Flags[1]
	blueFlag.Carrier = enemy
	blueFlag.AtBase = false
	for i := 0; i < 10; i++ {
		g.Update(1.0 / 60.0)
	}
	if g.Scores[1] != 0 {
		t.Errorf("blue scored while their flag was taken: %d", g.Scores[1])
	}
	if p.Carrying != 1 {
		t.Errorf("blue lost the flag while waiting: carrying=%d", p.Carrying)
	}
	// bring blue's flag home -> now the cap counts
	blueFlag.Carrier = nil
	blueFlag.AtBase = true
	blueFlag.Pos = g.World.BluBase
	for i := 0; i < 10; i++ {
		g.Update(1.0 / 60.0)
	}
	if g.Scores[1] != 1 {
		t.Errorf("blue did not score with their flag home: %d", g.Scores[1])
	}
}

// Touching your own dropped flag returns it home — even while carrying the enemy flag.
func TestCTFReturnOwnFlagWhileCarrying(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 0, FragLim: 5}, rand.New(rand.NewSource(5)))
	p := g.Player
	p.Team = 0
	g.SpawnAtForTest(p, g.World.RedBase)

	// red carries the blue flag; red's own flag is lying dropped in the middle
	blueFlag := g.Flags[1]
	blueFlag.Carrier = p
	blueFlag.AtBase = false
	p.Carrying = 2
	redFlag := g.Flags[0]
	redFlag.AtBase = false
	redFlag.Carrier = nil
	redFlag.Pos = V3(0, 0, 0.5)

	// walk the player onto the dropped flag
	p.Pos = redFlag.Pos.Add(V3(1.5, 0, 0))
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	if !redFlag.AtBase {
		t.Errorf("touching own dropped flag did not return it (atbase=%v)", redFlag.AtBase)
	}
	if redFlag.Pos.Dist(g.World.RedBase) > 0.01 {
		t.Errorf("returned flag not at base: %v", redFlag.Pos)
	}
	if p.Carrying != 2 {
		t.Errorf("lost the enemy flag while returning own flag: carrying=%d", p.Carrying)
	}
	// and now back at base the cap should work
	p.Pos = g.World.RedBase
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	if g.Scores[0] != 1 {
		t.Errorf("did not score after returning own flag: %d", g.Scores[0])
	}
}

// An enemy touching your dropped flag must NOT return it.
func TestCTFEnemyCannotReturnFlag(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_CTF, Bots: 0, FragLim: 5}, rand.New(rand.NewSource(6)))
	p := g.Player
	p.Team = 1
	redFlag := g.Flags[0]
	redFlag.AtBase = false
	redFlag.Carrier = nil
	redFlag.Pos = V3(0, 0, 0.5)
	// blue player walks onto red's dropped flag -> picks it up, does not return it
	p.Pos = redFlag.Pos
	for i := 0; i < 5; i++ {
		g.Update(1.0 / 60.0)
	}
	if redFlag.AtBase {
		t.Error("enemy returned red's flag by touching it")
	}
	if redFlag.Carrier != p {
		t.Error("enemy did not pick up the dropped flag")
	}
}
