package ratratrat

import (
	"math/rand"
	"testing"
)

// The client predicts its own shots. A snapshot taken before the server
// processed our shot still says Cool=0 — that must not reset the local
// cooldown, or the client fires a second time with the recoiled aim.
func TestSnapshotDoesNotResetLocalCooldown(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(21)))
	g.NoSim = true
	local := g.AddPlayerID(1, "ME", 0)
	other := g.AddPlayerID(2, "THEM", 1)
	local.Weapon = W_RAIL
	local.Cool[W_RAIL] = 2.0 // just fired, locally predicted
	other.Cool[W_RAIL] = 0.0

	s := g.MakeSnapshot(0, nil)
	for i := range s.Actors {
		if s.Actors[i].ID == 1 {
			s.Actors[i].Cool[W_RAIL] = 0 // stale: server hasn't seen the shot
		}
		if s.Actors[i].ID == 2 {
			s.Actors[i].Cool[W_RAIL] = 1.5
		}
	}
	g.ApplySnapshot(s, 1)

	if local.Cool[W_RAIL] != 2.0 {
		t.Fatalf("stale snapshot reset the local cooldown to %.2f (was 2.0)", local.Cool[W_RAIL])
	}
	if other.Cool[W_RAIL] != 1.5 {
		t.Fatalf("remote cooldown not applied: %.2f", other.Cool[W_RAIL])
	}

	// a snapshot that raises the cooldown is still accepted
	for i := range s.Actors {
		if s.Actors[i].ID == 1 {
			s.Actors[i].Cool[W_RAIL] = 2.4
		}
	}
	g.ApplySnapshot(s, 1)
	if local.Cool[W_RAIL] != 2.4 {
		t.Fatalf("server cooldown that raised it was ignored: %.2f", local.Cool[W_RAIL])
	}

	// death resets it from the server
	for i := range s.Actors {
		if s.Actors[i].ID == 1 {
			s.Actors[i].Alive = false
			s.Actors[i].Cool[W_RAIL] = 0
		}
	}
	g.ApplySnapshot(s, 1)
	if local.Cool[W_RAIL] != 0 {
		t.Fatalf("dead snapshot did not reset the cooldown: %.2f", local.Cool[W_RAIL])
	}
}
