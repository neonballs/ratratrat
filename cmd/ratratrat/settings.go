package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	rr "ratratrat"
)

// Settings is the user's client configuration, persisted to settings.json.
type Settings struct {
	FOV         float64 `json:"fov"`         // horizontal field of view, degrees
	Sensitivity float64 `json:"sensitivity"` // mouse sensitivity multiplier (1.0 = default)
	Collar      [3]int  `json:"collar"`      // player collar RGB 0..255

	Resolution         string  `json:"resolution"`          // "low" | "medium" | "high" | "native"
	Threads            int     `json:"threads"`             // 0 = auto (all cores), else 1..16
	Brightness         float64 `json:"brightness"`          // 0.5..1.5
	Contrast           float64 `json:"contrast"`            // 0.5..1.5
	Saturation         float64 `json:"saturation"`          // 0..2
	Bloom              float64 `json:"bloom"`               // 0..1
	Vignette           float64 `json:"vignette"`            // 0..1
	Scanlines          float64 `json:"scanlines"`           // 0..1
	FlashlightStrength float64 `json:"flashlight_strength"` // 0..1 torch brightness
	Fisheye            float64 `json:"fisheye"`             // 0..1 lens distortion
	ShakeScale         float64 `json:"shake_scale"`         // 0..2 screen-shake strength
	Sharpness          float64 `json:"sharpness"`           // 0..1 unsharp mask strength
	CrispPixels        bool    `json:"crisp_pixels"`        // nearest-neighbour screen scaling
	SmoothTextures     bool    `json:"smooth_textures"`     // bilinear-filter textures at all distances
	GrenadeType        int     `json:"grenade_type"`        // 0 frag, 1 sticky, 2 molotov
	CrosshairStyle     int     `json:"crosshair_style"`     // 0 cross, 1 dot, 2 circle, 3 cross+dot
	CrosshairSize      int     `json:"crosshair_size"`      // arm length in px
	CrosshairGap       int     `json:"crosshair_gap"`       // gap from the centre
	CrosshairThick     int     `json:"crosshair_thick"`     // line thickness
	CrosshairColor     [3]int  `json:"crosshair_color"`     // RGB
	CrosshairDynamic   bool    `json:"crosshair_dynamic"`   // expand when firing
	ShowFPS            bool    `json:"show_fps"`            // draw an FPS counter
	AA                 int     `json:"aa"`                  // 0 off, 1 light, 2 strong
	GPUPost            bool    `json:"gpu_post"`            // post-processing on the GPU (Kage shader)
	WindowSize         string  `json:"window"`              // "720" or "1080"
	Fullscreen         bool    `json:"fullscreen"`          // borderless fullscreen

	Nametags bool `json:"nametags"` // show name tags above other players

	// enemy death burst
	DeathColorOn       bool    `json:"death_color_on"`
	DeathColor         [3]int  `json:"death_color"`
	DeathColorStrength float64 `json:"death_color_strength"`

	ZoomFOV   float64 `json:"zoom_fov"`   // field of view while zoomed (degrees)
	ZoomSpeed float64 `json:"zoom_speed"` // zoom in/out transition speed (per second)
	ZoomSens  float64 `json:"zoom_sens"`  // mouse sensitivity multiplier while zoomed
	MoveFOV   float64 `json:"move_fov"`   // extra FOV at full sprint speed (degrees)

	// multiplayer menu prefs (remembered between sessions)
	ServerAddr string `json:"server_addr"` // last server address typed in the menu
	PlayerName string `json:"player_name"` // last player name
	MenuTeam   int    `json:"menu_team"`   // -1 auto, 0 red, 1 blue

	Controls map[string]string `json:"controls"` // action -> key name

	Presets map[string]SoloPreset `json:"presets"` // last single-player setup per mode
}

// SoloPreset is the remembered single-player setup for one game mode.
type SoloPreset struct {
	Bots       int     `json:"bots"`
	Difficulty int     `json:"difficulty"`
	FragLim    int     `json:"fraglim"`
	DefFragLim int     `json:"deffraglim"` // defuse: team frags that win the match
	Team       int     `json:"team"`
	Flashlight bool    `json:"flashlight"`
	Darkness   float64 `json:"darkness"`
	Fog        float64 `json:"fog"`
	ClassMode  bool    `json:"classmode"`
	Orb        bool    `json:"orb"`   // jump orb ability (off by default)
	Lives      int     `json:"lives"` // limited lives in DM/TDM (0 = unlimited)
	RedBots    int     `json:"redbots"`
	BlueBots   int     `json:"bluebots"`
	MapIdx     int     `json:"mapidx"`
	NoRegen    bool    `json:"noregen"` // regen off (default off => regen on)
}

func modeKey(m int) string {
	switch m {
	case 2:
		return "ctf"
	case 3:
		return "waves"
	case 4:
		return "tdm"
	}
	return "dm"
}

func defaultSettings() Settings {
	return Settings{
		FOV:                90,
		Sensitivity:        1.0,
		Collar:             [3]int{255, 200, 60},
		Resolution:         "medium",
		Threads:            0,
		Brightness:         1.0,
		Contrast:           1.0,
		Saturation:         1.0,
		Bloom:              0.25,
		Vignette:           0.6,
		Scanlines:          0.5,
		FlashlightStrength: 0.85,
		Fisheye:            0,
		ShakeScale:         1.0,
		Sharpness:          0.35,
		CrispPixels:        true,
		SmoothTextures:     false,
		GrenadeType:        0,
		CrosshairStyle:     0,
		CrosshairSize:      5,
		CrosshairGap:       3,
		CrosshairThick:     1,
		CrosshairColor:     [3]int{230, 255, 230},
		CrosshairDynamic:   true,
		ShowFPS:            false,
		AA:                 1,
		GPUPost:            true,
		WindowSize:         "720",
		Fullscreen:         runtime.GOOS == "windows",
		Nametags:           true,
		DeathColorOn:       true,
		DeathColor:         [3]int{80, 255, 120},
		DeathColorStrength: 0.8,
		ZoomFOV:            45,
		ZoomSpeed:          12,
		ZoomSens:           0.55,
		MoveFOV:            6,
		Controls:           defaultControls(),
		Presets:            map[string]SoloPreset{},
		ServerAddr:         "127.0.0.1:27656",
		PlayerName:         "PLAYER",
		MenuTeam:           -1,
	}
}

func defaultControls() map[string]string {
	return map[string]string{
		"forward":    "W",
		"back":       "S",
		"left":       "A",
		"right":      "D",
		"jump":       "Space",
		"dash":       "Shift",
		"grenade":    "G",
		"orb":        "F",
		"flashlight": "T",
		"slide":      "C",
		"use":        "E",
		"drop":       "Q",
		"build":      "G",
	}
}

// action order for the controls tab
var controlActions = []string{"forward", "back", "left", "right", "jump", "dash", "slide", "grenade", "orb", "flashlight", "use", "drop", "build"}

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
	case "slide":
		return "SLIDE"
	case "grenade":
		return "FRAG GRENADE"
	case "orb":
		return "JUMP ORB"
	case "flashlight":
		return "FLASHLIGHT"
	case "use":
		return "USE (PLANT / DEFUSE)"
	case "drop":
		return "DROP BOMB"
	case "build":
		return "TRAP (RETIRED)"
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
		// native = 1:1 with the window, so there is no upscale blur
		if settings.Fullscreen {
			if w, h := ebiten.ScreenSizeInFullscreen(); w > 0 && h > 0 {
				return w, h
			}
		}
		if settings.WindowSize == "1080" {
			return 1920, 1080
		}
		return 1280, 720
	case "fullhd":
		return 1920, 1080
	}
	return 640, 360
}

var resNames = []string{"low", "medium", "high", "native", "fullhd"}

// resIndex returns the index of a resolution name, or -1 if unknown.
func resIndex(name string) int {
	for i, n := range resNames {
		if n == name {
			return i
		}
	}
	return -1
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

// decodeField unmarshals one JSON field into dst; false if missing or bad.
func decodeField(raw map[string]json.RawMessage, key string, dst any) bool {
	b, ok := raw[key]
	if !ok {
		return false
	}
	return json.Unmarshal(b, dst) == nil
}

// sanitizeSettings repairs any out-of-range or invalid value, resetting it
// to the default. It reports whether anything had to be changed.
func sanitizeSettings(s *Settings, def Settings) bool {
	changed := false
	fix := func(cond bool, apply func()) {
		if cond {
			apply()
			changed = true
		}
	}
	fix(s.FOV < 60 || s.FOV > 130, func() { s.FOV = def.FOV })
	fix(s.Sensitivity < 0.05 || s.Sensitivity > 10, func() { s.Sensitivity = def.Sensitivity })
	for i := 0; i < 3; i++ {
		fix(s.Collar[i] < 0 || s.Collar[i] > 255, func() { s.Collar = def.Collar })
		fix(s.DeathColor[i] < 0 || s.DeathColor[i] > 255, func() { s.DeathColor = def.DeathColor })
	}
	fix(resIndex(s.Resolution) < 0 || s.Resolution == "", func() { s.Resolution = def.Resolution })
	fix(s.Threads < 0 || s.Threads > 16, func() { s.Threads = def.Threads })
	fix(s.Brightness < 0.5 || s.Brightness > 1.5, func() { s.Brightness = def.Brightness })
	fix(s.Contrast < 0.5 || s.Contrast > 1.5, func() { s.Contrast = def.Contrast })
	fix(s.Saturation < 0 || s.Saturation > 2, func() { s.Saturation = def.Saturation })
	fix(s.Bloom < 0 || s.Bloom > 1, func() { s.Bloom = def.Bloom })
	fix(s.Vignette < 0 || s.Vignette > 1, func() { s.Vignette = def.Vignette })
	fix(s.Scanlines < 0 || s.Scanlines > 1, func() { s.Scanlines = def.Scanlines })
	fix(s.FlashlightStrength < 0 || s.FlashlightStrength > 1, func() { s.FlashlightStrength = def.FlashlightStrength })
	fix(s.Fisheye < 0 || s.Fisheye > 1, func() { s.Fisheye = def.Fisheye })
	fix(s.ShakeScale < 0 || s.ShakeScale > 2, func() { s.ShakeScale = def.ShakeScale })
	fix(s.Sharpness < 0 || s.Sharpness > 1, func() { s.Sharpness = def.Sharpness })
	fix(s.WindowSize != "720" && s.WindowSize != "1080", func() { s.WindowSize = def.WindowSize })
	// fullscreen is valid as-is (no repair needed)
	fix(s.DeathColorStrength < 0.05 || s.DeathColorStrength > 2, func() { s.DeathColorStrength = def.DeathColorStrength })
	fix(s.ZoomFOV < 15 || s.ZoomFOV > 90, func() { s.ZoomFOV = def.ZoomFOV })
	fix(s.ZoomSpeed < 2 || s.ZoomSpeed > 40, func() { s.ZoomSpeed = def.ZoomSpeed })
	fix(s.ZoomSens < 0.1 || s.ZoomSens > 1.5, func() { s.ZoomSens = def.ZoomSens })
	fix(s.MoveFOV < 0 || s.MoveFOV > 20, func() { s.MoveFOV = def.MoveFOV })
	fix(strings.TrimSpace(s.ServerAddr) == "", func() { s.ServerAddr = def.ServerAddr })
	fix(strings.TrimSpace(s.PlayerName) == "", func() { s.PlayerName = def.PlayerName })
	fix(s.MenuTeam < -1 || s.MenuTeam > 1, func() { s.MenuTeam = def.MenuTeam })

	// controls: every action must exist and name a real key
	defC := defaultControls()
	if s.Controls == nil {
		s.Controls = defC
		changed = true
	}
	for action, dk := range defC {
		name, ok := s.Controls[action]
		if !ok || name == "" {
			s.Controls[action] = dk
			changed = true
			continue
		}
		if _, valid := keyNameToCode[name]; !valid {
			s.Controls[action] = dk
			changed = true
		}
	}
	// drop unknown actions
	for action := range s.Controls {
		if _, known := defC[action]; !known {
			delete(s.Controls, action)
			changed = true
		}
	}

	// presets: repair each stored preset
	if s.Presets == nil {
		s.Presets = map[string]SoloPreset{}
		changed = true
	}
	for k, p := range s.Presets {
		if k != "dm" && k != "ctf" && k != "waves" {
			delete(s.Presets, k)
			changed = true
			continue
		}
		bad := false
		if p.Bots < 0 || p.Bots > 15 {
			p.Bots = 7
			bad = true
		}
		if p.Difficulty < 0 || p.Difficulty > 2 {
			p.Difficulty = 1
			bad = true
		}
		if p.FragLim < 1 || p.FragLim > 200 {
			p.FragLim = 15
			bad = true
		}
		if p.Team < -1 || p.Team > 1 {
			p.Team = 0
			bad = true
		}
		if p.Darkness < 0 || p.Darkness > 1 {
			p.Darkness = 0
			bad = true
		}
		if p.Fog < 0 || p.Fog > 1 {
			p.Fog = 0
			bad = true
		}
		if bad {
			s.Presets[k] = p
			changed = true
		}
	}
	return changed
}

func loadSettings() {
	if settingsPath == "" {
		settingsPath = settingsFile()
	}
	def := defaultSettings()
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		settings = def
		saveSettings()
		return
	}
	// parse into a raw field map so one corrupt field cannot wipe the file
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		// the whole file is not valid JSON: start clean
		settings = def
		saveSettings()
		return
	}

	s := def
	changed := false

	// numbers and strings: keep the default when the field is missing or bad
	field := func(key string, dst any, valid func() bool) {
		if !decodeField(raw, key, dst) {
			changed = true
			return
		}
		if !valid() {
			changed = true
		}
	}

	// capture the defaults for the per-field fallback
	d := def
	field("fov", &s.FOV, func() bool { return s.FOV >= 60 && s.FOV <= 130 })
	if s.FOV < 60 || s.FOV > 130 {
		s.FOV = d.FOV
	}
	field("sensitivity", &s.Sensitivity, func() bool { return s.Sensitivity >= 0.05 && s.Sensitivity <= 10 })
	if s.Sensitivity < 0.05 || s.Sensitivity > 10 {
		s.Sensitivity = d.Sensitivity
	}
	field("collar", &s.Collar, func() bool { return true })
	for i := 0; i < 3; i++ {
		if s.Collar[i] < 0 || s.Collar[i] > 255 {
			s.Collar = d.Collar
			changed = true
		}
	}
	field("resolution", &s.Resolution, func() bool { return resIndex(s.Resolution) >= 0 && s.Resolution != "" })
	if resIndex(s.Resolution) < 0 || s.Resolution == "" {
		s.Resolution = d.Resolution
	}
	field("threads", &s.Threads, func() bool { return s.Threads >= 0 && s.Threads <= 16 })
	if s.Threads < 0 || s.Threads > 16 {
		s.Threads = d.Threads
	}
	num := func(key string, dst *float64, lo, hi, defv float64) {
		if !decodeField(raw, key, dst) {
			*dst = defv
			changed = true
			return
		}
		if *dst < lo || *dst > hi {
			*dst = defv
			changed = true
		}
	}
	num("brightness", &s.Brightness, 0.5, 1.5, d.Brightness)
	num("contrast", &s.Contrast, 0.5, 1.5, d.Contrast)
	num("saturation", &s.Saturation, 0, 2, d.Saturation)
	num("bloom", &s.Bloom, 0, 1, d.Bloom)
	num("vignette", &s.Vignette, 0, 1, d.Vignette)
	num("scanlines", &s.Scanlines, 0, 1, d.Scanlines)
	num("flashlight_strength", &s.FlashlightStrength, 0, 1, d.FlashlightStrength)
	num("fisheye", &s.Fisheye, 0, 1, d.Fisheye)
	num("shake_scale", &s.ShakeScale, 0, 2, d.ShakeScale)
	num("sharpness", &s.Sharpness, 0, 1, d.Sharpness)
	if !decodeField(raw, "grenade_type", &s.GrenadeType) || s.GrenadeType < 0 || s.GrenadeType >= rr.NUM_GREN {
		s.GrenadeType = d.GrenadeType
		changed = true
	}
	num("death_color_strength", &s.DeathColorStrength, 0.05, 2, d.DeathColorStrength)
	num("zoom_fov", &s.ZoomFOV, 15, 90, d.ZoomFOV)
	num("zoom_speed", &s.ZoomSpeed, 2, 40, d.ZoomSpeed)
	num("zoom_sens", &s.ZoomSens, 0.1, 1.5, d.ZoomSens)
	num("move_fov", &s.MoveFOV, 0, 20, d.MoveFOV)

	if !decodeField(raw, "smooth_textures", &s.SmoothTextures) {
		s.SmoothTextures = d.SmoothTextures
		changed = true
	}
	if !decodeField(raw, "crosshair_style", &s.CrosshairStyle) || s.CrosshairStyle < 0 || s.CrosshairStyle > 3 {
		s.CrosshairStyle = d.CrosshairStyle
		changed = true
	}
	if !decodeField(raw, "crosshair_size", &s.CrosshairSize) || s.CrosshairSize < 2 || s.CrosshairSize > 24 {
		s.CrosshairSize = d.CrosshairSize
		changed = true
	}
	if !decodeField(raw, "crosshair_gap", &s.CrosshairGap) || s.CrosshairGap < 0 || s.CrosshairGap > 16 {
		s.CrosshairGap = d.CrosshairGap
		changed = true
	}
	if !decodeField(raw, "crosshair_thick", &s.CrosshairThick) || s.CrosshairThick < 1 || s.CrosshairThick > 5 {
		s.CrosshairThick = d.CrosshairThick
		changed = true
	}
	if !decodeField(raw, "crosshair_color", &s.CrosshairColor) {
		s.CrosshairColor = d.CrosshairColor
		changed = true
	}
	for i := 0; i < 3; i++ {
		if s.CrosshairColor[i] < 0 || s.CrosshairColor[i] > 255 {
			s.CrosshairColor = d.CrosshairColor
			changed = true
		}
	}
	if !decodeField(raw, "crosshair_dynamic", &s.CrosshairDynamic) {
		s.CrosshairDynamic = d.CrosshairDynamic
		changed = true
	}
	if !decodeField(raw, "gpu_post", &s.GPUPost) {
		s.GPUPost = d.GPUPost
		changed = true
	}
	if !decodeField(raw, "aa", &s.AA) || s.AA < 0 || s.AA > 2 {
		s.AA = d.AA
		changed = true
	}
	if !decodeField(raw, "show_fps", &s.ShowFPS) {
		s.ShowFPS = d.ShowFPS
		changed = true
	}
	if !decodeField(raw, "crisp_pixels", &s.CrispPixels) {
		s.CrispPixels = d.CrispPixels
		changed = true
	}
	if !decodeField(raw, "window", &s.WindowSize) || (s.WindowSize != "720" && s.WindowSize != "1080") {
		s.WindowSize = d.WindowSize
		changed = true
	}
	if !decodeField(raw, "fullscreen", &s.Fullscreen) {
		s.Fullscreen = d.Fullscreen
		changed = true
	}
	if !decodeField(raw, "nametags", &s.Nametags) {
		s.Nametags = d.Nametags
		changed = true
	}
	if !decodeField(raw, "death_color_on", &s.DeathColorOn) {
		s.DeathColorOn = d.DeathColorOn
		changed = true
	}
	if !decodeField(raw, "death_color", &s.DeathColor) {
		s.DeathColor = d.DeathColor
		changed = true
	}
	for i := 0; i < 3; i++ {
		if s.DeathColor[i] < 0 || s.DeathColor[i] > 255 {
			s.DeathColor = d.DeathColor
			changed = true
		}
	}
	if !decodeField(raw, "controls", &s.Controls) {
		s.Controls = defaultControls()
		changed = true
	}
	if !decodeField(raw, "presets", &s.Presets) {
		s.Presets = map[string]SoloPreset{}
		changed = true
	}

	if !decodeField(raw, "server_addr", &s.ServerAddr) || strings.TrimSpace(s.ServerAddr) == "" {
		s.ServerAddr = d.ServerAddr
		changed = true
	}
	if len(s.ServerAddr) > 40 {
		s.ServerAddr = s.ServerAddr[:40]
		changed = true
	}
	if !decodeField(raw, "player_name", &s.PlayerName) || strings.TrimSpace(s.PlayerName) == "" {
		s.PlayerName = d.PlayerName
		changed = true
	}
	if len(s.PlayerName) > 14 {
		s.PlayerName = s.PlayerName[:14]
		changed = true
	}
	if !decodeField(raw, "menu_team", &s.MenuTeam) || s.MenuTeam < -1 || s.MenuTeam > 1 {
		s.MenuTeam = d.MenuTeam
		changed = true
	}

	// fill in missing/invalid keys, presets and anything out of range
	if sanitizeSettings(&s, def) {
		changed = true
	}
	settings = s
	if changed {
		saveSettings()
	}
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
