package main

import (
	"fmt"
	"image/color"
	"math"
	"runtime"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

var (
	settingsOpen  = false
	settingsTab   = 0
	dragSlider    = -1
	rebindAction  = ""
	settingsDirty = false
)

const (
	tabGame = iota
	tabVideo
	tabFx
	tabControls
)

var tabNames = []string{"GAME", "VIDEO", "FX", "CONTROLS"}

type sliderDef struct {
	label string
	get   func() float64
	set   func(float64)
	lo    float64
	hi    float64
	disp  func(float64) string
}

type rowKind int

const (
	rowSlider rowKind = iota
	rowButtons
	rowKey
	rowHeader
)

type setRow struct {
	kind    rowKind
	label   string // optional row label (button rows)
	y       int
	slider  *sliderDef
	buttons []string
	getIdx  func() int
	setIdx  func(int)
	action  string
}

func fmtF2(v float64) string { return fmt.Sprintf("%.2f", v) }
func fmtF0(v float64) string { return fmt.Sprintf("%.0f", v) }

// ---- geometry constants (shared by Update input handling and Draw) ----

const (
	tabX0   = 100
	tabY    = 130
	tabW    = 200
	tabH    = 44
	tabStep = 220

	panelX = 100
	panelY = 190
	panelW = 1080
	panelH = 470

	rowH        = 50 // fixed row height: nothing can overlap
	contentTop  = panelY + 14
	contentBot  = panelY + panelH - 14
	visibleRows = (contentBot - contentTop) / rowH

	sliderX  = 470
	sliderW  = 340
	btnW     = 150
	btnH     = 36
	keyW     = 240
	keyH     = 36
	rowRight = 1140

	scrollBarW = 8
)

func gameRows() []setRow {
	return []setRow{
		{kind: rowSlider, slider: &sliderDef{
			label: "FIELD OF VIEW", lo: 60, hi: 130,
			get:  func() float64 { return settings.FOV },
			set:  func(v float64) { settings.FOV = v },
			disp: func(v float64) string { return fmt.Sprintf("%.0f deg", v) },
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "MOUSE SENSITIVITY", lo: 0.2, hi: 3.0,
			get:  func() float64 { return settings.Sensitivity },
			set:  func(v float64) { settings.Sensitivity = v },
			disp: fmtF2,
		}},
		{kind: rowHeader},
		{kind: rowSlider, slider: &sliderDef{
			label: "ZOOM FOV", lo: 15, hi: 90,
			get:  func() float64 { return settings.ZoomFOV },
			set:  func(v float64) { settings.ZoomFOV = v },
			disp: func(v float64) string { return fmt.Sprintf("%.0f deg", v) },
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "ZOOM SPEED", lo: 2, hi: 40,
			get:  func() float64 { return settings.ZoomSpeed },
			set:  func(v float64) { settings.ZoomSpeed = v },
			disp: func(v float64) string { return fmt.Sprintf("%.0f", v) },
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "ZOOM SENSITIVITY", lo: 0.1, hi: 1.5,
			get:  func() float64 { return settings.ZoomSens },
			set:  func(v float64) { settings.ZoomSens = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "MOVE FOV", lo: 0, hi: 20,
			get:  func() float64 { return settings.MoveFOV },
			set:  func(v float64) { settings.MoveFOV = v },
			disp: func(v float64) string { return fmt.Sprintf("+%.0f deg", v) },
		}},
		{kind: rowButtons, label: "CROSSHAIR", buttons: []string{"CROSS", "DOT", "CIRCLE", "CROSS+DOT"},
			getIdx: func() int { return settings.CrosshairStyle },
			setIdx: func(i int) { settings.CrosshairStyle = i }},
		{kind: rowSlider, slider: &sliderDef{
			label: "CROSSHAIR SIZE", lo: 2, hi: 24,
			get:  func() float64 { return float64(settings.CrosshairSize) },
			set:  func(v float64) { settings.CrosshairSize = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "CROSSHAIR GAP", lo: 0, hi: 16,
			get:  func() float64 { return float64(settings.CrosshairGap) },
			set:  func(v float64) { settings.CrosshairGap = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "CROSSHAIR THICK", lo: 1, hi: 5,
			get:  func() float64 { return float64(settings.CrosshairThick) },
			set:  func(v float64) { settings.CrosshairThick = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "CROSSHAIR RED", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.CrosshairColor[0]) },
			set:  func(v float64) { settings.CrosshairColor[0] = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "CROSSHAIR GREEN", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.CrosshairColor[1]) },
			set:  func(v float64) { settings.CrosshairColor[1] = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "CROSSHAIR BLUE", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.CrosshairColor[2]) },
			set:  func(v float64) { settings.CrosshairColor[2] = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowButtons, label: "CROSSHAIR EXPAND", buttons: []string{"OFF", "ON"},
			getIdx: func() int {
				if settings.CrosshairDynamic {
					return 1
				}
				return 0
			},
			setIdx: func(i int) { settings.CrosshairDynamic = i == 1 }},
		{kind: rowButtons, label: "GRENADE", buttons: []string{"FRAG", "STICKY", "MOLOTOV", "C4", "FLASH", "SMOKE"},
			getIdx: func() int { return settings.GrenadeType },
			setIdx: func(i int) { settings.GrenadeType = i }},
		{kind: rowSlider, slider: &sliderDef{
			label: "COLLAR RED", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.Collar[0]) },
			set:  func(v float64) { settings.Collar[0] = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "COLLAR GREEN", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.Collar[1]) },
			set:  func(v float64) { settings.Collar[1] = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "COLLAR BLUE", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.Collar[2]) },
			set:  func(v float64) { settings.Collar[2] = int(v + 0.5) },
			disp: fmtF0,
		}},
	}
}

func videoRows() []setRow {
	return []setRow{
		{kind: rowButtons, label: "RESOLUTION", buttons: resNames,
			getIdx: func() int {
				i := resIndex(settings.Resolution)
				if i < 0 {
					return 1
				}
				return i
			},
			setIdx: func(i int) { settings.Resolution = resNames[i]; applyResolution() }},
		{kind: rowButtons, label: "WINDOW", buttons: []string{"1280x720", "1920x1080"},
			getIdx: func() int {
				if settings.WindowSize == "1080" {
					return 1
				}
				return 0
			},
			setIdx: func(i int) {
				if i == 1 {
					settings.WindowSize = "1080"
				} else {
					settings.WindowSize = "720"
				}
			}},
		{kind: rowButtons, label: "FULLSCREEN", buttons: []string{"OFF", "ON"},
			getIdx: func() int {
				if settings.Fullscreen {
					return 1
				}
				return 0
			},
			setIdx: func(i int) { settings.Fullscreen = i == 1 }},
		{kind: rowButtons, label: "TEXTURES", buttons: []string{"SHARP", "BLURRY"},
			getIdx: func() int {
				if settings.SmoothTextures {
					return 1
				}
				return 0
			},
			setIdx: func(i int) { settings.SmoothTextures = i == 1 }},
		{kind: rowButtons, label: "POST-PROCESSING", buttons: []string{"CPU", "GPU"},
			getIdx: func() int {
				if settings.GPUPost {
					return 1
				}
				return 0
			},
			setIdx: func(i int) { settings.GPUPost = i == 1 }},
		{kind: rowButtons, label: "ANTI-ALIASING", buttons: []string{"OFF", "LOW", "HIGH"},
			getIdx: func() int { return settings.AA },
			setIdx: func(i int) { settings.AA = i }},
		{kind: rowButtons, label: "FPS COUNTER", buttons: []string{"OFF", "ON"},
			getIdx: func() int {
				if settings.ShowFPS {
					return 1
				}
				return 0
			},
			setIdx: func(i int) { settings.ShowFPS = i == 1 }},
		{kind: rowButtons, label: "PIXEL FILTER", buttons: []string{"SMOOTH", "CRISP"},
			getIdx: func() int {
				if settings.CrispPixels {
					return 1
				}
				return 0
			},
			setIdx: func(i int) { settings.CrispPixels = i == 1 }},
		{kind: rowSlider, slider: &sliderDef{
			label: "SHARPNESS", lo: 0.0, hi: 1.0,
			get:  func() float64 { return settings.Sharpness },
			set:  func(v float64) { settings.Sharpness = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "BRIGHTNESS", lo: 0.5, hi: 1.5,
			get:  func() float64 { return settings.Brightness },
			set:  func(v float64) { settings.Brightness = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "CONTRAST", lo: 0.5, hi: 1.5,
			get:  func() float64 { return settings.Contrast },
			set:  func(v float64) { settings.Contrast = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "SATURATION", lo: 0.0, hi: 2.0,
			get:  func() float64 { return settings.Saturation },
			set:  func(v float64) { settings.Saturation = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "BLOOM", lo: 0.0, hi: 1.0,
			get:  func() float64 { return settings.Bloom },
			set:  func(v float64) { settings.Bloom = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "VIGNETTE", lo: 0.0, hi: 1.0,
			get:  func() float64 { return settings.Vignette },
			set:  func(v float64) { settings.Vignette = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "SCANLINES", lo: 0.0, hi: 1.0,
			get:  func() float64 { return settings.Scanlines },
			set:  func(v float64) { settings.Scanlines = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "SCREEN SHAKE", lo: 0.0, hi: 2.0,
			get:  func() float64 { return settings.ShakeScale },
			set:  func(v float64) { settings.ShakeScale = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "FISHEYE", lo: 0.0, hi: 1.0,
			get:  func() float64 { return settings.Fisheye },
			set:  func(v float64) { settings.Fisheye = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "RENDER THREADS", lo: 0, hi: 16,
			get: func() float64 { return float64(settings.Threads) },
			set: func(v float64) { settings.Threads = int(v + 0.5) },
			disp: func(v float64) string {
				n := int(v + 0.5)
				if n == 0 {
					// show the effective worker count (clamped to 1..16)
					w := runtime.GOMAXPROCS(0)
					if w > 16 {
						w = 16
					}
					return fmt.Sprintf("AUTO (%d)", w)
				}
				return fmt.Sprintf("%d", n)
			},
		}},
	}
}

func fxRows() []setRow {
	return []setRow{
		{kind: rowButtons, label: "NAME TAGS", buttons: []string{"OFF", "ON"},
			getIdx: func() int {
				if settings.Nametags {
					return 1
				}
				return 0
			},
			setIdx: func(i int) { settings.Nametags = i == 1 }},
		{kind: rowButtons, label: "ENEMY DEATH BURST", buttons: []string{"OFF", "ON"},
			getIdx: func() int {
				if settings.DeathColorOn {
					return 1
				}
				return 0
			},
			setIdx: func(i int) { settings.DeathColorOn = i == 1 }},
		{kind: rowSlider, slider: &sliderDef{
			label: "DEATH RED", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.DeathColor[0]) },
			set:  func(v float64) { settings.DeathColor[0] = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "DEATH GREEN", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.DeathColor[1]) },
			set:  func(v float64) { settings.DeathColor[1] = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "DEATH BLUE", lo: 0, hi: 255,
			get:  func() float64 { return float64(settings.DeathColor[2]) },
			set:  func(v float64) { settings.DeathColor[2] = int(v + 0.5) },
			disp: fmtF0,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "DEATH STRENGTH", lo: 0.1, hi: 1.5,
			get:  func() float64 { return settings.DeathColorStrength },
			set:  func(v float64) { settings.DeathColorStrength = v },
			disp: fmtF2,
		}},
	}
}

func controlRows() []setRow {
	rows := make([]setRow, 0, len(controlActions))
	for _, a := range controlActions {
		rows = append(rows, setRow{kind: rowKey, action: a})
	}
	return rows
}

func settingsRows() []setRow {
	switch settingsTab {
	case tabVideo:
		return videoRows()
	case tabFx:
		return fxRows()
	case tabControls:
		return controlRows()
	}
	return gameRows()
}

// btnWidth returns the width of a row of n buttons so they fit the panel.
func btnWidth(n int) int {
	const gap = 10
	w := (rowRight - sliderX - (n-1)*gap) / n
	if w > btnW {
		w = btnW
	}
	return w
}

// scroll state for the settings list (in rows)
var (
	settingsScrollRow int
	settingsResetArm  float64 // >0: "click again to confirm reset"
)

func maxScrollRow() int {
	n := len(settingsRows())
	m := n - visibleRows
	if m < 0 {
		m = 0
	}
	return m
}

func clampScroll() {
	if settingsScrollRow < 0 {
		settingsScrollRow = 0
	}
	if m := maxScrollRow(); settingsScrollRow > m {
		settingsScrollRow = m
	}
}

// rowY returns the screen y of row i (after scrolling).
func rowY(i int) int {
	return contentTop + (i-settingsScrollRow)*rowH
}

// rowVisible reports whether row i is fully inside the panel viewport.
func rowVisible(i int) bool {
	y := rowY(i)
	return y >= contentTop && y+rowH <= contentBot
}

func hit(mx, my, x, y, w, h int) bool {
	return mx >= x && mx < x+w && my >= y && my < y+h
}

// ---------- input (called from Update) ----------

func updateSettingsInput() {
	if settingsResetArm > 0 {
		settingsResetArm -= 1.0 / 60.0
	}
	// key rebinding captures the next key press
	if rebindAction != "" {
		for _, k := range inpututil.AppendJustPressedKeys(nil) {
			if k == ebiten.KeyEscape {
				rebindAction = ""
				return
			}
			if name, ok := keyCodeToName[k]; ok {
				settings.Controls[rebindAction] = name
				rebindAction = ""
				settingsDirty = true
				return
			}
		}
		return
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		settingsOpen = false
		dragSlider = -1
		saveSettings()
		settingsDirty = false
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		settingsTab = (settingsTab + 1) % len(tabNames)
		dragSlider = -1
	}
	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		settingsTab = tabGame
		dragSlider = -1
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		settingsTab = tabVideo
		dragSlider = -1
	}
	if inpututil.IsKeyJustPressed(ebiten.Key3) {
		settingsTab = tabFx
		dragSlider = -1
	}
	if inpututil.IsKeyJustPressed(ebiten.Key4) {
		settingsTab = tabControls
		dragSlider = -1
	}

	handleSettingsMouse()
}

func handleSettingsMouse() {
	mx, my := ebiten.CursorPosition()
	leftDown := ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	justClicked := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft)

	// mouse wheel / arrow keys scroll the list
	if _, wy := ebiten.Wheel(); wy != 0 {
		settingsScrollRow -= int(wy)
		clampScroll()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyDown) || inpututil.IsKeyJustPressed(ebiten.KeyPageDown) {
		settingsScrollRow++
		clampScroll()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyUp) || inpututil.IsKeyJustPressed(ebiten.KeyPageUp) {
		settingsScrollRow--
		clampScroll()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyHome) {
		settingsScrollRow = 0
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnd) {
		settingsScrollRow = maxScrollRow()
	}

	if justClicked {
		// tabs
		for i := range tabNames {
			tx := tabX0 + i*tabStep
			if hit(mx, my, tx, tabY, tabW, tabH) {
				if settingsTab != i {
					settingsTab = i
					settingsScrollRow = 0
					dragSlider = -1
				}
				return
			}
		}
		// reset defaults (click twice to confirm)
		if hit(mx, my, resetBtnX, tabY, resetBtnW, tabH) {
			if settingsResetArm > 0 {
				settings = defaultSettings()
				settingsResetArm = 0
				settingsDirty = true
				saveSettings()
				applyDisplaySettings()
			} else {
				settingsResetArm = 3.0
			}
			return
		}
	}

	rows := settingsRows()
	for i := range rows {
		if !rowVisible(i) {
			continue
		}
		r := &rows[i]
		y := rowY(i)
		switch r.kind {
		case rowSlider:
			s := r.slider
			trackY := y + 18
			if justClicked && hit(mx, my, sliderX-12, trackY-10, sliderW+24, 34) {
				dragSlider = i
			}
			if dragSlider == i {
				if leftDown {
					f := float64(mx-sliderX) / float64(sliderW)
					f = clamp(f, 0, 1)
					s.set(s.lo + f*(s.hi-s.lo))
					settingsDirty = true
				} else {
					dragSlider = -1
				}
			}
		case rowButtons:
			if justClicked {
				bw := btnWidth(len(r.buttons))
				for j := range r.buttons {
					bx := sliderX + j*(bw+10)
					if hit(mx, my, bx, y+7, bw, btnH) {
						r.setIdx(j)
						settingsDirty = true
						applyDisplaySettings()
					}
				}
			}
		case rowKey:
			if justClicked && hit(mx, my, sliderX, y+7, keyW, keyH) {
				rebindAction = r.action
			}
		}
	}
}

// reset button geometry (top-right of the tab row)
const (
	resetBtnW = 180
	resetBtnX = tabX0 + 4*tabStep + 20
)

// ---------- drawing (called from Draw) ----------

func drawSettings(screen *ebiten.Image) {
	initUI()
	fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{8, 7, 16, 246})

	drawTextShadow(screen, "SETTINGS", 100, 40, 4, color.RGBA{250, 240, 230, 255})
	drawText(screen, "ESC TO CLOSE  ·  CHANGES SAVE AUTOMATICALLY", 100, 100, 1.3, color.RGBA{140, 140, 160, 255})

	mx, my := ebiten.CursorPosition()

	// tabs
	for i, name := range tabNames {
		tx := tabX0 + i*tabStep
		active := i == settingsTab
		hover := hit(mx, my, tx, tabY, tabW, tabH)
		bg := color.RGBA{16, 16, 28, 230}
		bd := color.RGBA{70, 70, 96, 255}
		tc := color.RGBA{150, 150, 170, 255}
		if active {
			bg = color.RGBA{40, 34, 60, 240}
			bd = colAccent
			tc = color.RGBA{255, 235, 220, 255}
		} else if hover {
			bg = color.RGBA{26, 26, 42, 240}
			bd = color.RGBA{130, 130, 170, 255}
			tc = color.RGBA{220, 220, 235, 255}
		}
		if active {
			fillRoundRect(screen, tx-4, tabY-4, tabW+8, tabH+8, 14, color.RGBA{colAccent.R, colAccent.G, colAccent.B, 36})
		}
		fillRoundRect(screen, tx, tabY, tabW, tabH, 10, bg)
		strokeRoundRect(screen, tx, tabY, tabW, tabH, 10, 2, bd)
		drawTextCentered(screen, name, tx+tabW/2, tabY+14, 1.8, tc)
	}
	// reset defaults (click twice to confirm)
	{
		armed := settingsResetArm > 0
		hover := hit(mx, my, resetBtnX, tabY, resetBtnW, tabH)
		bg := color.RGBA{24, 16, 20, 230}
		bd := color.RGBA{120, 70, 80, 255}
		tc := color.RGBA{220, 170, 170, 255}
		if armed {
			bg = color.RGBA{70, 22, 22, 245}
			bd = colWarn
			tc = color.RGBA{255, 230, 220, 255}
		} else if hover {
			bg = color.RGBA{44, 22, 26, 240}
			bd = color.RGBA{200, 110, 110, 255}
			tc = color.RGBA{255, 220, 220, 255}
		}
		fillRoundRect(screen, resetBtnX, tabY, resetBtnW, tabH, 10, bg)
		strokeRoundRect(screen, resetBtnX, tabY, resetBtnW, tabH, 10, 2, bd)
		label := "RESET DEFAULTS"
		if armed {
			label = "CLICK AGAIN!"
		}
		drawTextCentered(screen, label, resetBtnX+resetBtnW/2, tabY+14, 1.4, tc)
	}

	// panel
	card(screen, panelX, panelY, panelW, panelH, 16, color.RGBA{14, 14, 24, 235})
	strokeRoundRect(screen, panelX, panelY, panelW, panelH, 16, 2, color.RGBA{70, 70, 96, 255})

	rows := settingsRows()
	clampScroll()
	for i := range rows {
		if !rowVisible(i) {
			continue
		}
		r := &rows[i]
		y := rowY(i)
		fillRect(screen, panelX+16, y+rowH-1, panelW-32-scrollBarW, 1, color.RGBA{26, 26, 40, 255})
		switch r.kind {
		case rowHeader:
			fillRect(screen, panelX+20, y+rowH/2, panelW-40, 1, color.RGBA{70, 70, 96, 255})
		case rowSlider:
			s := r.slider
			drawText(screen, s.label, panelX+30, y+12, 1.6, color.RGBA{220, 220, 235, 255})
			frac := clamp((s.get()-s.lo)/(s.hi-s.lo), 0, 1)
			trackH := 14
			ty := y + 18
			fillRoundRect(screen, sliderX, ty, sliderW, trackH, 7, color.RGBA{30, 30, 44, 240})
			fillRoundRect(screen, sliderX, ty, int(float64(sliderW)*frac), trackH, 7, color.RGBA{255, 120, 60, 220})
			bd := color.RGBA{90, 90, 120, 255}
			if dragSlider == i {
				bd = colAccent
			}
			strokeRoundRect(screen, sliderX, ty, sliderW, trackH, 7, 1, bd)
			kx := sliderX + int(float64(sliderW)*frac)
			fillRoundRect(screen, kx-4, ty-5, 8, trackH+10, 4, color.RGBA{250, 240, 230, 255})
			drawText(screen, s.disp(s.get()), sliderX+sliderW+16, y+12, 1.5, color.RGBA{170, 220, 255, 255})
			// collar swatch on the last collar row
			if settingsTab == tabGame && s.label == "COLLAR BLUE" {
				c := settings.Collar
				sx := sliderX + sliderW + 130
				fillRect(screen, sx, y+9, 64, 26, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
				strokeRect(screen, sx, y+9, 64, 26, 2, color.RGBA{240, 240, 250, 255})
			}
		case rowButtons:
			btnLabel := r.label
			if btnLabel == "" {
				btnLabel = "OPTION"
			}
			drawText(screen, btnLabel, panelX+30, y+12, 1.6, color.RGBA{220, 220, 235, 255})
			cur := r.getIdx()
			bw := btnWidth(len(r.buttons))
			for j, b := range r.buttons {
				bx := sliderX + j*(bw+10)
				by := y + 7
				active := j == cur
				hover := hit(mx, my, bx, by, bw, btnH)
				bg := color.RGBA{22, 22, 36, 240}
				bd := color.RGBA{70, 70, 96, 255}
				tc := color.RGBA{170, 170, 190, 255}
				if active {
					bg = color.RGBA{60, 36, 24, 240}
					bd = colAccent
					tc = color.RGBA{255, 235, 220, 255}
				} else if hover {
					bd = color.RGBA{130, 130, 170, 255}
					tc = color.RGBA{220, 220, 235, 255}
				}
				fillRoundRect(screen, bx, by, bw, btnH, 8, bg)
				strokeRoundRect(screen, bx, by, bw, btnH, 8, 2, bd)
				if settingsTab == tabVideo && len(r.buttons) > 2 {
					w, h := resDims(b)
					drawTextCentered(screen, b, bx+bw/2, by+4, 1.2, tc)
					drawTextCentered(screen, fmt.Sprintf("%dx%d", w, h), bx+bw/2, by+20, 0.9, color.RGBA{130, 130, 150, 255})
				} else {
					drawTextCentered(screen, b, bx+bw/2, by+10, 1.4, tc)
				}
			}
		case rowKey:
			drawText(screen, controlLabel(r.action), panelX+30, y+12, 1.6, color.RGBA{220, 220, 235, 255})
			kx := sliderX
			ky := y + 7
			hover := hit(mx, my, kx, ky, keyW, keyH)
			waiting := rebindAction == r.action
			bg := color.RGBA{22, 22, 36, 240}
			bd := color.RGBA{70, 70, 96, 255}
			tc := color.RGBA{230, 230, 245, 255}
			txt := settings.Controls[r.action]
			if waiting {
				bg = color.RGBA{50, 40, 16, 240}
				bd = color.RGBA{255, 200, 80, 255}
				txt = "PRESS A KEY..."
			} else if hover {
				bd = color.RGBA{130, 130, 170, 255}
			}
			fillRoundRect(screen, kx, ky, keyW, keyH, 8, bg)
			strokeRoundRect(screen, kx, ky, keyW, keyH, 8, 2, bd)
			drawTextCentered(screen, txt, kx+keyW/2, ky+8, 1.6, tc)
		}
	}

	// scrollbar
	if ms := maxScrollRow(); ms > 0 {
		trackX := panelX + panelW - 6 - scrollBarW
		trackY := contentTop
		trackH := contentBot - contentTop
		fillRect(screen, trackX, trackY, scrollBarW, trackH, color.RGBA{24, 24, 36, 255})
		frac := float64(visibleRows) / float64(len(rows))
		thumbH := int(float64(trackH) * frac)
		if thumbH < 24 {
			thumbH = 24
		}
		pos := float64(settingsScrollRow) / float64(ms)
		thumbY := trackY + int(float64(trackH-thumbH)*pos)
		fillRect(screen, trackX, thumbY, scrollBarW, thumbH, color.RGBA{120, 120, 160, 255})
		drawText(screen, "SCROLL: WHEEL / ARROWS", panelX+30, panelY+panelH+8, 1.1, color.RGBA{110, 110, 130, 255})
	}

	drawTextCentered(screen, "SETTINGS ARE STORED IN settings.json", SCRW/2, 688, 1.3, color.RGBA{110, 110, 130, 255})

	flushRects()
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(clamp(settings.Vignette, 0, 1)))
	screen.DrawImage(vignette, op)
	_ = math.Pi
}
