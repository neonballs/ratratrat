package ratratrat

import (
	"math/rand"
	"testing"
)

func TestWavesAdvance(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_WAVES, Bots: 0, Difficulty: DIFF_EASY}, rand.New(rand.NewSource(1)))
	dt := 1.0 / 60.0
	// first wave spawns after the initial 2s delay
	for i := 0; i < 60*3 && g.Wave == 0; i++ {
		g.Update(dt)
	}
	if g.Wave != 1 {
		t.Fatalf("wave 1 never started (wave=%d)", g.Wave)
	}
	alive := 0
	for _, a := range g.Actors {
		if a.IsBot && a.Alive {
			alive++
		}
	}
	t.Logf("wave 1: %d rats", alive)
	if alive == 0 {
		t.Fatal("wave 1 spawned no rats")
	}

	// kill every rat in the wave and let the countdown run
	for wave := 1; wave <= 3; wave++ {
		for _, a := range g.Actors {
			if a.IsBot && a.Alive {
				g.damage(a, 9999, g.Player)
			}
		}
		// wait for them to be removed and the next wave to start
		for i := 0; i < 60*8 && g.Wave == wave; i++ {
			g.Update(dt)
		}
		if g.Wave != wave+1 {
			t.Fatalf("wave did not advance from %d (wave=%d)", wave, g.Wave)
		}
		alive = 0
		for _, a := range g.Actors {
			if a.IsBot && a.Alive {
				alive++
			}
		}
		t.Logf("wave %d: %d rats", g.Wave, alive)
		want := 2 + g.Wave*2
		if want > 14 {
			want = 14
		}
		if alive != want {
			t.Errorf("wave %d has %d rats, want %d", g.Wave, alive, want)
		}
	}
}

func TestDeadWaveRatsAreRemoved(t *testing.T) {
	g := NewSoloGame(Config{Mode: MODE_WAVES, Bots: 0, Difficulty: DIFF_EASY}, rand.New(rand.NewSource(2)))
	dt := 1.0 / 60.0
	for i := 0; i < 60*3 && g.Wave == 0; i++ {
		g.Update(dt)
	}
	killed := map[int]bool{}
	for _, a := range g.Actors {
		if a.IsBot {
			killed[a.ID] = true
			g.damage(a, 9999, g.Player)
		}
	}
	if len(killed) == 0 {
		t.Fatal("no rats to kill")
	}
	// after the death animation (2s) the rats are gone from the world,
	// before the next wave (3s countdown) spawns
	for i := 0; i < 60*5/2; i++ {
		g.Update(dt)
	}
	for _, a := range g.Actors {
		if killed[a.ID] {
			t.Errorf("dead rat %d still in the world", a.ID)
		}
	}
	t.Logf("killed %d rats, all removed; actors now %d", len(killed), len(g.Actors))
}
