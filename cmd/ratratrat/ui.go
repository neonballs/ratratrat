package main

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

// ---------- low-level drawing helpers ----------

var (
	pxImg     *ebiten.Image
	vignette  *ebiten.Image
	scanlines *ebiten.Image
	uiTime    float64
	textCache = map[string]*ebiten.Image{}
	uiInited  bool
)

func initUI() {
	if uiInited {
		return
	}
	uiInited = true
	pxImg = ebiten.NewImage(1, 1)
	pxImg.Fill(color.White)

	// vignette: darken edges
	vignette = ebiten.NewImage(SCRW, SCRH)
	vp := make([]byte, SCRW*SCRH*4)
	cx, cy := float64(SCRW)/2, float64(SCRH)/2
	maxd := math.Hypot(cx, cy)
	for y := 0; y < SCRH; y++ {
		for x := 0; x < SCRW; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / maxd
			t := (d - 0.55) / 0.45
			if t < 0 {
				t = 0
			}
			if t > 1 {
				t = 1
			}
			a := byte(t * t * 170)
			i := (y*SCRW + x) * 4
			vp[i], vp[i+1], vp[i+2], vp[i+3] = 0, 0, 0, a
		}
	}
	vignette.WritePixels(vp)

	// scanlines
	scanlines = ebiten.NewImage(SCRW, SCRH)
	sp := make([]byte, SCRW*SCRH*4)
	for y := 0; y < SCRH; y++ {
		if y%3 == 0 {
			for x := 0; x < SCRW; x++ {
				i := (y*SCRW + x) * 4
				sp[i+3] = 26
			}
		}
	}
	scanlines.WritePixels(sp)
}

// ---- rect batching ----
//
// Every fillRect used to be its own DrawImage call. The HUD and the
// viewmodel (trapezoids drawn scanline by scanline) issue hundreds of rects
// per frame, so instead they are accumulated into one vertex buffer and
// flushed as a single DrawTriangles call.
var (
	rectVerts  []ebiten.Vertex
	rectIdx    []uint16
	rectBatchD *ebiten.Image
)

// flushRects draws any queued rects to their destination image.
func flushRects() {
	if len(rectIdx) == 0 {
		return
	}
	dst := rectBatchD
	rectBatchD = nil
	if dst != nil {
		op := &ebiten.DrawTrianglesOptions{}
		op.Filter = ebiten.FilterNearest
		dst.DrawTriangles(rectVerts, rectIdx, pxImg, op)
	}
	rectVerts = rectVerts[:0]
	rectIdx = rectIdx[:0]
}

// fillRect queues a solid-colour rectangle (flushed by flushRects, which is
// also called automatically before any text or image draw).
func fillRect(dst *ebiten.Image, x, y, w, h int, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	if rectBatchD != nil && rectBatchD != dst {
		flushRects()
	}
	rectBatchD = dst
	// batch too large for uint16 indices? flush first
	if len(rectIdx) > 60000 {
		flushRects()
		rectBatchD = dst
	}
	r := float32(c.R) / 255
	g := float32(c.G) / 255
	b := float32(c.B) / 255
	a := float32(c.A) / 255
	x0, y0 := float32(x), float32(y)
	x1, y1 := float32(x+w), float32(y+h)
	base := uint16(len(rectVerts))
	rectVerts = append(rectVerts,
		ebiten.Vertex{DstX: x0, DstY: y0, ColorR: r, ColorG: g, ColorB: b, ColorA: a},
		ebiten.Vertex{DstX: x1, DstY: y0, ColorR: r, ColorG: g, ColorB: b, ColorA: a},
		ebiten.Vertex{DstX: x1, DstY: y1, ColorR: r, ColorG: g, ColorB: b, ColorA: a},
		ebiten.Vertex{DstX: x0, DstY: y1, ColorR: r, ColorG: g, ColorB: b, ColorA: a},
	)
	rectIdx = append(rectIdx, base, base+1, base+2, base, base+2, base+3)
}

func strokeRect(dst *ebiten.Image, x, y, w, h, t int, c color.RGBA) {
	fillRect(dst, x, y, w, t, c)
	fillRect(dst, x, y+h-t, w, t, c)
	fillRect(dst, x, y, t, h, c)
	fillRect(dst, x+w-t, y, t, h, c)
}

func textImg(s string) *ebiten.Image {
	if im, ok := textCache[s]; ok {
		return im
	}
	w := 6 * len(s)
	if w < 1 {
		w = 1
	}
	im := ebiten.NewImage(w, 16)
	ebitenutil.DebugPrintAt(im, s, 0, 0)
	textCache[s] = im
	return im
}

func textW(s string, scale float64) int { return int(float64(6*len(s)) * scale) }

func drawText(dst *ebiten.Image, s string, x, y int, scale float64, c color.RGBA) {
	if s == "" {
		return
	}
	flushRects()
	im := textImg(s)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.Scale(float32(c.R)/255, float32(c.G)/255, float32(c.B)/255, float32(c.A)/255)
	dst.DrawImage(im, op)
}

func drawTextCentered(dst *ebiten.Image, s string, cx, y int, scale float64, c color.RGBA) {
	drawText(dst, s, cx-textW(s, scale)/2, y, scale, c)
}

func drawTextShadow(dst *ebiten.Image, s string, x, y int, scale float64, c color.RGBA) {
	drawText(dst, s, x+int(scale), y+int(scale), scale, color.RGBA{0, 0, 0, 170})
	drawText(dst, s, x, y, scale, c)
}

func drawTextCenteredShadow(dst *ebiten.Image, s string, cx, y int, scale float64, c color.RGBA) {
	drawTextCentered(dst, s, cx+int(scale), y+int(scale), scale, color.RGBA{0, 0, 0, 170})
	drawTextCentered(dst, s, cx, y, scale, c)
}

// ---------- HUD ----------

var (
	colText   = color.RGBA{236, 236, 246, 255}
	colDim    = color.RGBA{150, 150, 170, 255}
	colAccent = color.RGBA{255, 120, 60, 255}
	colPanel  = color.RGBA{10, 10, 18, 190}
	colGood   = color.RGBA{110, 235, 130, 255}
	colWarn   = color.RGBA{245, 90, 70, 255}
	colCyan   = color.RGBA{110, 200, 255, 255}
	colRed    = color.RGBA{255, 90, 90, 255}
	colBlue   = color.RGBA{110, 150, 255, 255}
)

func modeAccent(m int) color.RGBA {
	switch m {
	case MODE_CTF:
		return color.RGBA{90, 140, 255, 255}
	case MODE_WAVES:
		return color.RGBA{120, 230, 120, 255}
	case MODE_TDM:
		return color.RGBA{255, 200, 90, 255}
	}
	return color.RGBA{255, 120, 60, 255}
}

func modeName(m int) string {
	switch m {
	case MODE_CTF:
		return "CAPTURE THE FLAG"
	case MODE_WAVES:
		return "WAVES"
	case MODE_TDM:
		return "TEAM DEATHMATCH"
	}
	return "DEATHMATCH"
}

func bar(dst *ebiten.Image, x, y, w, h int, frac float64, fg color.RGBA) {
	if frac < 0 {
		frac = 0
	}
	if frac > 1 {
		frac = 1
	}
	fillRect(dst, x, y, w, h, color.RGBA{30, 30, 44, 220})
	fillRect(dst, x, y, int(float64(w)*frac), h, fg)
	strokeRect(dst, x, y, w, h, 1, color.RGBA{70, 70, 96, 255})
}

func drawHUD(g *Game, screen *ebiten.Image) {
	p := g.Player
	if p == nil {
		// player actor is missing (server dropped us; waiting to rejoin)
		fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{8, 7, 16, 200})
		drawTextCentered(screen, "RECONNECTING...", SCRW/2, SCRH/2-20, 3, color.RGBA{250, 240, 230, 255})
		return
	}
	acc := modeAccent(g.Mode)
	// CTF: the HUD accent is your own team colour
	if (g.Mode == MODE_CTF || g.Mode == MODE_TDM) && p != nil {
		if p.Team == 1 {
			acc = colBlue
		} else {
			acc = colRed
		}
	}

	// panels slide out of the way while zoomed (smoothed by zoomAmount)
	z := clamp(zoomAmount, 0, 1)
	botOff := int(z * 130)
	topOff := int(z * 110)

	if settings.ShowFPS {
		// top-centre, clear of the scoreboard panel
		drawTextCenteredShadow(screen, fmt.Sprintf("%d FPS", int(ebiten.ActualFPS()+0.5)), SCRW/2, 6, 1.3, color.RGBA{200, 220, 255, 255})
	}

	// first-person viewmodel goes under the HUD panels
	drawViewModel(g, screen)
	// name tags above the other players
	drawNameTags(g, screen)

	// --- flash grenade: white screen flash ---
	if p.Blind > 0 {
		k := clamp(p.Blind/GREN_FLASH_BLIND, 0, 1)
		a := byte(clamp(k*1.5, 0, 1) * 235)
		fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{255, 255, 255, a})
	}

	// --- damage flash (red edge glow) ---
	if p.HurtFlash > 0 {
		a := byte(clamp(p.HurtFlash/0.25, 0, 1) * 110)
		fillRect(screen, 0, 0, SCRW, 60, color.RGBA{220, 40, 40, a})
		fillRect(screen, 0, SCRH-60, SCRW, 60, color.RGBA{220, 40, 40, a})
		fillRect(screen, 0, 0, 60, SCRH, color.RGBA{220, 40, 40, a})
		fillRect(screen, SCRW-60, 0, 60, SCRH, color.RGBA{220, 40, 40, a})
	}
	// low health pulse
	if p.Alive && p.Health <= 35 {
		pulse := 0.5 + 0.5*math.Sin(uiTime*6)
		a := byte(30 + 50*pulse)
		fillRect(screen, 0, 0, SCRW, 8, color.RGBA{220, 40, 40, a})
		fillRect(screen, 0, SCRH-8, SCRW, 8, color.RGBA{220, 40, 40, a})
	}

	// --- crosshair (screen space, fully customisable) ---
	cx, cy := SCRW/2, SCRH/2
	cc := settings.CrosshairColor
	chCol := color.RGBA{uint8(cc[0]), uint8(cc[1]), uint8(cc[2]), 235}
	gap := settings.CrosshairGap
	ln := settings.CrosshairSize
	th := settings.CrosshairThick
	style := settings.CrosshairStyle
	// kill confirm: the crosshair flares red and expands briefly
	if killFlash > 0 {
		k := clamp(killFlash/0.38, 0, 1)
		chCol = color.RGBA{255, 90, 70, byte(120 + 135*k)}
		if settings.CrosshairDynamic {
			gap += int(6 * k)
			ln += int(5 * k)
		}
	}
	drawCrosshairShape(screen, cx, cy, gap, ln, th, style, chCol)
	// instagib streak indicator: a ring of diamond pips around the crosshair
	// (one per banked free shot, up to 4). Full ring = maxed streak.
	if p.Weapon == W_RAIL {
		drawRailStreak(screen, cx, cy, p.RailFree, p.RailStreak)
	}
	// flash counter: how many enemies your last flash blinded
	if flashHits > 0 && flashHitsT > 0 {
		a := byte(clamp(flashHitsT/0.6, 0, 1) * 255)
		col := color.RGBA{210, 240, 255, a}
		if flashHits >= 3 {
			col = color.RGBA{255, 240, 150, a}
		}
		drawTextCenteredShadow(screen, "FLASHED x"+itoa(flashHits), cx, cy-54, 1.8, col)
	}
	// hit-combo counter in roman numerals (all hits: guns, melee, grenades)
	if hitCombo > 0 && hitComboT > 0 {
		a := byte(clamp(hitComboT/0.6, 0, 1) * 255)
		rn := romanNumeral(hitCombo)
		col := color.RGBA{255, 240, 180, a}
		if hitCombo >= 5 {
			col = color.RGBA{255, 170, 90, a}
		}
		drawTextShadow(screen, rn, cx+26, cy-26, 1.6, col)
	}
	// kill confirm text
	if killFlash > 0 {
		k := clamp(killFlash/0.38, 0, 1)
		col := color.RGBA{255, 110, 90, byte(clamp(k*2, 0, 1) * 255)}
		label := killLabel
		if label == "" {
			label = "KILL"
		}
		sc := 1.8
		if len(label) > 4 {
			sc = 2.2
		}
		drawTextCenteredShadow(screen, label, cx, cy+34-int(6*k), sc, col)
	}
	// hit marker
	if g.HitMark > 0 {
		a := byte(clamp(g.HitMark/0.16, 0, 1) * 255)
		hc := color.RGBA{255, 240, 120, a}
		for i := 0; i < 8; i++ {
			fillRect(screen, cx+6+i, cy+6+i, 2, 2, hc)
			fillRect(screen, cx-8-i, cy+6+i, 2, 2, hc)
			fillRect(screen, cx+6+i, cy-8-i, 2, 2, hc)
			fillRect(screen, cx-8-i, cy-8-i, 2, 2, hc)
		}
	}
	// cooldown ring around crosshair when instagib is reloading
	if p.Weapon == W_RAIL && p.Cool[W_RAIL] > 0 {
		frac := 1 - p.Cool[W_RAIL]/weapons[W_RAIL].CD
		seg := 24
		for i := 0; i < seg; i++ {
			if float64(i)/float64(seg) > frac {
				break
			}
			ang := -math.Pi/2 + 2*math.Pi*float64(i)/float64(seg)
			r := 22.0
			px := cx + int(r*math.Cos(ang))
			py := cy + int(r*math.Sin(ang))
			fillRect(screen, px-1, py-1, 3, 3, colCyan)
		}
	}

	// --- bottom-left: health ---
	bx, by := 20, SCRH-120+botOff
	fillRect(screen, bx, by, 300, 100, colPanel)
	strokeRect(screen, bx, by, 300, 100, 2, acc)
	drawText(screen, "HEALTH", bx+14, by+8, 1.5, colDim)
	hpCol := colGood
	if p.Health < 40 {
		hpCol = colWarn
	}
	drawTextShadow(screen, itoa(p.Health), bx+14, by+30, 3, hpCol)
	bar(screen, bx+100, by+46, 184, 18, float64(p.Health)/100.0, hpCol)

	// --- bottom-center: weapon ---
	wx, wy := SCRW/2-210, SCRH-120+botOff
	fillRect(screen, wx, wy, 420, 100, colPanel)
	strokeRect(screen, wx, wy, 420, 100, 2, acc)
	w := weapons[p.Weapon]
	drawText(screen, "WEAPON", wx+14, wy+8, 1.5, colDim)
	drawTextShadow(screen, w.Name, wx+14, wy+26, 2, colText)
	cdFrac := 1.0
	if p.Cool[p.Weapon] > 0 {
		cdFrac = 1 - p.Cool[p.Weapon]/w.CD
	}
	cdCol := colGood
	if cdFrac < 1 {
		cdCol = colWarn
	}
	bar(screen, wx+14, wy+84, 392, 8, cdFrac, cdCol)

	// weapon slots: 1 knife, then the rest of the loadout
	loadout := p.Loadout
	if len(loadout) == 0 {
		loadout = StandardLoadout
	}
	const slotW = 88
	const slotGap = 6
	for i, wid := range loadout {
		if i > 4 {
			break
		}
		sx := wx + 14 + i*(slotW+slotGap)
		sy := wy + 60
		fillRect(screen, sx, sy, slotW, 16, color.RGBA{26, 26, 38, 220})
		cc := colDim
		if wid == p.Weapon {
			cc = acc
			strokeRect(screen, sx, sy, slotW, 16, 1, acc)
		}
		drawText(screen, itoa(i+1), sx+6, sy+2, 1, cc)
		short := ""
		if wid >= 0 && wid < NUMW {
			short = weapons[wid].Short
		}
		drawText(screen, short, sx+22, sy+2, 1, cc)
	}
	// class label (class mode): right-aligned in the panel header
	if g.ClassMode && p.Class >= 0 && p.Class < len(Classes) {
		name := Classes[p.Class].Name
		tw := int(float64(6*len(name)) * 1.4)
		drawText(screen, name, wx+420-14-tw, wy+10, 1.4, acc)
	}

	// --- bottom-right: abilities ---
	dx, dy := SCRW-320, SCRH-120+botOff
	fillRect(screen, dx, dy, 300, 100, colPanel)
	strokeRect(screen, dx, dy, 300, 100, 2, acc)
	drawText(screen, "ABILITIES", dx+14, dy+6, 1.4, colDim)
	drawText(screen, "DASH", dx+14, dy+24, 1.3, colText)
	bar(screen, dx+104, dy+26, 180, 12, 1-clamp(p.DashCD/0.75, 0, 1), colCyan)
	drawText(screen, "ORB", dx+14, dy+48, 1.3, colText)
	bar(screen, dx+104, dy+50, 180, 12, 1-clamp(p.OrbCD/0.55, 0, 1), colAccent)
	if g.C4Locked(p) {
		// C4 planted: the detonator is the only thing that works
		blink := int(uiTime*6)%2 == 0
		c := colWarn
		if blink {
			c = color.RGBA{255, 240, 140, 255}
		}
		drawText(screen, "C4 ARMED", dx+14, dy+72, 1.3, c)
		key := strings.ToUpper(settings.Controls["grenade"])
		if key == "" {
			key = "G"
		}
		drawText(screen, "["+key+"] DETONATE", dx+104, dy+72, 1.3, colText)
	} else {
		gname := "FRAG"
		if p.GrenadeType >= 0 && p.GrenadeType < NUM_GREN {
			gname = GrenadeNames[p.GrenadeType]
		}
		ammo := p.GrenadeAmmo
		if ammo < 0 {
			ammo = 0
		}
		drawText(screen, gname, dx+14, dy+72, 1.3, colText)
		// ammo pips: one per charge, filled = available
		for i := 0; i < GRENADE_MAX; i++ {
			px := dx + 104 + i*18
			py := dy + 74
			col := color.RGBA{40, 40, 56, 255}
			if i < ammo {
				col = colGood
			}
			fillRect(screen, px, py, 14, 12, col)
			strokeRect(screen, px, py, 14, 12, 1, color.RGBA{90, 90, 120, 255})
		}
		// recharge progress toward the next charge
		if ammo < GRENADE_MAX {
			frac := clamp(p.GrenadeRegen/GRENADE_REGEN, 0, 1)
			bar(screen, dx+166, dy+74, 118, 12, frac, colCyan)
		} else {
			drawText(screen, "FULL", dx+166, dy+74, 1.2, colDim)
		}
	}

	// --- top-left: mode panel ---
	ty := 20 - topOff
	panelH := 84
	if g.Mode == MODE_CTF {
		panelH = 150
	} else if g.Mode == MODE_TDM {
		panelH = 128
	}
	fillRect(screen, 20, ty, 300, panelH, colPanel)
	strokeRect(screen, 20, ty, 300, panelH, 2, acc)
	drawText(screen, modeName(g.Mode), 34, ty+12, 1.5, acc)
	switch g.Mode {
	case MODE_DM:
		drawTextShadow(screen, "FRAGS "+itoa(p.Frags)+" / "+itoa(g.FragLim), 34, ty+40, 2, colText)
	case MODE_CTF:
		// which team am I on
		myCol := colRed
		myName := "RED"
		enemyName := "BLUE"
		if p.Team == 1 {
			myCol = colBlue
			myName = "BLUE"
			enemyName = "RED"
		}
		// team identity strip
		fillRect(screen, 20, ty, 300, 4, myCol)
		drawTextShadow(screen, "YOU ARE "+myName, 34, ty+26, 1.8, myCol)
		// score, your team first
		drawTextShadow(screen, "RED "+itoa(g.Scores[0]), 34, ty+54, 2, color.RGBA{255, 100, 100, 255})
		drawTextShadow(screen, "BLUE "+itoa(g.Scores[1]), 170, ty+54, 2, color.RGBA{110, 150, 255, 255})
		// flag status
		flagLine := func(i int, label string, y int) {
			f := g.Flags[i]
			state := "HOME"
			sc := colDim
			if f != nil {
				if f.Carrier != nil {
					if f.Carrier == p {
						state = "YOU HAVE IT"
						sc = colGood
					} else {
						state = "TAKEN"
						sc = colWarn
					}
				} else if !f.AtBase {
					state = "DROPPED"
					sc = colCyan
				}
			}
			drawText(screen, label, 34, y, 1.2, colText)
			drawText(screen, state, 150, y, 1.2, sc)
		}
		flagLine(0, "RED FLAG", ty+84)
		flagLine(1, "BLUE FLAG", ty+102)
		if p.Carrying == 2 {
			drawText(screen, "RUN IT TO THE RED BASE", 34, ty+126, 1, colGood)
		} else if p.Carrying == 1 {
			drawText(screen, "RUN IT TO THE BLUE BASE", 34, ty+126, 1, colGood)
		} else {
			drawText(screen, "GRAB "+enemyName+" FLAG", 34, ty+126, 1, colDim)
		}
	case MODE_TDM:
		myCol := colRed
		myName := "RED"
		if p.Team == 1 {
			myCol = colBlue
			myName = "BLUE"
		}
		fillRect(screen, 20, ty, 300, 4, myCol)
		drawTextShadow(screen, "YOU ARE "+myName, 34, ty+26, 1.8, myCol)
		// team scores with the frag limit
		drawTextShadow(screen, "RED "+itoa(g.Scores[0]), 34, ty+56, 2, color.RGBA{255, 100, 100, 255})
		drawTextShadow(screen, "BLUE "+itoa(g.Scores[1]), 170, ty+56, 2, color.RGBA{110, 150, 255, 255})
		drawText(screen, "FIRST TO "+itoa(g.FragLim), 34, ty+86, 1.2, colDim)
		drawText(screen, "YOUR FRAGS "+itoa(p.Frags), 34, ty+104, 1.2, colText)
	case MODE_WAVES:
		drawTextShadow(screen, "WAVE "+itoa(g.Wave)+"   KILLS "+itoa(p.Frags), 34, ty+40, 2, colText)
		alive := 0
		for _, a := range g.Actors {
			if a.IsBot && a.Alive {
				alive++
			}
		}
		drawText(screen, "RATS ALIVE "+itoa(alive), 34, ty+66, 1, colDim)
	}

	// --- CTF score banner ---
	if (g.Mode == MODE_CTF || g.Mode == MODE_TDM) && g.ScoreFlash > 0 {
		a := byte(clamp(g.ScoreFlash/0.5, 0, 1) * 255)
		tc := color.RGBA{255, 90, 90, a}
		txt := "RED SCORES!"
		if g.ScoreTeam == 1 {
			tc = color.RGBA{110, 150, 255, a}
			txt = "BLUE SCORES!"
		}
		if p.Team == g.ScoreTeam {
			txt = "YOUR TEAM SCORES!"
		}
		// flash bar behind the text
		fillRect(screen, 0, 158, SCRW, 80, color.RGBA{0, 0, 0, byte(clamp(g.ScoreFlash, 0, 1) * 140)})
		drawTextCenteredShadow(screen, txt, SCRW/2, 170, 4, tc)
	}

	// --- top-right: scoreboard / kill feed ---
	if g.Mode == MODE_DM {
		// sorted copy
		type row struct {
			name string
			frag int
			you  bool
		}
		rows := make([]row, 0, len(g.Actors))
		for _, a := range g.Actors {
			rows = append(rows, row{a.Name, a.Frags, a == p})
		}
		for i := 0; i < len(rows); i++ {
			for j := i + 1; j < len(rows); j++ {
				if rows[j].frag > rows[i].frag {
					rows[i], rows[j] = rows[j], rows[i]
				}
			}
		}
		pw := 220
		ph := 52 + len(rows)*18
		px := SCRW - pw - 20
		// slide fully out of the way when zoomed: offset = its own height + margin
		sy := 20 - int(z*float64(ph+24))
		fillRect(screen, px, sy, pw, ph, colPanel)
		strokeRect(screen, px, sy, pw, ph, 2, acc)
		drawText(screen, "SCORE", px+12, sy+8, 1.2, colDim)
		for i, r := range rows {
			yy := sy + 26 + i*18
			c := colText
			if r.you {
				c = colGood
			}
			drawText(screen, r.name, px+12, yy, 1.2, c)
			drawText(screen, itoa(r.frag), px+pw-30, yy, 1.2, c)
		}
	}

	// kill feed, below the scoreboard
	feedY := 232 - topOff
	if g.Mode == MODE_DM {
		sh := 52 + len(g.Actors)*18
		feedY = 20 - int(z*float64(sh+24)) + sh + 12
	}
	for _, f := range g.Feed {
		a := byte(clamp(f.Life/1.0, 0, 1) * 230)
		drawTextCentered(screen, f.Text, SCRW-160, feedY, 1.2, color.RGBA{240, 240, 250, a})
		feedY += 18
	}

	// --- kill streak banner ---
	if streakMsgT > 0 && streakMsg != "" {
		a := byte(clamp(streakMsgT/0.5, 0, 1) * 255)
		drawTextCenteredShadow(screen, streakMsg, SCRW/2, 120, 3.2, color.RGBA{255, 200, 90, a})
		drawTextCentered(screen, "STREAK "+itoa(streak), SCRW/2, 168, 1.6, color.RGBA{255, 235, 200, a})
	}
	// live streak counter under the FPS line
	if streak >= 2 && !g.Over {
		drawTextCenteredShadow(screen, "STREAK "+itoa(streak), SCRW/2, 30, 1.5, color.RGBA{255, 200, 110, 220})
	}

	// --- center message ---
	if g.MsgT > 0 && !((g.Mode == MODE_CTF || g.Mode == MODE_TDM) && g.ScoreFlash > 0) {
		a := byte(clamp(g.MsgT/0.5, 0, 1) * 255)
		drawTextCenteredShadow(screen, g.Msg, SCRW/2, 170, 3, color.RGBA{255, 255, 255, a})
	}

	// --- death / game over overlay ---
	if !p.Alive {
		fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{10, 0, 0, 120})
		drawTextCenteredShadow(screen, "YOU DIED", SCRW/2, SCRH/2-40, 4, colWarn)
		drawTextCentered(screen, "RESPAWNING...", SCRW/2, SCRH/2+20, 1.5, colDim)
	}
	if g.Over {
		fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{0, 0, 0, 150})
		drawTextCenteredShadow(screen, g.Winner, SCRW/2, SCRH/2-60, 5, acc)
		drawTextCentered(screen, "[R] RESTART      [M] MENU", SCRW/2, SCRH/2+30, 2, colText)
	}

}

// drawOverlays applies vignette + scanlines after the HUD.
func drawOverlays(screen *ebiten.Image) {
	flushRects()
	flushRects()
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(clamp(settings.Vignette, 0, 1)))
	screen.DrawImage(vignette, op)
	op2 := &ebiten.DrawImageOptions{}
	op2.ColorScale.ScaleAlpha(float32(clamp(settings.Scanlines, 0, 1)))
	screen.DrawImage(scanlines, op2)
}

// ---------- MENU ----------

type menuCard struct {
	x, y, w, h int
	mode       int
	num        string
	name       string
	desc       []string
	accent     color.RGBA
}

var (
	menuHover         = -1
	menuConnectHover  = false
	menuSettingsHover = false
)

func menuCards() []menuCard {
	return []menuCard{
		{100, 232, 250, 160, MODE_DM, "1", "DEATHMATCH", []string{"FREE-FOR-ALL", "FIRST TO 15 FRAGS"}, color.RGBA{255, 120, 60, 255}},
		{362, 232, 250, 160, MODE_CTF, "2", "CAPTURE THE FLAG", []string{"RED VS BLUE", "5 CAPS TO WIN"}, color.RGBA{90, 140, 255, 255}},
		{624, 232, 250, 160, MODE_WAVES, "3", "WAVES", []string{"SURVIVE THE HORDE", "MORE RATS EACH WAVE"}, color.RGBA{120, 230, 120, 255}},
		{886, 232, 250, 160, MODE_TDM, "6", "TEAM DEATHMATCH", []string{"RED VS BLUE", "BIG ARENA"}, color.RGBA{255, 200, 90, 255}},
	}
}

func teamLabel(t int) string {
	switch t {
	case 0:
		return "RED"
	case 1:
		return "BLUE"
	}
	return "AUTO"
}

func drawMenu(screen *ebiten.Image) {
	initUI()
	// vertical gradient background
	bands := 48
	for i := 0; i < bands; i++ {
		t := float64(i) / float64(bands-1)
		r := byte(lerp(22, 8, t))
		g := byte(lerp(14, 6, t))
		b := byte(lerp(40, 18, t))
		fillRect(screen, 0, i*SCRH/bands, SCRW, SCRH/bands+1, color.RGBA{r, g, b, 255})
	}
	scanY := int(math.Mod(uiTime*90, SCRH))
	fillRect(screen, 0, scanY, SCRW, 3, color.RGBA{255, 120, 60, 22})

	// title
	drawTextCenteredShadow(screen, "RATRATRAT", SCRW/2, 50, 6.5, color.RGBA{250, 240, 230, 255})
	fillRect(screen, SCRW/2-260, 158, 520, 4, color.RGBA{255, 120, 60, 255})
	drawTextCentered(screen, "LOW-POLY RAT ARENA SHOOTER", SCRW/2, 172, 2, color.RGBA{190, 190, 210, 255})

	mx, my := ebiten.CursorPosition()
	cards := menuCards()
	menuHover = -1
	for i, c := range cards {
		if mx >= c.x && mx < c.x+c.w && my >= c.y && my < c.y+c.h {
			menuHover = i
		}
	}
	for i, c := range cards {
		hover := i == menuHover
		bg := color.RGBA{16, 16, 28, 220}
		if hover {
			bg = color.RGBA{30, 30, 48, 235}
			strokeRect(screen, c.x-4, c.y-4, c.w+8, c.h+8, 2, color.RGBA{c.accent.R, c.accent.G, c.accent.B, 110})
		}
		fillRect(screen, c.x, c.y, c.w, c.h, bg)
		strokeRect(screen, c.x, c.y, c.w, c.h, 3, c.accent)
		fillRect(screen, c.x, c.y, c.w, 5, c.accent)
		drawTextShadow(screen, c.num, c.x+14, c.y+14, 3, c.accent)
		drawTextShadow(screen, c.name, c.x+14, c.y+66, 1.5, color.RGBA{240, 240, 250, 255})
		for j, d := range c.desc {
			drawText(screen, d, c.x+14, c.y+100+j*18, 1.05, color.RGBA{170, 170, 190, 255})
		}
		drawText(screen, "PRESS "+c.num, c.x+14, c.y+134, 1.05, color.RGBA{120, 120, 140, 255})
	}

	// ---- multiplayer panel ----
	py := 430
	px, pw, ph := 100, 1080, 150
	fillRect(screen, px, py, pw, ph, color.RGBA{14, 14, 26, 225})
	strokeRect(screen, px, py, pw, ph, 3, color.RGBA{120, 220, 200, 255})
	fillRect(screen, px, py, pw, 5, color.RGBA{120, 220, 200, 255})
	drawTextShadow(screen, "MULTIPLAYER", px+18, py+16, 2, color.RGBA{120, 220, 200, 255})
	drawText(screen, "PLAY ON A RATSERVER (UDP)", px+18, py+44, 1.3, color.RGBA{150, 160, 180, 255})

	field := func(label, val string, fy int, editing bool) {
		drawText(screen, label, px+300, fy, 1.4, color.RGBA{150, 150, 170, 255})
		fx, fw := px+420, 380
		fillRect(screen, fx, fy-4, fw, 22, color.RGBA{26, 26, 40, 240})
		border := color.RGBA{70, 70, 96, 255}
		if editing {
			border = color.RGBA{255, 200, 80, 255}
		}
		strokeRect(screen, fx, fy-4, fw, 22, 1, border)
		txt := val
		if editing && int(uiTime*3)%2 == 0 {
			txt += "_"
		}
		drawText(screen, txt, fx+8, fy, 1.4, color.RGBA{230, 230, 245, 255})
	}
	field("NAME  [N]", menuName, py+18, menuEdit == 1)
	field("SERVER [A]", menuAddr, py+46, menuEdit == 2)
	field("TEAM  [T]", teamLabel(menuTeam), py+74, false)

	// connect button
	bx, by, bw, bh := px+830, py+40, 220, 60
	menuConnectHover = mx >= bx && mx < bx+bw && my >= by && my < by+bh
	cbg := color.RGBA{18, 60, 54, 230}
	cborder := color.RGBA{120, 220, 200, 255}
	if menuConnectHover {
		cbg = color.RGBA{26, 90, 80, 240}
		strokeRect(screen, bx-4, by-4, bw+8, bh+8, 2, color.RGBA{120, 220, 200, 110})
	}
	fillRect(screen, bx, by, bw, bh, cbg)
	strokeRect(screen, bx, by, bw, bh, 3, cborder)
	drawTextShadow(screen, "[4] CONNECT", bx+22, by+20, 2, color.RGBA{235, 255, 250, 255})

	// settings button (top right)
	sbx, sby, sbw, sbh := 1030, 60, 170, 56
	menuSettingsHover = mx >= sbx && mx < sbx+sbw && my >= sby && my < sby+sbh
	sbg := color.RGBA{24, 22, 40, 230}
	sbd := color.RGBA{150, 140, 220, 255}
	if menuSettingsHover {
		sbg = color.RGBA{40, 36, 66, 240}
		strokeRect(screen, sbx-4, sby-4, sbw+8, sbh+8, 2, color.RGBA{150, 140, 220, 110})
	}
	fillRect(screen, sbx, sby, sbw, sbh, sbg)
	strokeRect(screen, sbx, sby, sbw, sbh, 3, sbd)
	drawTextShadow(screen, "[5] SETTINGS", sbx+14, sby+19, 1.6, color.RGBA{235, 230, 255, 255})

	// status line
	if menuStatusT > 0 && menuStatus != "" {
		drawText(screen, menuStatus, px+18, py+ph-26, 1.4, color.RGBA{255, 170, 110, 255})
	}

	// footer
	fy := 600
	fillRect(screen, 100, fy, 1080, 1, color.RGBA{70, 70, 96, 255})
	drawTextCentered(screen, "WASD MOVE   SPACE JUMP   SHIFT DASH   C SLIDE   LMB FIRE   RMB ZOOM   F ORB   G GRENADE   T TORCH", SCRW/2, fy+14, 1.35, color.RGBA{200, 200, 220, 255})
	drawTextCentered(screen, "1-4 WEAPONS    M MENU    ESC RELEASE MOUSE / QUIT", SCRW/2, fy+40, 1.4, color.RGBA{140, 140, 160, 255})
	drawTextCentered(screen, "SINGLE PLAYER: KEYS 1-3     MULTIPLAYER: KEY 4     SETTINGS: KEY 5", SCRW/2, fy+70, 1.35, color.RGBA{120, 200, 190, 255})
	drawTextCentered(screen, "RATRATRAT  v1.0", SCRW/2, fy+108, 1.2, color.RGBA{90, 90, 110, 255})

	flushRects()
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(clamp(settings.Vignette, 0, 1)))
	screen.DrawImage(vignette, op)
	op2 := &ebiten.DrawImageOptions{}
	op2.ColorScale.ScaleAlpha(float32(clamp(settings.Scanlines, 0, 1)))
	screen.DrawImage(scanlines, op2)
}

// nameTagPos projects an actor's head to screen space. ok is false if the
// point is off screen, behind the camera, or occluded by a wall.
func nameTagPos(g *Game, a *Actor) (float64, float64, bool) {
	if hudCam == nil {
		return 0, 0, false
	}
	head := V3(a.Pos.X, a.Pos.Y, a.Pos.Z+2.15)
	sx, sy, ok := projectPoint(hudCam, head)
	if !ok {
		return 0, 0, false
	}
	// projectPoint returns framebuffer pixels; scale to window pixels
	sx *= float64(SCRW) / float64(SW)
	sy *= float64(SCRH) / float64(SH)
	if sx < -60 || sx > float64(SCRW)+60 || sy < -20 || sy > float64(SCRH)+20 {
		return 0, 0, false
	}
	cc := hudCam.ToCam(head)
	if cc.Z > 0.2 {
		dir := head.Sub(hudCam.Pos)
		dl := dir.Len()
		if dl > 0.3 {
			dir = dir.Mul(1 / dl)
			if tw, _, hit := g.World.RayWorld(hudCam.Pos, dir, dl-0.2); hit && tw < dl-0.2 {
				return 0, 0, false
			}
		}
	}
	return sx, sy, true
}

// drawNameTags draws each other actor's name above their head.
func drawNameTags(g *Game, screen *ebiten.Image) {
	// client setting and server-side flag must both allow name tags
	if hudCam == nil || !settings.Nametags || !g.Nametags {
		return
	}
	p := g.Player
	for _, a := range g.Actors {
		if a == p || !a.Alive || a.Name == "" {
			continue
		}
		sx, sy, ok := nameTagPos(g, a)
		if !ok {
			continue
		}
		// fade with distance
		d := p.Pos.Dist(a.Pos)
		alpha := 255.0
		if d > 30 {
			alpha = clamp(1-(d-30)/25, 0, 1) * 255
		}
		if alpha < 8 {
			continue
		}
		col := color.RGBA{235, 240, 255, byte(alpha)}
		label := a.Name
		if g.ClassMode && a.Class >= 0 && a.Class < len(Classes) {
			label = a.Name + " · " + Classes[a.Class].Name
		}
		drawTextCenteredShadow(screen, label, int(sx), int(sy), 1.2, col)
	}
}

// drawCrosshairShape draws the configured crosshair style at (cx, cy).
// style: 0 cross, 1 dot, 2 circle, 3 cross+dot.
func drawCrosshairShape(screen *ebiten.Image, cx, cy, gap, ln, th int, style int, c color.RGBA) {
	half := th / 2
	if style == 0 || style == 3 {
		// four arms, each `ln` long, starting `gap` from the centre
		for i := 0; i < ln; i++ {
			fillRect(screen, cx+gap+i, cy-half, th, th, c)
			fillRect(screen, cx-gap-i-th, cy-half, th, th, c)
			fillRect(screen, cx-half, cy+gap+i, th, th, c)
			fillRect(screen, cx-half, cy-gap-i-th, th, th, c)
		}
	}
	if style == 1 || style == 3 {
		// centre dot
		d := th
		fillRect(screen, cx-d/2, cy-d/2, d, d, c)
	}
	if style == 2 {
		// ring outline (radius = gap + ln)
		r := float64(gap + ln)
		n := int(r * 8)
		if n < 16 {
			n = 16
		}
		for i := 0; i < n; i++ {
			ang := float64(i) / float64(n) * 2 * math.Pi
			px := cx + int(r*math.Cos(ang))
			py := cy + int(r*math.Sin(ang))
			fillRect(screen, px-half, py-half, th, th, c)
		}
		fillRect(screen, cx-half, cy-half, th, th, c)
	}
}

// drawRailStreak draws the instagib streak indicator: RAIL_MAX_STREAK diamond
// pips arranged in an arc around the crosshair. Banked free shots are bright
// (cyan), unearned pips are faint outlines. When the streak is maxed the
// ring pulses gold.
func drawRailStreak(screen *ebiten.Image, cx, cy, free, streak int) {
	if free < 0 {
		free = 0
	}
	if free > RAIL_MAX_STREAK {
		free = RAIL_MAX_STREAK
	}
	if streak < 0 {
		streak = 0
	}
	// arc radius and angular spread: pips sit above the crosshair
	r := 30.0
	start := -math.Pi/2 - 0.62
	end := -math.Pi/2 + 0.62
	maxed := streak >= RAIL_MAX_STREAK
	pulse := 0.75 + 0.25*math.Sin(uiTime*10)
	for i := 0; i < RAIL_MAX_STREAK; i++ {
		var t float64
		if RAIL_MAX_STREAK > 1 {
			t = float64(i) / float64(RAIL_MAX_STREAK-1)
		}
		ang := start + (end-start)*t
		px := cx + int(r*math.Cos(ang))
		py := cy + int(r*math.Sin(ang))
		on := i < free
		col := color.RGBA{70, 80, 100, 150} // empty pip
		sz := 2
		if on {
			if maxed {
				a := byte(clamp(pulse, 0, 1) * 255)
				col = color.RGBA{255, 220, 110, a}
				sz = 3
			} else {
				col = color.RGBA{120, 230, 255, 240}
				sz = 3
			}
		}
		// diamond: sz rows
		for dy := -sz; dy <= sz; dy++ {
			w := sz - abs(dy)
			fillRect(screen, px-w, py+dy, w*2+1, 1, col)
		}
	}
	// small "xN" counter under the arc when there is a streak
	if streak > 0 {
		col := color.RGBA{120, 230, 255, 230}
		if maxed {
			col = color.RGBA{255, 220, 110, 255}
		}
		drawTextCenteredShadow(screen, "x"+itoa(free), cx, cy+34, 1.2, col)
	}
}
