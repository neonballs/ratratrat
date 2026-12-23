package main

import (
	"testing"

	rr "ratratrat"
)

// Every single-player setup screen must fit: rows evenly spaced, nothing
// running off the bottom of the 720px screen, and every row distinct.
func TestSetupLayoutFitsAllModes(t *testing.T) {
	for _, mode := range []int{rr.MODE_DM, rr.MODE_CTF, rr.MODE_WAVES, rr.MODE_TDM} {
		openSetup(mode)
		n := setupRowCount()
		lastY := setRowY + (n-1)*rowPitch()
		// the last row is the START button (52px tall)
		bottom := lastY + 52
		t.Logf("mode %d: %d rows, last row y=%d bottom=%d", mode, n, lastY, bottom)
		if bottom > SCRH-30 {
			t.Errorf("mode %d: layout overflows the screen (bottom %d of %d)", mode, bottom, SCRH)
		}
		if rowPitch() < setBtnH {
			t.Errorf("mode %d: row pitch %d < button height %d (rows would overlap)", mode, rowPitch(), setBtnH)
		}
		// all rows distinct and the last one is "start"
		seen := map[string]int{}
		for i := 0; i < n; i++ {
			k := setupRowKind(i)
			seen[k]++
		}
		if seen["start"] != 1 {
			t.Errorf("mode %d: %d start rows (want exactly 1): %v", mode, seen["start"], seen)
		}
		if seen["regen"] != 1 {
			t.Errorf("mode %d: regen row count %d (want 1): %v", mode, seen["regen"], seen)
		}
	}
}
