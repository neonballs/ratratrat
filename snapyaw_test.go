package ratratrat

import (
	"math/rand"
	"testing"
)

// The client owns its own view angles: a snapshot must not overwrite the
// local player's Yaw/Pitch (that made mouse-look impossible online).
func TestSnapshotDoesNotOverwriteLocalViewAngles(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(7)))
	g.NoSim = true
	local := g.AddPlayerID(1, "ME", 0)
	other := g.AddPlayerID(2, "THEM", 1)
	local.Yaw, local.Pitch = 1.25, -0.3
	other.Yaw, other.Pitch = 0.1, 0.1

	s := g.MakeSnapshot(0, nil)
	for i := range s.Actors {
		switch s.Actors[i].ID {
		case 1:
			s.Actors[i].Yaw, s.Actors[i].Pitch = -2.0, 0.9 // stale server view
		case 2:
			s.Actors[i].Yaw, s.Actors[i].Pitch = 0.77, -0.2
		}
	}
	g.ApplySnapshot(s, 1)

	if local.Yaw != 1.25 || local.Pitch != -0.3 {
		t.Fatalf("local view angles clobbered: yaw=%v pitch=%v", local.Yaw, local.Pitch)
	}
	if other.Yaw != 0.77 || other.Pitch != -0.2 {
		t.Fatalf("remote view angles not applied: yaw=%v pitch=%v", other.Yaw, other.Pitch)
	}
}
