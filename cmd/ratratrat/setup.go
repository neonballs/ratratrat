package main

import (
	"image/color"
	"math"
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
	setupDefFrag  = 20
	setupTeam     = 0
	setupFlash    = false
	setupDark     = 0.0
	setupFog      = 0.0
	setupClass    = false
	setupOrb      = false // jump orb ability: off by default
	setupLives    = 0     // limited lives in DM/TDM (0 = unlimited)
	setupNoRegen  = false
	setupRedBots  = 4
	setupBlueBots = 3
	setupMapIdx   = 0
	lastSoloCfg   = rr.Config{Mode: rr.MODE_DM, Bots: 7, Difficulty: 1, FragLim: 15}
)

// geometry (shared between input and draw)
const (
	setCtlX = 470
	setBtnW = 120
	setBtnH = 40
	setBtnY = 2 // button offset inside a row
	setStep = 46

	// scrolling list: rows live in a fixed viewport and scroll under it
	setupViewTop = 150 // top of the scrollable region (below the title)
	setupViewBot = 618 // bottom of the scrollable region (above START)
	setupPitch   = 56  // row pitch inside the list
	setupPad     = 10  // padding at the top and bottom of the list
	setupBarX    = 1150
	setupBarW    = 12

	// the START button is pinned below the list so it is always reachable
	setupStartX = 490
	setupStartY = 636
	setupStartW = 300
	setupStartH = 52
)

// setupScroll is the current scroll offset of the list, in pixels.
var setupScroll = 0.0

// setupScrollDrag is true while the scrollbar thumb is being dragged.
var setupScrollDrag = false

// setupContentH is the total height of the row list.
func setupContentH() int {
	return setupRowCount()*setupPitch + 2*setupPad
}

// setupViewH is the height of the scroll viewport.
func setupViewH() int { return setupViewBot - setupViewTop }

// setupMaxScroll is the furthest the list can scroll.
func setupMaxScroll() int {
	m := setupContentH() - setupViewH()
	if m < 0 {
		m = 0
	}
	return m
}

// setupClampScroll keeps the scroll offset inside its range.
func setupClampScroll() {
	m := float64(setupMaxScroll())
	if setupScroll > m {
		setupScroll = m
	}
	if setupScroll < 0 {
		setupScroll = 0
	}
}

// setupRowTop returns the on-screen y of row i's top edge.
func setupRowTop(i int) int {
	return setupViewTop + setupPad + i*setupPitch - int(setupScroll)
}

// setupRowVisible reports whether row i is fully inside the viewport.
func setupRowVisible(i int) bool {
	y := setupRowTop(i)
	return y >= setupViewTop && y+setBtnH <= setupViewBot
}

// setupRowDrawable reports whether row i should be drawn at all (any part
// of it inside the viewport).
func setupRowDrawable(i int) bool {
	y := setupRowTop(i)
	return y+setBtnH > setupViewTop && y < setupViewBot
}

// setupScrollBy moves the list by dy pixels (clamped).
func setupScrollBy(dy float64) {
	setupScroll += dy
	setupClampScroll()
}

func openSetup(mode int) {
	setupOpen = true
	setupMode = mode
	setupScroll = 0
	setupScrollDrag = false
	// start from the last used preset for this mode, else the defaults
	cfg := defaultSoloCfg(mode)
	// CTF has a fixed capture target (the row is hidden), so a stale frag
	// limit from another mode can never leak in
	if mode == rr.MODE_CTF {
		cfg.FragLim = 5
	}
	if p, ok := settings.Presets[modeKey(mode)]; ok {
		setupBots = p.Bots
		setupDiff = p.Difficulty
		setupFragLim = p.FragLim
		if p.DefFragLim > 0 {
			setupDefFrag = p.DefFragLim
		}
		if mode == rr.MODE_CTF {
			setupFragLim = 5
		}
		setupTeam = p.Team
		setupFlash = p.Flashlight
		setupDark = p.Darkness
		setupFog = p.Fog
		setupClass = p.ClassMode
		setupOrb = p.Orb
		setupLives = p.Lives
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
	setupDefFrag = 20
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
		DefFragLim: setupDefFrag,
		Team:       setupTeam,
		Flashlight: setupFlash,
		Darkness:   setupDark,
		Fog:        setupFog,
		ClassMode:  setupClass,
		Orb:        setupOrb,
		Lives:      setupLives,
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
	case rr.MODE_DEFUSE:
		return rr.Config{Mode: mode, Bots: 6, Difficulty: 1, FragLim: 8}
	}
	return rr.Config{Mode: mode, Bots: 7, Difficulty: 1, FragLim: 15}
}

func setupConfig() rr.Config {
	names := rr.MapsForMode(setupMode)
	mapName := ""
	if setupMapIdx >= 0 && setupMapIdx < len(names) {
		mapName = names[setupMapIdx]
	}
	c := rr.Config{Mode: setupMode, Map: mapName, Bots: setupBots, Difficulty: setupDiff, FragLim: setupFragLim, DefFragLim: setupDefFrag, Team: -1,
		Flashlight: setupFlash, Darkness: setupDark, Fog: setupFog, ClassMode: setupClass, Orb: setupOrb, Lives: setupLives, NoRegen: setupNoRegen}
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
func setupHasFrag() bool { return setupMode == rr.MODE_DM || setupMode == rr.MODE_DEFUSE }

// setupHasDefFrag: defuse also has a team-frag target that ends the match.
func setupHasDefFrag() bool { return setupMode == rr.MODE_DEFUSE }

// setupHasLives: limited lives / spectate is offered in the respawn modes
func setupHasLives() bool { return setupMode == rr.MODE_DM || setupMode == rr.MODE_TDM }

func setupRowCount() int {
	n := 8 // map + difficulty + flashlight + darkness + fog + class + orb + regen
	if setupHasTeam() {
		n += 3 // your team + red bots + blue bots (replaces the single bot count)
	} else if setupHasBots() {
		n++
	}
	if setupHasFrag() {
		n++
	}
	if setupHasDefFrag() {
		n++
	}
	if setupHasLives() {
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
	if setupHasDefFrag() {
		if i == 0 {
			return "defrag"
		}
		i--
	}
	if setupHasLives() {
		if i == 0 {
			return "lives"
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
		return "orb"
	case 5:
		return "regen"
	}
	return "regen" // unreachable: the count matches the cases above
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

	// ---- scrolling ----
	// mouse wheel
	_, wy := ebiten.Wheel()
	if wy != 0 {
		setupScrollBy(-wy * 56)
	}
	// keyboard
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) {
		setupScrollBy(setupPitch)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) {
		setupScrollBy(-setupPitch)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		setupScrollBy(float64(setupViewH()))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		setupScrollBy(-float64(setupViewH()))
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		setupScroll = 0
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnd) {
		setupScroll = float64(setupMaxScroll())
	}
	// scrollbar drag
	if clicked && hit(mx, my, setupBarX-8, setupViewTop, setupBarW+16, setupViewH()) {
		setupScrollDrag = true
	}
	if setupScrollDrag {
		if leftDown {
			f := clamp(float64(my-setupViewTop)/float64(setupViewH()), 0, 1)
			setupScroll = f * float64(setupMaxScroll())
			// snap to whole rows so the list never shows a half row
			setupScroll = math.Round(setupScroll/float64(setupPitch)) * float64(setupPitch)
			setupClampScroll()
		} else {
			setupScrollDrag = false
		}
	}

	// ---- rows ----
	// only rows fully inside the viewport accept clicks
	for i := 0; i < setupRowCount(); i++ {
		if !setupRowVisible(i) {
			continue
		}
		y := setupRowTop(i)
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
		case "defrag":
			// draggable slider 10..60 team frags to win the defuse match
			if clicked && hit(mx, my, setCtlX-12, y-6, sliderW+24, setBtnH+12) {
				dragSlider = i
			}
			if dragSlider == i {
				if leftDown {
					f := clamp(float64(mx-setCtlX)/float64(sliderW), 0, 1)
					setupDefFrag = 10 + int(f*50+0.5)
					if setupDefFrag > 60 {
						setupDefFrag = 60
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
		case "lives":
			// 0 = unlimited, otherwise a small set of choices
			for v := 0; v < 4; v++ {
				bx := setCtlX + v*(setBtnW+10)
				if clicked && hit(mx, my, bx, y, setBtnW, setBtnH) {
					setupLives = []int{0, 3, 5, 10}[v]
				}
			}
		case "orb":
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				if clicked && hit(mx, my, bx, y, setBtnW, setBtnH) {
					setupOrb = v == 1
				}
			}
		case "regen":
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				if clicked && hit(mx, my, bx, y, setBtnW, setBtnH) {
					setupNoRegen = v == 0 // 0 = ON, 1 = OFF
				}
			}
		}
	}

	// fixed START button at the bottom of the screen
	if clicked && hit(mx, my, setupStartX, setupStartY, setupStartW, setupStartH) {
		startSolo()
		return
	}
}

func startSolo() {
	setupOpen = false
	savePreset()
	lastSoloCfg = setupConfig()
	startSoloWith(lastSoloCfg)
}

var setupTitles = map[int]string{
	rr.MODE_DM:     "RAT BRAWL",
	rr.MODE_CTF:    "CHEESE HEIST",
	rr.MODE_WAVES:  "SWARMS",
	rr.MODE_TDM:    "PACK BRAWL",
	rr.MODE_DEFUSE: "BOMB DEFUSE",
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

	mx, my := ebiten.CursorPosition()
	for i := 0; i < setupRowCount(); i++ {
		if !setupRowVisible(i) {
			continue // fully inside the viewport only: no half-cut buttons
		}
		y := setupRowTop(i)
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
			drawText(screen, "YOUR SIDE", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			names := []string{"RED", "BLUE"}
			if setupMode == rr.MODE_DEFUSE {
				names = []string{"ATTACKER", "DEFENDER"}
			}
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
				fillRoundRect(screen, bx, y, setBtnW, setBtnH, 8, bg)
				strokeRoundRect(screen, bx, y, setBtnW, setBtnH, 8, 2, bd)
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
				fillRoundRect(screen, bx, y, setBtnW, setBtnH, 8, bg)
				strokeRoundRect(screen, bx, y, setBtnW, setBtnH, 8, 2, bd)
				drawTextCentered(screen, diffNames[d], bx+setBtnW/2, y+12, 1.5, tc)
			}
		case "frag":
			fragLabel := "BITE LIMIT"
			if setupMode == rr.MODE_DEFUSE {
				fragLabel = "ROUNDS TO WIN"
			}
			drawText(screen, fragLabel, 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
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
		case "defrag":
			drawText(screen, "FRAGS TO WIN", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			frac := clamp(float64(setupDefFrag-10)/50.0, 0, 1)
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
			drawText(screen, itoa(setupDefFrag), setCtlX+sliderW+16, y+10, 1.6, color.RGBA{170, 220, 255, 255})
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
				fillRoundRect(screen, bx, y, setBtnW, setBtnH, 8, bg)
				strokeRoundRect(screen, bx, y, setBtnW, setBtnH, 8, 2, bd)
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
				fillRoundRect(screen, bx, y, setBtnW, setBtnH, 8, bg)
				strokeRoundRect(screen, bx, y, setBtnW, setBtnH, 8, 2, bd)
				drawTextCentered(screen, names[v], bx+setBtnW/2, y+12, 1.5, tc)
			}
		case "lives":
			drawText(screen, "LIVES", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			opts := []int{0, 3, 5, 10}
			names := []string{"UNLIM", "3", "5", "10"}
			for v := 0; v < 4; v++ {
				bx := setCtlX + v*(setBtnW+10)
				active := setupLives == opts[v]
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
				fillRoundRect(screen, bx, y, setBtnW, setBtnH, 8, bg)
				strokeRoundRect(screen, bx, y, setBtnW, setBtnH, 8, 2, bd)
				drawTextCentered(screen, names[v], bx+setBtnW/2, y+12, 1.5, tc)
			}
		case "orb":
			drawText(screen, "JUMP ORB", 130, y+9, 1.8, color.RGBA{220, 220, 235, 255})
			names := []string{"OFF", "ON"}
			for v := 0; v < 2; v++ {
				bx := setCtlX + v*(setBtnW+10)
				active := (v == 1) == setupOrb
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
				fillRoundRect(screen, bx, y, setBtnW, setBtnH, 8, bg)
				strokeRoundRect(screen, bx, y, setBtnW, setBtnH, 8, 2, bd)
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
				fillRoundRect(screen, bx, y, setBtnW, setBtnH, 8, bg)
				strokeRoundRect(screen, bx, y, setBtnW, setBtnH, 8, 2, bd)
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
		}
	}

	// ---- mask the scroll viewport ----
	// opaque bands above and below the list hide the rows that scroll out,
	// so the list reads as a clean clipped window without a clip system.
	band := color.RGBA{10, 7, 22, 255}
	fillRect(screen, 0, 0, SCRW, setupViewTop, band)
	fillRect(screen, 0, setupViewBot, SCRW, SCRH-setupViewBot, band)
	// redraw the header over the band
	for i := 0; i < bands; i++ {
		t := float64(i) / float64(bands-1)
		fillRect(screen, 0, i*setupViewTop/bands, SCRW, setupViewTop/bands+1,
			color.RGBA{byte(lerp(22, 8, t)), byte(lerp(14, 6, t)), byte(lerp(40, 18, t)), 255})
	}
	drawTextCenteredShadow(screen, setupTitles[setupMode], SCRW/2, 46, 4, color.RGBA{250, 240, 230, 255})
	fillRect(screen, SCRW/2-220, 118, 440, 4, acc)
	drawTextCentered(screen, "SINGLE PLAYER SETUP", SCRW/2, 130, 1.4, color.RGBA{170, 170, 190, 255})

	// ---- scrollbar ----
	if setupMaxScroll() > 0 {
		track := color.RGBA{30, 30, 44, 230}
		fillRoundRect(screen, setupBarX, setupViewTop+4, setupBarW, setupViewH()-8, 6, track)
		frac := float64(setupViewH()) / float64(setupContentH())
		thumbH := int(frac * float64(setupViewH()-8))
		if thumbH < 28 {
			thumbH = 28
		}
		maxOff := setupViewH() - 8 - thumbH
		thumbY := setupViewTop + 4
		if m := setupMaxScroll(); m > 0 {
			thumbY += int(float64(maxOff) * (setupScroll / float64(m)))
		}
		thumb := color.RGBA{acc.R, acc.G, acc.B, 220}
		if setupScrollDrag {
			thumb = color.RGBA{255, 255, 255, 240}
		}
		fillRoundRect(screen, setupBarX, thumbY, setupBarW, thumbH, 6, thumb)
		// little arrows so the bar reads as scrollable
		drawTextCentered(screen, "^", setupBarX+setupBarW/2, setupViewTop-14, 1.2, color.RGBA{150, 150, 170, 255})
		drawTextCentered(screen, "v", setupBarX+setupBarW/2, setupViewBot+2, 1.2, color.RGBA{150, 150, 170, 255})
	}

	// ---- fixed START button ----
	hover := hit(mx, my, setupStartX, setupStartY, setupStartW, setupStartH)
	bg := color.RGBA{24, 60, 46, 240}
	bd := acc
	if hover {
		bg = color.RGBA{36, 96, 70, 245}
		fillRoundRect(screen, setupStartX-4, setupStartY-4, setupStartW+8, setupStartH+8, 18, color.RGBA{acc.R, acc.G, acc.B, 60})
	}
	card(screen, setupStartX, setupStartY, setupStartW, setupStartH, 14, bg)
	strokeRoundRect(screen, setupStartX, setupStartY, setupStartW, setupStartH, 14, 2, bd)
	drawTextCenteredShadow(screen, "START  [ENTER]", setupStartX+setupStartW/2, setupStartY+17, 1.8, color.RGBA{240, 255, 245, 255})

	drawTextCentered(screen, "ESC = BACK   WHEEL / ARROWS = SCROLL", SCRW/2, 696, 1.3, color.RGBA{120, 120, 140, 255})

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
		fillRoundRect(screen, x-4, y-4, w+8, h+8, 16, color.RGBA{acc.R, acc.G, acc.B, 40})
	}
	fillRoundRect(screen, x, y, w, h, 10, bg)
	strokeRoundRect(screen, x, y, w, h, 10, 2, bd)
	drawTextCentered(screen, label, x+w/2, y+10, 2, color.RGBA{240, 240, 250, 255})
}
