package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// writeTempSettings points settingsPath at a temp file with the given JSON.
func writeTempSettings(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "settings.json")
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestSettingsMissingFieldGetsDefault(t *testing.T) {
	p := writeTempSettings(t, `{"fov": 110, "brightness": 1.2}`)
	old := settingsPath
	defer func() { settingsPath = old }()
	settingsPath = p
	loadSettings()
	if settings.FOV != 110 {
		t.Errorf("fov = %v, want 110 (kept)", settings.FOV)
	}
	if settings.Brightness != 1.2 {
		t.Errorf("brightness = %v, want 1.2", settings.Brightness)
	}
	// missing fields fall back to defaults
	def := defaultSettings()
	if settings.Sensitivity != def.Sensitivity {
		t.Errorf("sensitivity = %v, want default %v", settings.Sensitivity, def.Sensitivity)
	}
	if settings.ZoomFOV != def.ZoomFOV {
		t.Errorf("zoom_fov = %v, want default %v", settings.ZoomFOV, def.ZoomFOV)
	}
	if len(settings.Controls) != len(def.Controls) {
		t.Errorf("controls not filled in: %v", settings.Controls)
	}
}

func TestSettingsCorruptFieldResetOnly(t *testing.T) {
	p := writeTempSettings(t, `{"fov": "not a number", "brightness": 1.3, "resolution": "potato", "threads": -5}`)
	old := settingsPath
	defer func() { settingsPath = old }()
	settingsPath = p
	loadSettings()
	def := defaultSettings()
	if settings.FOV != def.FOV {
		t.Errorf("corrupt fov = %v, want default %v", settings.FOV, def.FOV)
	}
	if settings.Brightness != 1.3 {
		t.Errorf("good brightness lost: %v", settings.Brightness)
	}
	if settings.Resolution != def.Resolution {
		t.Errorf("bad resolution = %q, want default", settings.Resolution)
	}
	if settings.Threads != def.Threads {
		t.Errorf("bad threads = %d, want default", settings.Threads)
	}
}

func TestSettingsOutOfRangeClamped(t *testing.T) {
	p := writeTempSettings(t, `{"fov": 999, "sensitivity": -3, "bloom": 5, "zoom_fov": 1}`)
	old := settingsPath
	defer func() { settingsPath = old }()
	settingsPath = p
	loadSettings()
	def := defaultSettings()
	if settings.FOV != def.FOV || settings.Sensitivity != def.Sensitivity || settings.Bloom != def.Bloom || settings.ZoomFOV != def.ZoomFOV {
		t.Errorf("out-of-range values not reset: %+v", settings)
	}
}

func TestSettingsWholeFileGarbage(t *testing.T) {
	p := writeTempSettings(t, `{{{ not json at all`)
	old := settingsPath
	defer func() { settingsPath = old }()
	settingsPath = p
	loadSettings()
	def := defaultSettings()
	if settings.FOV != def.FOV || settings.Brightness != def.Brightness {
		t.Errorf("garbage file did not reset to defaults: %+v", settings)
	}
	// the repaired file should have been written back
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var back Settings
	if err := json.Unmarshal(b, &back); err != nil {
		t.Errorf("repaired file is not valid JSON: %v", err)
	}
}

func TestSettingsBadControlKeyReset(t *testing.T) {
	p := writeTempSettings(t, `{"controls": {"jump": "NOTAKEY", "forward": "W"}}`)
	old := settingsPath
	defer func() { settingsPath = old }()
	settingsPath = p
	loadSettings()
	if settings.Controls["jump"] != "Space" {
		t.Errorf("bad key binding not reset: %q", settings.Controls["jump"])
	}
	if settings.Controls["forward"] != "W" {
		t.Errorf("good binding lost: %q", settings.Controls["forward"])
	}
}

func TestSettingsUnknownFieldIgnored(t *testing.T) {
	p := writeTempSettings(t, `{"fov": 95, "future_setting": true, "nested": {"a": 1}}`)
	old := settingsPath
	defer func() { settingsPath = old }()
	settingsPath = p
	loadSettings()
	if settings.FOV != 95 {
		t.Errorf("known field lost: %v", settings.FOV)
	}
}

func TestSettingsMissingFileCreatesDefaults(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "nope.json")
	old := settingsPath
	defer func() { settingsPath = old }()
	settingsPath = p
	loadSettings()
	if _, err := os.Stat(p); err != nil {
		t.Errorf("defaults not written: %v", err)
	}
}
