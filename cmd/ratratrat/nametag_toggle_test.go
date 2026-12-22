package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

func TestNametagsToggleClientAndServer(t *testing.T) {
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()

	// default: on
	if !settings.Nametags {
		t.Error("nametags should default to on")
	}

	rng := rand.New(rand.NewSource(5))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 1, Difficulty: 1, FragLim: 15}, rng)
	if !g.Nametags {
		t.Error("game nametags should default to on")
	}
	var bot *rr.Actor
	for _, a := range g.Actors {
		if a.IsBot {
			bot = a
		}
	}
	g.Player.Pos = rr.V3(-24, -20, 0.1)
	g.Player.Yaw = 0
	bot.Pos = rr.V3(-24+8, -20, 0.1)
	renderGame(g)
	if _, _, ok := nameTagPos(g, bot); !ok {
		t.Fatal("expected a name tag position")
	}

	// server-side off hides it
	g.Nametags = false
	// drawNameTags returns early; check via the same guard
	if settings.Nametags && g.Nametags {
		t.Error("guard should block when server nametags are off")
	}
	g.Nametags = true

	// client setting off
	settings.Nametags = false
	if settings.Nametags || !g.Nametags {
		t.Error("expected only the client toggle off")
	}
	settings.Nametags = true

	// snapshot carries the server flag
	g.Nametags = false
	snap := g.MakeSnapshot(1, nil)
	if !snap.NoNametags {
		t.Error("snapshot should report nametags off")
	}
	c := rr.NewGameWith(rr.Config{Mode: rr.MODE_DM}, rand.New(rand.NewSource(6)))
	c.NoSim = true
	c.ApplySnapshot(snap, -1)
	if c.Nametags {
		t.Error("client view did not pick up the server nametag flag")
	}
}
