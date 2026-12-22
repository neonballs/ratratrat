package main

import (
	"encoding/json"
	"math/rand"
	"testing"

	rr "ratratrat"
)

// The collar must travel in the input packet (not just at join) so it can be
// changed mid-session, and the server snapshot must carry it back.
func TestCollarInSnapshot(t *testing.T) {
	g := rr.NewGameWith(rr.Config{Mode: rr.MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1000, "P", -1)
	p.Collar = [3]byte{10, 20, 30}
	snap := g.MakeSnapshot(1, nil)
	b, _ := json.Marshal(snap)
	var back rr.Snapshot
	json.Unmarshal(b, &back)
	if back.Actors[0].Collar != [3]byte{10, 20, 30} {
		t.Errorf("collar in snapshot = %v", back.Actors[0].Collar)
	}
}
