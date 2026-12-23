package main

import (
	"math/rand"
	"testing"

	rr "ratratrat"
)

// The setup screen's map picker must cycle through the mode's maps and the
// chosen map must end up in the game config.
func TestSetupMapPicker(t *testing.T) {
	// isolate from the real settings/presets (and never write settings.json)
	oldSet, oldPath := settings, settingsPath
	defer func() { settings, settingsPath = oldSet, oldPath }()
	settings = defaultSettings()
	settingsPath = t.TempDir() + "/settings.json"
	for _, mode := range []int{rr.MODE_DM, rr.MODE_CTF, rr.MODE_WAVES, rr.MODE_TDM} {
		openSetup(mode)
		names := rr.MapsForMode(mode)
		if len(names) != 4 {
			t.Fatalf("mode %d has %d maps", mode, len(names))
		}
		if setupMapIdx != 0 {
			t.Fatalf("mode %d: map index not reset: %d", mode, setupMapIdx)
		}
		if got := setupConfig().Map; got != names[0] {
			t.Errorf("mode %d: config map = %q, want %q", mode, got, names[0])
		}
		setupMapIdx = 2
		if got := setupConfig().Map; got != names[2] {
			t.Errorf("mode %d: after picking index 2, config map = %q, want %q", mode, got, names[2])
		}
		// the config builds a game on that map
		g := rr.NewSoloGame(setupConfig(), rand.New(rand.NewSource(1)))
		if g.MapName != names[2] {
			t.Errorf("mode %d: game map = %q, want %q", mode, g.MapName, names[2])
		}
	}
}

// A saved preset restores the chosen map.
func TestSetupMapPreset(t *testing.T) {
	old := settings
	oldPath := settingsPath
	defer func() { settings, settingsPath = old, oldPath }()
	settings = defaultSettings()
	settingsPath = t.TempDir() + "/settings.json"
	settings.Presets = map[string]SoloPreset{}
	openSetup(rr.MODE_CTF)
	setupMapIdx = 3
	savePreset()
	openSetup(rr.MODE_CTF)
	if setupMapIdx != 3 {
		t.Errorf("preset did not restore map index: %d", setupMapIdx)
	}
}
