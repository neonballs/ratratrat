package ratratrat

import (
	"encoding/json"
	"math/rand"
	"testing"
)

func TestSnapshotJSONRoundTrip(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 3, Difficulty: DIFF_HARD, FragLim: 10}, rand.New(rand.NewSource(1)))
	for i := 0; i < 30; i++ {
		g.Update(1.0 / 60.0)
	}
	snap := g.MakeSnapshot(7, g.DrainEvents())
	b, err := json.Marshal(snap)
	if err != nil {
		t.Fatal(err)
	}
	var back Snapshot
	if err := json.Unmarshal(b, &back); err != nil {
		t.Fatal(err)
	}
	if len(back.Actors) != len(snap.Actors) {
		t.Fatalf("actor count %d != %d", len(back.Actors), len(snap.Actors))
	}
	if back.FragLim != 10 || back.Mode != MODE_DM {
		t.Errorf("header mismatch: %+v", back)
	}
	// apply into a fresh client-side game
	c := NewGameWith(Config{Mode: back.Mode}, rand.New(rand.NewSource(2)))
	c.NoSim = true
	c.ApplySnapshot(back, -1)
	if len(c.Actors) != len(back.Actors) {
		t.Errorf("client actors %d != %d", len(c.Actors), len(back.Actors))
	}
	for i, a := range c.Actors {
		want := back.Actors[i]
		if a.ID != want.ID || a.Name != want.Name {
			t.Errorf("actor %d mismatch: %+v vs %+v", i, a, want)
		}
	}
}

func TestServerInputMovesPlayer(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	p := g.AddPlayerID(1000, "TESTER", -1)
	start := p.Pos
	in := Input{Yaw: 0, Pitch: 0, WishX: 1, WishY: 0, Weapon: -1}
	for i := 0; i < 60; i++ {
		g.StepPlayer(p, in, 1.0/60.0)
		g.Update(1.0 / 60.0)
	}
	if p.Pos.X-start.X < 2 {
		t.Errorf("player did not move: %v -> %v", start, p.Pos)
	}
}

func TestDifficultyChangesBotSkill(t *testing.T) {
	if Skills[DIFF_EASY].SightRange >= Skills[DIFF_HARD].SightRange {
		t.Error("hard should see further than easy")
	}
	if Skills[DIFF_EASY].Reaction <= Skills[DIFF_HARD].Reaction {
		t.Error("hard should react faster than easy")
	}
}

func TestRemoveBots(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 5}, rand.New(rand.NewSource(4)))
	if n := g.RemoveBots(2); n != 2 {
		t.Errorf("removed %d, want 2", n)
	}
	if len(g.Actors) != 3 {
		t.Errorf("actors left %d, want 3", len(g.Actors))
	}
	if n := g.RemoveBots(-1); n != 3 {
		t.Errorf("removed %d, want 3", n)
	}
	if len(g.Actors) != 0 {
		t.Errorf("actors left %d, want 0", len(g.Actors))
	}
}
