package main

import (
	"testing"
)

// The crosshair settings must be validated and default to a small cross.
func TestCrosshairSettings(t *testing.T) {
	def := defaultSettings()
	if def.CrosshairSize < 2 || def.CrosshairSize > 10 {
		t.Errorf("default crosshair size %d is not small", def.CrosshairSize)
	}
	if def.CrosshairGap < 1 || def.CrosshairGap > 6 {
		t.Errorf("default crosshair gap %d", def.CrosshairGap)
	}
	if def.CrosshairThick != 1 {
		t.Errorf("default crosshair thickness %d", def.CrosshairThick)
	}
	// out-of-range values reset to defaults on load
	p := writeTempSettings(t, `{"crosshair_style": 99, "crosshair_size": 500, "crosshair_gap": -3}`)
	old := settingsPath
	defer func() { settingsPath = old }()
	settingsPath = p
	loadSettings()
	if settings.CrosshairStyle != def.CrosshairStyle || settings.CrosshairSize != def.CrosshairSize || settings.CrosshairGap != def.CrosshairGap {
		t.Errorf("bad crosshair settings not reset: %+v", settings)
	}
}

// "native" resolution must match the window (no upscale blur).
func TestNativeResolutionMatchesWindow(t *testing.T) {
	old := settings
	defer func() { settings = old }()
	settings = defaultSettings()
	settings.WindowSize = "1080"
	w, h := resDims("native")
	if w != 1920 || h != 1080 {
		t.Errorf("native with 1080 window = %dx%d, want 1920x1080", w, h)
	}
	settings.WindowSize = "720"
	w, h = resDims("native")
	if w != 1280 || h != 720 {
		t.Errorf("native with 720 window = %dx%d, want 1280x720", w, h)
	}
	if !defaultSettings().CrispPixels {
		t.Error("crisp pixels should default to on")
	}
}
