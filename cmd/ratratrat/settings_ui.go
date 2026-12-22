package main

import (
	"fmt"
	"image/color"
	"math"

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
	tabControls
)

var tabNames = []string{"GAME", "VIDEO", "CONTROLS"}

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
	y       int
	slider  *sliderDef
	buttons []string
	getIdx  func() int
	setIdx  func(int)
	action  string
}

func fmtF2(v float64) string { return fmt.Sprintf("%.2f", v) }
func fmtF0(v float64) string { return fmt.Sprintf("%.0f", v) }

func gameRows() []setRow {
	rows := []setRow{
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
	for i := range rows {
		if rows[i].kind == rowHeader {
			rows[i].y = 0
		}
	}
	return rows
}

func videoRows() []setRow {
	return []setRow{
		{kind: rowButtons, buttons: resNames,
			getIdx: func() int { return resIndex(settings.Resolution) },
			setIdx: func(i int) { settings.Resolution = resNames[i]; applyResolution() }},
		{kind: rowSlider, slider: &sliderDef{
			label: "BRIGHTNESS", lo: 0.5, hi: 1.5,
			get: func() float64 { return settings.Brightness },
			set: func(v float64) { settings.Brightness = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "CONTRAST", lo: 0.5, hi: 1.5,
			get: func() float64 { return settings.Contrast },
			set: func(v float64) { settings.Contrast = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "SATURATION", lo: 0.0, hi: 2.0,
			get: func() float64 { return settings.Saturation },
			set: func(v float64) { settings.Saturation = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "BLOOM", lo: 0.0, hi: 1.0,
			get: func() float64 { return settings.Bloom },
			set: func(v float64) { settings.Bloom = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "VIGNETTE", lo: 0.0, hi: 1.0,
			get: func() float64 { return settings.Vignette },
			set: func(v float64) { settings.Vignette = v },
			disp: fmtF2,
		}},
		{kind: rowSlider, slider: &sliderDef{
			label: "SCANLINES", lo: 0.0, hi: 1.0,
			get: func() float64 { return settings.Scanlines },
			set: func(v float64) { settings.Scanlines = v },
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

const (
	rowStartY = 200
	rowStep   = 54
	sliderX   = 470
	sliderW   = 480
)

func settingsRows() []setRow {
	switch settingsTab {
	case tabVideo:
		return videoRows()
	case tabControls:
		return controlRows()
	}
	return gameRows()
}

func drawSettings(screen *ebiten.Image) {
	initUI()
	// backdrop
	fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{8, 7, 16, 246})

	// title
	drawTextShadow(screen, "SETTINGS", 100, 40, 4, color.RGBA{250, 240, 230, 255})
	drawText(screen, "ESC / S TO CLOSE  ·  CHANGES SAVE AUTOMATICALLY", 100, 100, 1.3, color.RGBA{140, 140, 160, 255})

	// tabs
	mx, my := ebiten.CursorPosition()
	for i, name := range tabNames {
		tx := 100 + i*220
		ty := 130
		active := i == settingsTab
		hover := mx >= tx && mx < tx+200 && my >= ty && my < ty+44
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
		fillRect(screen, tx, ty, 200, 44, bg)
		strokeRect(screen, tx, ty, 200, 44, 2, bd)
		drawTextCentered(screen, name, tx+100, ty+14, 1.8, tc)
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && hover {
			settingsTab = i
			dragSlider = -1
			rebindAction = ""
		}
	}

	// panel
	fillRect(screen, 100, 190, 1080, 470, color.RGBA{14, 14, 24, 235})
	strokeRect(screen, 100, 190, 1080, 470, 2, color.RGBA{70, 70, 96, 255})

	rows := settingsRows()
	for i := range rows {
		r := &rows[i]
		y := rowStartY + i*rowStep
		r.y = y
		switch r.kind {
		case rowHeader:
			fillRect(screen, 130, y+10, 1020, 1, color.RGBA{70, 70, 96, 255})
		case rowSlider:
			s := r.slider
			drawText(screen, s.label, 130, y+6, 1.6, color.RGBA{220, 220, 235, 255})
			frac := (s.get() - s.lo) / (s.hi - s.lo)
			frac = clamp(frac, 0, 1)
			// slider track
			trackH := 14
			ty := y + 8
			fillRect(screen, sliderX, ty, sliderW, trackH, color.RGBA{30, 30, 44, 240})
			fillRect(screen, sliderX, ty, int(float64(sliderW)*frac), trackH, color.RGBA{255, 120, 60, 220})
			strokeRect(screen, sliderX, ty, sliderW, trackH, 1, color.RGBA{90, 90, 120, 255})
			// knob
			kx := sliderX + int(float64(sliderW)*frac)
			fillRect(screen, kx-3, ty-4, 6, trackH+8, color.RGBA{250, 240, 230, 255})
			drawText(screen, s.disp(s.get()), sliderX+sliderW+16, y+6, 1.5, color.RGBA{170, 220, 255, 255})

			// mouse interaction
			if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
				if dragSlider == i || (dragSlider == -1 && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) &&
					mx >= sliderX-10 && mx <= sliderX+sliderW+10 && my >= ty-10 && my <= ty+trackH+10) {
					dragSlider = i
					f := float64(mx-sliderX) / float64(sliderW)
					f = clamp(f, 0, 1)
					s.set(s.lo + f*(s.hi-s.lo))
					settingsDirty = true
				}
			} else if dragSlider == i {
				dragSlider = -1
			}
		case rowButtons:
			label := "RESOLUTION"
			drawText(screen, label, 130, y+6, 1.6, color.RGBA{220, 220, 235, 255})
			cur := r.getIdx()
			bw := 150
			for j, b := range r.buttons {
				bx := sliderX + j*(bw+10)
				by := y - 4
				active := j == cur
				hover := mx >= bx && mx < bx+bw && my >= by && my < by+36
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
				fillRect(screen, bx, by, bw, 36, bg)
				strokeRect(screen, bx, by, bw, 36, 2, bd)
				w, h := resDims(b)
				drawTextCentered(screen, b, bx+bw/2, by+4, 1.4, tc)
				drawTextCentered(screen, fmt.Sprintf("%dx%d", w, h), bx+bw/2, by+20, 1.0, color.RGBA{130, 130, 150, 255})
				if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && hover {
					r.setIdx(j)
					settingsDirty = true
				}
			}
		case rowKey:
			drawText(screen, controlLabel(r.action), 130, y+6, 1.6, color.RGBA{220, 220, 235, 255})
			kx := sliderX
			kw := 240
			ky := y - 4
			hover := mx >= kx && mx < kx+kw && my >= ky && my < ky+36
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
			fillRect(screen, kx, ky, kw, 36, bg)
			strokeRect(screen, kx, ky, kw, 36, 2, bd)
			drawTextCentered(screen, txt, kx+kw/2, ky+8, 1.6, tc)
			if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && hover && !waiting {
				rebindAction = r.action
			}
			// capture the next key press
			if waiting {
				keys := inpututil.AppendJustPressedKeys(nil)
				for _, k := range keys {
					if k == ebiten.KeyEscape {
						rebindAction = ""
						continue
					}
					if name, ok := keyCodeToName[k]; ok {
						settings.Controls[r.action] = name
						rebindAction = ""
						settingsDirty = true
					}
				}
			}
		}
	}

	// GAME tab extras: collar preview swatch
	if settingsTab == tabGame {
		px, py := 1010, 330
		fillRect(screen, px, py, 150, 150, color.RGBA{20, 20, 32, 240})
		strokeRect(screen, px, py, 150, 150, 2, color.RGBA{90, 90, 120, 255})
		drawTextCentered(screen, "COLLAR", px+75, py+10, 1.4, color.RGBA{150, 150, 170, 255})
		c := settings.Collar
		fillRect(screen, px+25, py+45, 100, 60, color.RGBA{uint8(c[0]), uint8(c[1]), uint8(c[2]), 255})
		strokeRect(screen, px+25, py+45, 100, 60, 2, color.RGBA{240, 240, 250, 255})
		drawTextCentered(screen, "USED ON YOUR RAT", px+75, py+120, 1.0, color.RGBA{120, 120, 140, 255})
		drawTextCentered(screen, "IN CTF / WAVES SKIN IS TEAM", px+75, py+134, 0.9, color.RGBA{110, 110, 130, 255})
	}

	// footer
	drawTextCentered(screen, "SETTINGS ARE STORED IN settings.json", SCRW/2, 680, 1.3, color.RGBA{110, 110, 130, 255})

	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(clamp(settings.Vignette, 0, 1)))
	screen.DrawImage(vignette, op)
	_ = math.Pi
}

// updateSettingsInput handles closing and tab switching keys.
func updateSettingsInput() {
	if rebindAction != "" {
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		settingsOpen = false
		if settingsDirty {
			saveSettings()
			settingsDirty = false
		}
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyTab) {
		settingsTab = (settingsTab + 1) % 3
		dragSlider = -1
	}
	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		settingsTab = tabGame
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		settingsTab = tabVideo
	}
	if inpututil.IsKeyJustPressed(ebiten.Key3) {
		settingsTab = tabControls
	}
}
