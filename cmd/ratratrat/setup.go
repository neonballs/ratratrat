package main

import (
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	rr "ratratrat"
)

// Single-player pre-game setup screen (opened by 1/2/3 from the main menu).

var (
	setupOpen     = false
	setupMode     = 0
	setupBots     = 7
	setupDiff     = 1
	setupFragLim  = 15
	setupTeam     = 0
	setupFlash    = false
	setupDark     = 0.0
	setupFog      = 0.0
	setupClass    = false
	setupNoRegen  = false
	setupRedBots  = 4
	setupBlueBots = 3
	setupMapIdx   = 0
	lastSoloCfg   = rr.Config{Mode: rr.MODE_DM, Bots: 7, Difficulty: 1, FragLim: 15}
)

// rowPitch returns the vertical pitch for the current mode's rows so the
// whole form (including the START button) always fits above ESC = BACK.
func rowPitch() int {
	n := setupRowCount()
	if n < 1 {
		return setRowH
	}
	avail := 684 - setRowY // bottom limit for the START button
	p := (avail - 52) / n
	if p > setRowH {
		p = setRowH
	}
	if p < 34 {
		p = 34
	}
	return p
}

// geometry (shared between input and draw)
const (
	setRowY = 168 // top of the first row
	setRowH = 50  // max row pitch (rows can never overlap)
	setCtlX = 470
	setBtnW = 120
	setBtnH = 40
	setBtnY = 2 // button offset inside a row
	setStep = 46
)

func openSetup(mode int) {
	setupOpen = true
	setupMode = mode
	// start from the last used preset for this mode, else the defaults
	cfg := defaultSoloCfg(mode)
	if p, ok := settings.Presets[modeKey(mode)]; ok {
		setupBots = p.Bots
		setupDiff = p.Difficulty
		setupFragLim = p.FragLim
		setupTeam = p.Team
		setupFlash = p.Flashlight
		setupDark = p.Darkness
		setupFog = p.Fog
		setupClass = p.ClassMode
		setupNoRegen = p.NoRegen
		setupRedBots = p.RedBots
		setupBlueBots = p.BlueBots
		setupMapIdx = p.MapIdx
		if names := rr.MapsForMode(mode); setupMapIdx < 0 || setupMapIdx >= len(names) {
			setupMapIdx = 0
		}
		if rr.IsTeamMode(mode) && (setupTeam < 0 || setupTeam > 1) {
			setupTeam = 0
		}
		// older presets predate the per-team counts (both 0): use defaults
		if setupRedBots <= 0 && setupBlueBots <= 0 {
			setupRedBots, setupBlueBots = 4, 3
		}
		if setupRedBots < 0 {
			setupRedBots = 4
		}
		if setupBlueBots < 0 {
			setupBlueBots = 3
		}
		return
	}
	setupBots = cfg.Bots
	setupDiff = cfg.Difficulty
	setupFragLim = cfg.FragLim
	if rr.IsTeamMode(mode) {
		setupTeam = 0
	}
	setupRedBots = 4
	setupBlueBots = 3
	setupMapIdx = 0
}

// savePreset remembers the current setup for this mode.
func savePreset() {
	if settings.Presets == nil {
		settings.Presets = map[string]SoloPreset{}
	}
	settings.Presets[modeKey(setupMode)] = SoloPreset{
		Bots:       setupBots,
		Difficulty: setupDiff,
		FragLim:    setupFragLim,
		Team:       setupTeam,
		Flashlight: setupFlash,
		Darkness:   setupDark,
		Fog:        setupFog,
		ClassMode:  setupClass,
		NoRegen:    setupNoRegen,
		RedBots:    setupRedBots,
		BlueBots:   setupBlueBots,
		MapIdx:     setupMapIdx,
	}
	saveSettings()
}

// setupModifiers carries the flashlight / darkness / fog choices between runs.
func setupModifiers() (bool, float64, float64) { return setupFlash, setupDark, setupFog }

func defaultSoloCfg(mode int) rr.Config {
	switch mode {
	case rr.MODE_WAVES:
		return rr.Config{Mode: mode, Bots: 0, Difficulty: 1, FragLim: 15}
	case rr.MODE_CTF:
		return rr.Config{Mode: mode, Bots: 7, Difficulty: 1, FragLim: 5}
	}
	return rr.Config{Mode: mode, Bots: 7, Difficulty: 1, FragLim: 15}
}

func setupConfig() rr.Config {
	names := rr.MapsForMode(setupMode)
	mapName := ""
	if setupMapIdx >= 0 && setupMapIdx < len(names) {
		mapName = names[setupMapIdx]
	}
	c := rr.Config{Mode: setupMode, Map: mapName, Bots: setupBots, Difficulty: setupDiff, FragLim: setupFragLim, Team: -1,
		Flashlight: setupFlash, Darkness: setupDark, Fog: setupFog, ClassMode: setupClass, NoRegen: setupNoRegen}
	if setupMode == rr.MODE_WAVES {
		c.Bots = 0
	}
	if rr.IsTeamMode(setupMode) {
		c.Team = setupTeam
		// explicit team per bot so the player controls both sides
		var bt []int
		for i := 0; i < setupRedBots; i++ {
			bt = append(bt, 0)
		}
		for i := 0; i < setupBlueBots; i++ {
			bt = append(bt, 1)
		}
		c.BotTeams = bt
		c.Bots = len(bt)
	}
	return c
}

func setupHasTeam() bool { return rr.IsTeamMode(setupMode) }

// rows present for the current mode
func setupHasBots() bool { return setupMode != rr.MODE_WAVES }
func setupHasFrag() bool { return setupMode == rr.MODE_DM }

func setupRowCount() int {
	n := 8 // map + difficulty + flashlight + darkness + fog + class + regen + start
	if setupHasTeam() {
		n += 3 // your team + red bots + blue bots (replaces the single bot count)
	} else if setupHasBots() {
		n++
	}
	if setupHasFrag() {
		n++
	}
	return n
}

func setupRowKind(i int) string {
	if i == 0 {
		return "map"
	}
	i--
	if setupHasTeam() {
		if i == 0 {
			return "team"
		}
		i--
		if i == 0 {
			return "redbots"
		}
		i--
		if i == 0 {
			return "bluebots"
		}
		i--
	} else if setupHasBots() {
		if i == 0 {
			return "bots"
		}
		i--
	}
	if i == 0 {
		return "diff"
	}
	i--
	if setupHasFrag() {
		if i == 0 {
			return "frag"
		}
		i--
	}
	switch i {
	case 0:
		return "flash"
	case 1:
		return "dark"
	case 2:
		return "fog"
	case 3:
		return "class"
	case 4:
		return "regen"
	}
	return "start"
}

func updateSetupInput() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		setupOpen = false
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		startSolo()
		return
	}

	mx, my := ebiten.CursorPosition()
	clicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)
	leftDown := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)

	for i := 0; i < setupRowCount(); i++ {
		y := setRowY + i*rowPitch()
		switch setupRowKind(i) {
		case "map":
			names := rr.MapsForMode(setupMode)
			if len(names) > 0 {
				if clicked && hit(mx, my, setCtlX, y, 120, setBtnH) {
					setupMapIdx = (setupMapIdx + len(names) - 1) % len(names)
				}
				if clicked && hit(mx, my, setCtlX+300, y, 120, setBtnH) {
					setupMapIdx = (setupMapIdx + 1) % len(names)
				}
			}
		case "team":
			for t := 0; t < 2; t++ {
				bx := setCtlX + t*(setBtnW+10)
				if clicked && hit(mx, my, bx, y, setBtnW, setBtnH) {
					setupTeam = t
				}
			}
		case "redbots":
			if clicked && hit(mx, my, setCtlX, y, setBtnW, setBtnH) && setupRedBots > 0 {
				setupRedBots--
			}
			if clicked && hit(mx, my, setCtlX+setBtnW+140, y, setBtnW, setBtnH) && setupRedBots < 15 {
				setupRedBots++
			}
		case "bluebots":
			if clicked && hit(mx, my, setCtlX, y, setBtnW, setBtnH) && setupBlueBots > 0 {
				setupBlueBots--
			}
			if clicked && hit(mx, my, setCtlX+setBtnW+140, y, setBtnW, setBtnH) && setupBlueBots < 15 {
				setupBlueBots++
			}
		case "bots":
			if clicked && hit(mx, my, setCtlX, y, setBtnW, setBtnH) {
				setupBots--
				if setupBots < 0 {
					setupBots = 0
				}
			}
			if clicked && hit(mx, my, setCtlX+setBtnW+140, y, setBtnW, setBtnH) {
				setupBots++
				if setupBots > 15 {
					setupBots = 15
				}
			}
		case "diff":
			for d := 0; d < 3; d++ {
				bx := setCtlX + d*(setBtnW+10)
				if clicked && hit(mx, my, bx, y, setBtnW, setBtnH) {
					setupDiff = d
				}
			}
		case "frag":
			// draggable slider 5..50
			if clicked && hit(mx, my, setCtlX-12, y-6, sliderW+24, setBtnH+12) {
				dragSlider = i
			}
			if dragSlider == i {
				if leftDown {
					f := clamp(float64(mx-setCtlX)/float64(sliderW), 0, 1)
					setupFragLim = 5 + int(f*45+0.5)
					if setupFragLim > 50 {
						setupFragLim = 50
					}
				} else {
					dragSlider = -1
				}
			}
		case "flash":
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				if clicked && hit(mx, my, bx, y, setBtnW, setBtnH) {
					setupFlash = v == 1
				}
			}
		case "dark":
			if clicked && hit(mx, my, setCtlX-12, y-6, sliderW+24, setBtnH+12) {
				dragSlider = i
			}
			if dragSlider == i {
				if leftDown {
					f := clamp(float64(mx-setCtlX)/float64(sliderW), 0, 1)
					setupDark = f
				} else {
					dragSlider = -1
				}
			}
		case "fog":
			if clicked && hit(mx, my, setCtlX-12, y-6, sliderW+24, setBtnH+12) {
				dragSlider = i
			}
			if dragSlider == i {
				if leftDown {
					f := clamp(float64(mx-setCtlX)/float64(sliderW), 0, 1)
					setupFog = f
				} else {
					dragSlider = -1
				}
			}
		case "class":
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				if clicked && hit(mx, my, bx, y, setBtnW, setBtnH) {
					setupClass = v == 1
				}
			}
		case "regen":
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				if clicked && hit(mx, my, bx, y, setBtnW, setBtnH) {
					setupNoRegen = v == 0 // 0 = ON, 1 = OFF
				}
			}
		case "start":
			if clicked && hit(mx, my, setCtlX, y, 300, 52) {
				startSolo()
				return
			}
		}
	}
}

func startSolo() {
	setupOpen = false
	savePreset()
	lastSoloCfg = setupConfig()
	startSoloWith(lastSoloCfg)
}

var setupTitles = map[int]string{
	rr.MODE_DM:    "DEATHMATCH",
	rr.MODE_CTF:   "CAPTURE THE FLAG",
	rr.MODE_WAVES: "WAVES",
}

var diffNames = []string{"EASY", "NORMAL", "HARD"}
var diffCols = []color.RGBA{
	{110, 230, 140, 255},
	{255, 190, 90, 255},
	{255, 100, 90, 255},
}

func drawSetup(screen *ebiten.Image) {
	initUI()
	// backdrop
	bands := 40
	for i := 0; i < bands; i++ {
		t := float64(i) / float64(bands-1)
		fillRect(screen, 0, i*SCRH/bands, SCRW, SCRH/bands+1,
			color.RGBA{byte(lerp(22, 8, t)), byte(lerp(14, 6, t)), byte(lerp(40, 18, t)), 255})
	}
	acc := modeAccent(setupMode)
	drawTextCenteredShadow(screen, setupTitles[setupMode], SCRW/2, 46, 4, color.RGBA{250, 240, 230, 255})
	fillRect(screen, SCRW/2-220, 118, 440, 4, acc)
	drawTextCentered(screen, "SINGLE PLAYER SETUP", SCRW/2, 130, 1.4, color.RGBA{170, 170, 190, 255})

	mx, my := ebiten.CursorPosition()
	for i := 0; i < setupRowCount(); i++ {
		y := setRowY + i*rowPitch()
		switch setupRowKind(i) {
		case "map":
			names := rr.MapsForMode(setupMode)
			cur := ""
			if setupMapIdx >= 0 && setupMapIdx < len(names) {
				cur = names[setupMapIdx]
			}
			drawText(screen, "MAP", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			hoverL := hit(mx, my, setCtlX, y, 120, setBtnH)
			hoverR := hit(mx, my, setCtlX+300, y, 120, setBtnH)
			drawBtn(screen, setCtlX, y, 120, setBtnH, "<", hoverL, acc)
			drawBtn(screen, setCtlX+300, y, 120, setBtnH, ">", hoverR, acc)
			drawTextCenteredShadow(screen, strings.ToUpper(cur), setCtlX+195, y+10, 1.6, color.RGBA{255, 240, 220, 255})
			drawText(screen, itoa(setupMapIdx+1)+"/"+itoa(len(names)), setCtlX+258, y+13, 1.1, color.RGBA{140, 140, 160, 255})
		case "team":
			drawText(screen, "YOUR TEAM", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			names := []string{"RED", "BLUE"}
			cols := []color.RGBA{{255, 90, 90, 255}, {110, 150, 255, 255}}
			for t := 0; t < 2; t++ {
				bx := setCtlX + t*(setBtnW+10)
				active := t == setupTeam
				hover := hit(mx, my, bx, y, setBtnW, setBtnH)
				bg := color.RGBA{20, 20, 32, 240}
				bd := color.RGBA{70, 70, 96, 255}
				tc := color.RGBA{170, 170, 190, 255}
				if active {
					bg = color.RGBA{44, 26, 30, 240}
					bd = cols[t]
					tc = color.RGBA{255, 245, 240, 255}
				} else if hover {
					bd = color.RGBA{130, 130, 170, 255}
					tc = color.RGBA{220, 220, 235, 255}
				}
				fillRect(screen, bx, y, setBtnW, setBtnH, bg)
				strokeRect(screen, bx, y, setBtnW, setBtnH, 2, bd)
				drawTextCentered(screen, names[t], bx+setBtnW/2, y+12, 1.5, tc)
			}
		case "bots", "redbots", "bluebots":
			label := "BOT COUNT"
			val := setupBots
			col := color.RGBA{255, 240, 220, 255}
			switch setupRowKind(i) {
			case "redbots":
				label = "RED BOTS"
				val = setupRedBots
				col = color.RGBA{255, 150, 140, 255}
			case "bluebots":
				label = "BLUE BOTS"
				val = setupBlueBots
				col = color.RGBA{150, 190, 255, 255}
			}
			drawText(screen, label, 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			hoverMinus := hit(mx, my, setCtlX, y, setBtnW, setBtnH)
			hoverPlus := hit(mx, my, setCtlX+setBtnW+140, y, setBtnW, setBtnH)
			drawBtn(screen, setCtlX, y, setBtnW, setBtnH, "-", hoverMinus, acc)
			drawBtn(screen, setCtlX+setBtnW+140, y, setBtnW, setBtnH, "+", hoverPlus, acc)
			drawTextCenteredShadow(screen, itoa(val), setCtlX+setBtnW+70, y+8, 2.2, col)
		case "diff":
			drawText(screen, "BOT DIFFICULTY", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			for d := 0; d < 3; d++ {
				bx := setCtlX + d*(setBtnW+10)
				active := d == setupDiff
				hover := hit(mx, my, bx, y, setBtnW, setBtnH)
				bg := color.RGBA{20, 20, 32, 240}
				bd := color.RGBA{70, 70, 96, 255}
				tc := color.RGBA{170, 170, 190, 255}
				if active {
					bg = color.RGBA{44, 30, 24, 240}
					bd = diffCols[d]
					tc = color.RGBA{255, 245, 235, 255}
				} else if hover {
					bd = color.RGBA{130, 130, 170, 255}
					tc = color.RGBA{220, 220, 235, 255}
				}
				fillRect(screen, bx, y, setBtnW, setBtnH, bg)
				strokeRect(screen, bx, y, setBtnW, setBtnH, 2, bd)
				drawTextCentered(screen, diffNames[d], bx+setBtnW/2, y+12, 1.5, tc)
			}
		case "frag":
			drawText(screen, "FRAG LIMIT", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			frac := clamp(float64(setupFragLim-5)/45.0, 0, 1)
			ty := y + 12
			fillRect(screen, setCtlX, ty, sliderW, 14, color.RGBA{30, 30, 44, 240})
			fillRect(screen, setCtlX, ty, int(float64(sliderW)*frac), 14, acc)
			bd := color.RGBA{90, 90, 120, 255}
			if dragSlider == i {
				bd = acc
			}
			strokeRect(screen, setCtlX, ty, sliderW, 14, 1, bd)
			kx := setCtlX + int(float64(sliderW)*frac)
			fillRect(screen, kx-3, ty-4, 6, 22, color.RGBA{250, 240, 230, 255})
			drawText(screen, itoa(setupFragLim), setCtlX+sliderW+16, y+10, 1.6, color.RGBA{170, 220, 255, 255})
		case "flash":
			drawText(screen, "FLASHLIGHT MODE", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			names := []string{"OFF", "ON"}
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				active := (v == 1) == setupFlash
				hover := hit(mx, my, bx, y, setBtnW, setBtnH)
				bg := color.RGBA{20, 20, 32, 240}
				bd := color.RGBA{70, 70, 96, 255}
				tc := color.RGBA{170, 170, 190, 255}
				if active {
					bg = color.RGBA{44, 40, 22, 240}
					bd = color.RGBA{255, 220, 120, 255}
					tc = color.RGBA{255, 248, 220, 255}
				} else if hover {
					bd = color.RGBA{130, 130, 170, 255}
					tc = color.RGBA{220, 220, 235, 255}
				}
				fillRect(screen, bx, y, setBtnW, setBtnH, bg)
				strokeRect(screen, bx, y, setBtnW, setBtnH, 2, bd)
				drawTextCentered(screen, names[v], bx+setBtnW/2, y+12, 1.5, tc)
			}
		case "class":
			drawText(screen, "CLASS MODE", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			names := []string{"OFF", "ON"}
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				active := (v == 1) == setupClass
				hover := hit(mx, my, bx, y, setBtnW, setBtnH)
				bg := color.RGBA{20, 20, 32, 240}
				bd := color.RGBA{70, 70, 96, 255}
				tc := color.RGBA{170, 170, 190, 255}
				if active {
					bg = color.RGBA{26, 40, 50, 240}
					bd = color.RGBA{120, 220, 255, 255}
					tc = color.RGBA{230, 248, 255, 255}
				} else if hover {
					bd = color.RGBA{130, 130, 170, 255}
					tc = color.RGBA{220, 220, 235, 255}
				}
				fillRect(screen, bx, y, setBtnW, setBtnH, bg)
				strokeRect(screen, bx, y, setBtnW, setBtnH, 2, bd)
				drawTextCentered(screen, names[v], bx+setBtnW/2, y+12, 1.5, tc)
			}
		case "regen":
			drawText(screen, "HEALTH REGEN", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			names := []string{"ON", "OFF"}
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				active := (v == 1) == setupNoRegen
				hover := hit(mx, my, bx, y, setBtnW, setBtnH)
				bg := color.RGBA{20, 20, 32, 240}
				bd := color.RGBA{70, 70, 96, 255}
				tc := color.RGBA{170, 170, 190, 255}
				if active {
					bg = color.RGBA{26, 50, 34, 240}
					bd = color.RGBA{120, 240, 150, 255}
					tc = color.RGBA{232, 255, 238, 255}
				} else if hover {
					bd = color.RGBA{130, 130, 170, 255}
					tc = color.RGBA{220, 220, 235, 255}
				}
				fillRect(screen, bx, y, setBtnW, setBtnH, bg)
				strokeRect(screen, bx, y, setBtnW, setBtnH, 2, bd)
				drawTextCentered(screen, names[v], bx+setBtnW/2, y+12, 1.5, tc)
			}
		case "dark":
			drawText(screen, "DARKNESS", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			frac := clamp(setupDark, 0, 1)
			ty := y + 12
			fillRect(screen, setCtlX, ty, sliderW, 14, color.RGBA{30, 30, 44, 240})
			fillRect(screen, setCtlX, ty, int(float64(sliderW)*frac), 14, color.RGBA{120, 140, 220, 255})
			bd := color.RGBA{90, 90, 120, 255}
			if dragSlider == i {
				bd = acc
			}
			strokeRect(screen, setCtlX, ty, sliderW, 14, 1, bd)
			kx := setCtlX + int(float64(sliderW)*frac)
			fillRect(screen, kx-3, ty-4, 6, 22, color.RGBA{250, 240, 230, 255})
			drawText(screen, itoa(int(frac*100))+"%", setCtlX+sliderW+16, y+10, 1.6, color.RGBA{170, 220, 255, 255})
		case "fog":
			drawText(screen, "FOG", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			frac := clamp(setupFog, 0, 1)
			ty := y + 12
			fillRect(screen, setCtlX, ty, sliderW, 14, color.RGBA{30, 30, 44, 240})
			fillRect(screen, setCtlX, ty, int(float64(sliderW)*frac), 14, color.RGBA{140, 170, 190, 255})
			bd := color.RGBA{90, 90, 120, 255}
			if dragSlider == i {
				bd = acc
			}
			strokeRect(screen, setCtlX, ty, sliderW, 14, 1, bd)
			kx := setCtlX + int(float64(sliderW)*frac)
			fillRect(screen, kx-3, ty-4, 6, 22, color.RGBA{250, 240, 230, 255})
			drawText(screen, itoa(int(frac*100))+"%", setCtlX+sliderW+16, y+10, 1.6, color.RGBA{170, 220, 255, 255})
		case "start":
			hover := hit(mx, my, setCtlX, y, 300, 52)
			bg := color.RGBA{24, 60, 46, 240}
			bd := acc
			if hover {
				bg = color.RGBA{36, 96, 70, 245}
				strokeRect(screen, setCtlX-4, y-4, 308, 60, 2, color.RGBA{acc.R, acc.G, acc.B, 120})
			}
			fillRect(screen, setCtlX, y, 300, 52, bg)
			strokeRect(screen, setCtlX, y, 300, 52, 3, bd)
			drawTextCenteredShadow(screen, "START  [ENTER]", setCtlX+150, y+17, 1.8, color.RGBA{240, 255, 245, 255})
		}
	}

	drawTextCentered(screen, "ESC = BACK", SCRW/2, 690, 1.4, color.RGBA{120, 120, 140, 255})

	flushRects()
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(clamp(settings.Vignette, 0, 1)))
	screen.DrawImage(vignette, op)
	op2 := &ebiten.DrawImageOptions{}
	op2.ColorScale.ScaleAlpha(float32(clamp(settings.Scanlines, 0, 1)))
	screen.DrawImage(scanlines, op2)
}

func drawBtn(screen *ebiten.Image, x, y, w, h int, label string, hover bool, acc color.RGBA) {
	bg := color.RGBA{22, 22, 36, 240}
	bd := color.RGBA{70, 70, 96, 255}
	if hover {
		bg = color.RGBA{40, 36, 60, 240}
		bd = acc
	}
	fillRect(screen, x, y, w, h, bg)
	strokeRect(screen, x, y, w, h, 2, bd)
	drawTextCentered(screen, label, x+w/2, y+10, 2, color.RGBA{240, 240, 250, 255})
}
