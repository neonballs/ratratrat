package main

import (
	"testing"

	rr "ratratrat"
)

// The single-player setup list is a scrolling viewport: rows never overlap,
// the list fits the viewport width, the START button is pinned below it,
// and scrolling reaches every row.
func TestSetupLayoutFitsAllModes(t *testing.T) {
	for _, mode := range []int{rr.MODE_DM, rr.MODE_CTF, rr.MODE_WAVES, rr.MODE_TDM, rr.MODE_DEFUSE} {
		openSetup(mode)
		n := setupRowCount()
		if n < 1 {
			t.Fatalf("mode %d: no rows", mode)
		}
		// rows are a fixed pitch, and it must clear the button height
		if setupPitch < setBtnH {
			t.Errorf("mode %d: row pitch %d < button height %d", mode, setupPitch, setBtnH)
		}
		// every row is reachable by scrolling: the last row's bottom must
		// sit inside the viewport at max scroll
		setupScroll = float64(setupMaxScroll())
		lastY := setupRowTop(n - 1)
		if lastY+setBtnH > setupViewBot {
			t.Errorf("mode %d: last row bottom %d past the viewport %d", mode, lastY+setBtnH, setupViewBot)
		}
		if lastY < setupViewTop {
			t.Errorf("mode %d: last row scrolled above the viewport", mode)
		}
		// at scroll 0 the first row is visible
		setupScroll = 0
		if !setupRowVisible(0) {
			t.Errorf("mode %d: first row not visible at scroll 0", mode)
		}
		// the START button sits below the viewport and inside the screen
		if setupStartY < setupViewBot {
			t.Errorf("mode %d: START overlaps the scroll viewport", mode)
		}
		if setupStartY+setupStartH > SCRH {
			t.Errorf("mode %d: START off screen (bottom %d)", mode, setupStartY+setupStartH)
		}
		// every row kind is distinct and there is no stray "start" row
		seen := map[string]int{}
		for i := 0; i < n; i++ {
			seen[setupRowKind(i)]++
		}
		if seen["start"] != 0 {
			t.Errorf("mode %d: %d start rows in the list (START is pinned)", mode, seen["start"])
		}
		for k, c := range seen {
			if c > 1 && k != "regen" {
				t.Errorf("mode %d: row kind %q appears %d times", mode, k, c)
			}
		}
	}
}

// Scrolling must clamp to the content and the scrollbar drag maps the view.
func TestSetupScrollClamps(t *testing.T) {
	openSetup(rr.MODE_DM)
	setupScrollBy(-1000)
	if setupScroll != 0 {
		t.Errorf("scroll went below 0: %v", setupScroll)
	}
	setupScrollBy(1e6)
	if int(setupScroll) != setupMaxScroll() {
		t.Errorf("scroll = %v, want max %d", setupScroll, setupMaxScroll())
	}
}
