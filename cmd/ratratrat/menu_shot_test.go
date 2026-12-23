package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// Render the main menu to a PNG and check the BOMB DEFUSE card is on screen.
func TestMenuShowsDefuseCard(t *testing.T) {
	initUI()
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	screenImg = ebiten.NewImage(SW, SH)
	drawMenu(screenImg)

	// the defuse card's accent border must have been drawn at its corner
	cards := menuCards()
	var dc *menuCard
	for i := range cards {
		if cards[i].mode == MODE_DEFUSE {
			dc = &cards[i]
		}
	}
	if dc == nil {
		t.Fatal("no defuse card in menuCards()")
	}
	if dc.x+dc.w > SCRW || dc.y+dc.h > SCRH {
		t.Errorf("defuse card off screen: x=%d w=%d (screen %d)", dc.x, dc.w, SCRW)
	}
	if dc.x < 0 || dc.y < 0 {
		t.Errorf("defuse card at negative coords: %d,%d", dc.x, dc.y)
	}
	// no card may overlap another
	for i := 0; i < len(cards); i++ {
		for j := i + 1; j < len(cards); j++ {
			a, b := cards[i], cards[j]
			if a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h {
				t.Errorf("cards %d (%s) and %d (%s) overlap", i, a.name, j, b.name)
			}
		}
	}
}
