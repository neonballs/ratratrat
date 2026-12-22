package main

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
)

// Settings is the user's client configuration, persisted to settings.json.
type Settings struct {
	FOV        float64 `json:"fov"`         // horizontal field of view, degrees
	Sensitivity float64 `json:"sensitivity"` // mouse sensitivity multiplier (1.0 = default)
	Collar     [3]int  `json:"collar"`      // player collar RGB 0..255

	Resolution string  `json:"resolution"` // "low" | "medium" | "high" | "native"
	Threads    int     `json:"threads"`    // 0 = auto (all cores), else 1..16
	Brightness float64 `json:"brightness"` // 0.5..1.5
	Contrast   float64 `json:"contrast"`   // 0.5..1.5
	Saturation float64 `json:"saturation"` // 0..2
	Bloom      float64 `json:"bloom"`      // 0..1
	Vignette   float64 `json:"vignette"`   // 0..1
	Scanlines  float64 `json:"scanlines"`  // 0..1
	FlashlightStrength float64 `json:"flashlight_strength"` // 0..1 torch brightness
	Fisheye            float64 `json:"fisheye"`            // 0..1 lens distortion

	// enemy death burst
	DeathColorOn       bool    `json:"death_color_on"`
	DeathColor         [3]int  `json:"death_color"`
	DeathColorStrength float64 `json:"death_color_strength"`

	ZoomFOV   float64 `json:"zoom_fov"`   // field of view while zoomed (degrees)
	ZoomSpeed float64 `json:"zoom_speed"` // zoom in/out transition speed (per second)
	ZoomSens  float64 `json:"zoom_sens"`  // mouse sensitivity multiplier while zoomed
	MoveFOV   float64 `json:"move_fov"`   // extra FOV at full sprint speed (degrees)

	Controls map[string]string `json:"controls"` // action -> key name

	Presets map[string]SoloPreset `json:"presets"` // last single-player setup per mode
}

// SoloPreset is the remembered single-player setup for one game mode.
type SoloPreset struct {
	Bots       int     `json:"bots"`
	Difficulty int     `json:"difficulty"`
	FragLim    int     `json:"fraglim"`
	Team       int     `json:"team"`
	Flashlight bool    `json:"flashlight"`
	Darkness   float64 `json:"darkness"`
	Fog        float64 `json:"fog"`
	ClassMode  bool    `json:"classmode"`
}

func modeKey(m int) string {
	switch m {
	case 2:
		return "ctf"
	case 3:
		return "waves"
	}
	return "dm"
}

func defaultSettings() Settings {
	return Settings{
		FOV:         90,
		Sensitivity: 1.0,
		Collar:      [3]int{255, 200, 60},
		Resolution:  "medium",
		Threads:     0,
		Brightness:  1.0,
		Contrast:    1.0,
		Saturation:  1.0,
		Bloom:       0.25,
		Vignette:    0.6,
		Scanlines:   0.5,
		FlashlightStrength: 0.85,
		Fisheye:            0,
		DeathColorOn:       true,
		DeathColor:         [3]int{80, 255, 120},
		DeathColorStrength: 0.8,
		ZoomFOV:            45,
		ZoomSpeed:          12,
		ZoomSens:           0.55,
		MoveFOV:            6,
		Controls:    defaultControls(),
		Presets:     map[string]SoloPreset{},
	}
}

func defaultControls() map[string]string {
	return map[string]string{
		"forward": "W",
		"back":    "S",
		"left":    "A",
		"right":   "D",
		"jump":    "Space",
		"dash":    "Shift",
		"grenade": "G",
		"orb": "F",
		"flashlight": "T",
	}
}

// action order for the controls tab
var controlActions = []string{"forward", "back", "left", "right", "jump", "dash", "grenade", "orb", "flashlight"}

func controlLabel(a string) string {
	switch a {
	case "forward":
		return "FORWARD"
	case "back":
		return "BACK"
	case "left":
		return "STRAFE LEFT"
	case "right":
		return "STRAFE RIGHT"
	case "jump":
		return "JUMP"
	case "dash":
		return "DASH"
	case "grenade":
		return "FRAG GRENADE"
	case "orb":
		return "JUMP ORB"
	case "flashlight":
		return "FLASHLIGHT"
	}
	return a
}

var keyNameToCode = map[string]ebiten.Key{
	"A": ebiten.KeyA, "B": ebiten.KeyB, "C": ebiten.KeyC, "D": ebiten.KeyD,
	"E": ebiten.KeyE, "F": ebiten.KeyF, "G": ebiten.KeyG, "H": ebiten.KeyH,
	"I": ebiten.KeyI, "J": ebiten.KeyJ, "K": ebiten.KeyK, "L": ebiten.KeyL,
	"M": ebiten.KeyM, "N": ebiten.KeyN, "O": ebiten.KeyO, "P": ebiten.KeyP,
	"Q": ebiten.KeyQ, "R": ebiten.KeyR, "S": ebiten.KeyS, "T": ebiten.KeyT,
	"U": ebiten.KeyU, "V": ebiten.KeyV, "W": ebiten.KeyW, "X": ebiten.KeyX,
	"Y": ebiten.KeyY, "Z": ebiten.KeyZ,
	"Space": ebiten.KeySpace, "Shift": ebiten.KeyShift, "Ctrl": ebiten.KeyControl,
	"Alt": ebiten.KeyAlt, "Tab": ebiten.KeyTab, "Enter": ebiten.KeyEnter,
	"Up": ebiten.KeyArrowUp, "Down": ebiten.KeyArrowDown,
	"Left": ebiten.KeyArrowLeft, "Right": ebiten.KeyArrowRight,
	"F1": ebiten.KeyF1, "F2": ebiten.KeyF2, "F3": ebiten.KeyF3, "F4": ebiten.KeyF4,
	"F5": ebiten.KeyF5, "F6": ebiten.KeyF6, "F7": ebiten.KeyF7, "F8": ebiten.KeyF8,
}

var keyCodeToName = func() map[ebiten.Key]string {
	m := map[ebiten.Key]string{}
	for n, k := range keyNameToCode {
		m[k] = n
	}
	return m
}()

func bindKey(s *Settings, action string) ebiten.Key {
	if s.Controls != nil {
		if name, ok := s.Controls[action]; ok {
			if k, ok2 := keyNameToCode[name]; ok2 {
				return k
			}
		}
	}
	if k, ok := keyNameToCode[defaultControls()[action]]; ok {
		return k
	}
	return ebiten.KeyA
}

func keyHeld(s *Settings, action string) bool {
	return ebiten.IsKeyPressed(bindKey(s, action))
}

// resolution presets (internal render resolution)
func resDims(name string) (int, int) {
	switch name {
	case "low":
		return 480, 270
	case "medium":
		return 640, 360
	case "high":
		return 854, 480
	case "native":
		return 1280, 720
	}
	return 640, 360
}

var resNames = []string{"low", "medium", "high", "native"}

func resIndex(name string) int {
	for i, n := range resNames {
		if n == name {
			return i
		}
	}
	return 1
}

var (
	settings     = defaultSettings()
	settingsPath string
)

func settingsFile() string {
	// prefer ./settings.json if it exists, else ~/.config/ratratrat/settings.json
	if _, err := os.Stat("settings.json"); err == nil {
		return "settings.json"
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "settings.json"
	}
	return filepath.Join(dir, "ratratrat", "settings.json")
}

func loadSettings() {
	settingsPath = settingsFile()
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		settings = defaultSettings()
		saveSettings()
		return
	}
	s := defaultSettings()
	if err := json.Unmarshal(data, &s); err != nil {
		settings = defaultSettings()
		return
	}
	// fill in any missing control bindings
	if s.Controls == nil {
		s.Controls = defaultControls()
	}
	if s.Presets == nil {
		s.Presets = map[string]SoloPreset{}
	}
	for k, v := range defaultControls() {
		if _, ok := s.Controls[k]; !ok {
			s.Controls[k] = v
		}
	}
	settings = s
}

func saveSettings() {
	if settingsPath == "" {
		settingsPath = settingsFile()
	}
	os.MkdirAll(filepath.Dir(settingsPath), 0755)
	b, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return
	}
	os.WriteFile(settingsPath, b, 0644)
}

func applyResolution() {
	w, h := resDims(settings.Resolution)
	setResolution(w, h)
}
