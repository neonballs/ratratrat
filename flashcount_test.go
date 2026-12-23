package ratratrat

import (
	"math/rand"
	"testing"
)

// A flash blinds enemies and emits a "flashed" event with the count for the
// thrower (not for self, not for teammates).
func TestFlashCountEvent(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	owner := g.AddActorForTest(1, "OWNER")
	a := g.AddActorForTest(2, "A")
	b := g.AddActorForTest(3, "B")
	c := g.AddActorForTest(4, "C")
	owner.Pos = V3(-60, -60, 0.1)
	a.Pos = V3(-56, -60, 0.1)
	b.Pos = V3(-52, -60, 0.1)
	c.Pos = V3(-100, -100, 0.1) // out of range
	g.DrainEvents()
	g.flashAt(V3(-58, -60, 1.2), owner, GREN_FLASH_RADIUS)
	var flashed *Event
	for _, e := range g.DrainEvents() {
		if e.Kind == "flashed" {
			ee := e
			flashed = &ee
		}
	}
	if flashed == nil {
		t.Fatal("no flashed event emitted")
	}
	if flashed.Actor != owner.ID {
		t.Errorf("flashed actor = %d, want owner %d", flashed.Actor, owner.ID)
	}
	if flashed.Count != 2 {
		t.Errorf("flashed count = %d, want 2 (A and B)", flashed.Count)
	}
	if c.Blind > 0 {
		t.Error("out-of-range actor was blinded")
	}

	// team modes: teammates are not counted
	g2 := NewGameWith(Config{Mode: MODE_TDM, Bots: 0}, rand.New(rand.NewSource(2)))
	o2 := g2.AddActorForTest(1, "O")
	o2.Team = 0
	friend := g2.AddActorForTest(2, "F")
	friend.Team = 0
	foe := g2.AddActorForTest(3, "E")
	foe.Team = 1
	o2.Pos = V3(-60, -60, 0.1)
	friend.Pos = V3(-58, -60, 0.1)
	foe.Pos = V3(-56, -60, 0.1)
	g2.DrainEvents()
	g2.flashAt(V3(-59, -60, 1.2), o2, GREN_FLASH_RADIUS)
	for _, e := range g2.DrainEvents() {
		if e.Kind == "flashed" && e.Count != 1 {
			t.Errorf("TDM flashed count = %d, want 1 (enemy only)", e.Count)
		}
	}
}
