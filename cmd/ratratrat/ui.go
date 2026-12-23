package main

import (
	"fmt"
	"image/color"
	"math"
	"sort"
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

// ---------- rounded rectangles (pixel-accurate, batched via fillRect) ----------

// roundRectInset returns the horizontal inset of a rounded corner row:
// dy is the row index from the corner edge, r the corner radius.
func roundRectInset(r, dy int) int {
	cy := float64(r) - (float64(dy) + 0.5)
	if cy < 0 {
		cy = 0
	}
	return int(math.Round(float64(r) - math.Sqrt(math.Max(0, float64(r*r)-cy*cy))))
}

// fillRoundRect queues a filled rectangle with rounded corners.
func fillRoundRect(dst *ebiten.Image, x, y, w, h, r int, c color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	if r <= 0 {
		fillRect(dst, x, y, w, h, c)
		return
	}
	fillRect(dst, x+r, y, w-2*r, h, c)
	fillRect(dst, x, y+r, r, h-2*r, c)
	fillRect(dst, x+w-r, y+r, r, h-2*r, c)
	for dy := 0; dy < r; dy++ {
		in := roundRectInset(r, dy)
		bw := r - in
		if bw < 1 {
			bw = 1
		}
		fillRect(dst, x+in, y+dy, bw, 1, c)
		fillRect(dst, x+w-in-bw, y+dy, bw, 1, c)
		fillRect(dst, x+in, y+h-1-dy, bw, 1, c)
		fillRect(dst, x+w-in-bw, y+h-1-dy, bw, 1, c)
	}
}

// strokeRoundRect queues a rounded-corner outline of thickness t.
func strokeRoundRect(dst *ebiten.Image, x, y, w, h, r, t int, c color.RGBA) {
	if w <= 0 || h <= 0 || t <= 0 {
		return
	}
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}
	if r <= 0 {
		strokeRect(dst, x, y, w, h, t, c)
		return
	}
	if t > r {
		t = r
	}
	fillRect(dst, x+r, y, w-2*r, t, c)
	fillRect(dst, x+r, y+h-t, w-2*r, t, c)
	fillRect(dst, x, y+r, t, h-2*r, c)
	fillRect(dst, x+w-t, y+r, t, h-2*r, c)
	for dy := 0; dy < r; dy++ {
		o := roundRectInset(r, dy)
		cy := float64(r) - (float64(dy) + 0.5)
		ri := float64(r - t)
		in := float64(r)
		if math.Abs(cy) <= ri {
			in = float64(r) - math.Sqrt(math.Max(0, ri*ri-cy*cy))
		}
		ii := int(math.Round(in))
		bw := ii - o
		if bw < 1 {
			bw = 1
		}
		fillRect(dst, x+o, y+dy, bw, 1, c)
		fillRect(dst, x+w-o-bw, y+dy, bw, 1, c)
		fillRect(dst, x+o, y+h-1-dy, bw, 1, c)
		fillRect(dst, x+w-o-bw, y+h-1-dy, bw, 1, c)
	}
}

// card draws a rounded panel with a soft drop shadow.
func card(dst *ebiten.Image, x, y, w, h, r int, bg color.RGBA) {
	fillRoundRect(dst, x, y+5, w, h, r, color.RGBA{0, 0, 0, 90})
	fillRoundRect(dst, x, y, w, h, r, bg)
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
	case MODE_DEFUSE:
		return color.RGBA{255, 90, 110, 255}
	}
	return color.RGBA{255, 120, 60, 255}
}

func modeName(m int) string {
	switch m {
	case MODE_CTF:
		return "CHEESE HEIST"
	case MODE_WAVES:
		return "SWARMS"
	case MODE_TDM:
		return "PACK BRAWL"
	case MODE_DEFUSE:
		return "BOMB DEFUSE"
	}
	return "RAT BRAWL"
}

// fmtSecs formats a short countdown as "2.4s".
func fmtSecs(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	return fmtOne(sec) + "s"
}

// fmtOne is a one-decimal number without a dependency on strconv.
func fmtOne(v float64) string {
	whole := int(v)
	frac := int((v - float64(whole)) * 10)
	if frac < 0 {
		frac = 0
	}
	if frac > 9 {
		frac = 9
	}
	return itoa(whole) + "." + itoa(frac)
}

// fmtClock formats seconds as M:SS for the round/fuse clock.
func fmtClock(sec float64) string {
	if sec < 0 {
		sec = 0
	}
	total := int(sec + 0.999)
	return itoa(total/60) + ":" + fmtTwo(total%60)
}

func fmtTwo(v int) string {
	if v < 10 {
		return "0" + itoa(v)
	}
	return itoa(v)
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

// ---------- world-space objective markers ----------
//
// CTF bases/flags and defuse bomb sites get a floating marker projected
// from the 3D world into screen space, plus a clamped edge arrow when the
// target is off screen or behind you. Markers draw through walls (they are
// objectives, not entities) and fade with distance.

// markerPos projects a world point and, when it is off screen or behind the
// camera, clamps it to the screen edge in the direction you need to turn.
func markerPos(cam *Camera, world Vec3) (float64, float64, bool) {
	if cam == nil {
		return 0, 0, false
	}
	const pad = 46.0
	const padBottom = 118.0 // keep the bottom strip clear for the objective line
	cc := cam.ToCam(world)
	if cc.Z > 0.15 {
		sx, sy, ok := projectPoint(cam, world)
		if ok {
			sx *= float64(SCRW) / float64(SW)
			sy *= float64(SCRH) / float64(SH)
			if sx > pad && sx < float64(SCRW)-pad && sy > pad && sy < float64(SCRH)-padBottom {
				return sx, sy, true
			}
			if sx < pad {
				sx = pad
			}
			if sx > float64(SCRW)-pad {
				sx = float64(SCRW) - pad
			}
			if sy < pad {
				sy = pad
			}
			if sy > float64(SCRH)-padBottom {
				sy = float64(SCRH) - padBottom
			}
			return sx, sy, false
		}
	}
	// behind: pin to the edge in the direction the target is off to
	ang := math.Atan2(cc.X, cc.Z)
	dx := math.Sin(ang)
	dy := 0.0
	if math.Abs(cc.X) < 1e-6 {
		dy = 1
	} else {
		dy = -0.25
	}
	n := math.Hypot(dx, dy)
	if n < 1e-6 {
		dx, dy, n = 0, -1, 1
	}
	dx, dy = dx/n, dy/n
	cx, cy := float64(SCRW)/2, float64(SCRH)/2
	rx, ry := float64(SCRW)/2-pad, float64(SCRH)/2-pad
	t := math.Min(rx/math.Max(math.Abs(dx), 1e-9), ry/math.Max(math.Abs(dy), 1e-9))
	return cx + dx*t, cy + dy*t, false
}

// drawMarker draws one objective tag: a rounded box with a letter, an
// optional caption and a distance in metres.
func drawMarker(screen *ebiten.Image, sx, sy float64, letter, label string, col color.RGBA, dist float64, onScreen bool) {
	x, y := int(sx), int(sy)
	w, h := 34, 34
	a := float64(col.A)
	if !onScreen {
		a *= 0.75
	}
	if dist > 0 {
		f := clamp(1-(dist-40)/140, 0.4, 1)
		a *= f
	}
	cc := color.RGBA{col.R, col.G, col.B, byte(a)}
	fillRoundRect(screen, x-w/2, y-h/2, w, h, 6, color.RGBA{8, 8, 16, byte(a * 0.7)})
	strokeRoundRect(screen, x-w/2, y-h/2, w, h, 6, 2, cc)
	drawTextCenteredShadow(screen, letter, x, y-11, 2.0, cc)
	if label != "" {
		drawTextCenteredShadow(screen, label, x, y+h/2+5, 1.1, cc)
	}
	if dist > 0 {
		drawTextCenteredShadow(screen, itoa(int(dist+0.5))+"m", x, y-h/2-15, 1.0, color.RGBA{220, 220, 235, byte(a * 0.9)})
	}
}

// drawObjectiveMarkers draws CTF base/flag markers or defuse bomb-site
// markers. Called before the HUD panels so the panels stay on top.
func drawObjectiveMarkers(g *Game, screen *ebiten.Image) {
	if hudCam == nil || g.Player == nil {
		return
	}
	p := g.Player
	// markers already placed this frame, so a second one never sits on top
	// of the first (CTF: base + flag at the same spot)
	// the top-left status panel covers this rect; a marker under it is hidden
	panelH := 84.0
	switch g.Mode {
	case MODE_CTF:
		panelH = 164
	case MODE_TDM:
		panelH = 128
	case MODE_DEFUSE:
		panelH = 168
	}
	underPanel := func(sx, sy float64) bool {
		return sx < 330 && sy < 20+panelH+10
	}
	var placed [][2]float64
	put := func(sx, sy float64) (float64, float64) {
		for _, q := range placed {
			if math.Abs(q[0]-sx) < 46 && math.Abs(q[1]-sy) < 46 {
				sy = q[1] + 46
			}
		}
		placed = append(placed, [2]float64{sx, sy})
		return sx, sy
	}
	switch g.Mode {
	case MODE_CTF:
		// the two bases: where a flag is taken from and returned to
		for i, base := range []Vec3{g.World.RedBase, g.World.BluBase} {
			col := colRed
			letter, label := "R", "RED NEST"
			if i == 1 {
				col, letter, label = colBlue, "B", "BLUE NEST"
			}
			// your own base is dimmed: it only matters when you carry a flag
			if p.Team == i && p.Carrying == 0 {
				col = color.RGBA{col.R, col.G, col.B, 120}
			}
			sx, sy, on := markerPos(hudCam, V3(base.X, base.Y, base.Z+4.6))
			sx, sy = put(sx, sy)
			if underPanel(sx, sy) {
				continue
			}
			drawMarker(screen, sx, sy, letter, label, col, p.Pos.Dist(base), on)
		}
		// the flags themselves, coloured by state
		for i := 0; i < 2; i++ {
			f := g.Flags[i]
			if f == nil {
				continue
			}
			// a flag sitting at home needs no marker: the base marker
			// already marks that spot, and the panel says HOME
			if f.AtBase && f.Carrier == nil {
				continue
			}
			col := colRed
			if i == 1 {
				col = colBlue
			}
			label := ""
			zOff := 1.6
			switch {
			case f.Carrier != nil && f.Carrier == p:
				col, label = colGood, "YOU HAVE IT"
				zOff = 3.0
			case f.Carrier != nil:
				col, label = colWarn, "TAKEN"
				zOff = 3.0
			default:
				col, label = colCyan, "DROPPED"
			}
			sx, sy, on := markerPos(hudCam, V3(f.Pos.X, f.Pos.Y, f.Pos.Z+zOff))
			sx, sy = put(sx, sy)
			if underPanel(sx, sy) {
				continue
			}
			drawMarker(screen, sx, sy, "F", label, col, p.Pos.Dist(f.Pos), on)
		}
	case MODE_DEFUSE:
		// the bomb sites (A, B, C, ...)
		for i := range g.Def.Sites {
			site := g.Def.Sites[i]
			letter := string(rune('A' + i))
			col := color.RGBA{255, 235, 180, 235}
			label := "SITE " + letter
			plantedHere := g.Def.Bomb.State == BOMB_PLANTED && g.Def.Bomb.Site == i
			if plantedHere {
				// pulse the live site
				pulse := 0.5 + 0.5*math.Sin(uiTime*7)
				col = color.RGBA{255, byte(70 + 60*pulse), 70, 255}
				label = "BOMB"
			}
			sx, sy, on := markerPos(hudCam, V3(site.X, site.Y, site.Z+3.2))
			sx, sy = put(sx, sy)
			if underPanel(sx, sy) {
				continue
			}
			drawMarker(screen, sx, sy, letter, label, col, p.Pos.Dist(site), on)
		}
		// the bomb itself once it is out of someone's hands
		if g.Def.Bomb.State == BOMB_DROPPED || g.Def.Bomb.State == BOMB_PLANTED {
			b := g.Def.Bomb.Pos
			col := colCyan
			label := "BOMB"
			if g.Def.Bomb.State == BOMB_PLANTED {
				col = colWarn
				label = "BOMB " + fmtClock(g.Def.Bomb.Fuse)
			}
			sx, sy, on := markerPos(hudCam, V3(b.X, b.Y, b.Z+1.6))
			sx, sy = put(sx, sy)
			if !underPanel(sx, sy) {
				drawMarker(screen, sx, sy, "!", label, col, p.Pos.Dist(b), on)
			}
		}
	}
}

// howToSeconds is how long the opening how-to card stays up.
const howToSeconds = 7.0

// drawObjectiveHelp draws the plain-English objective line and, in the
// opening seconds of a match, a short how-to card so every mode explains
// itself without a manual.
func drawObjectiveHelp(g *Game, screen *ebiten.Image, p *Actor) {
	// panels slide down while zoomed, the same offset drawHUD uses
	botOff := int(clamp(zoomAmount, 0, 1) * 130)
	// one-line objective, bottom centre
	line := ""
	col := color.RGBA{230, 230, 245, 235}
	switch g.Mode {
	case MODE_DEFUSE:
		d := &g.Def
		switch {
		case d.Phase == DEF_FREEZE:
			line = "GET READY"
			col = colDim
		case d.Bomb.State == BOMB_CARRIED && d.Bomb.Carrier == p.ID:
			line = "HOLD " + useKeyName() + " INSIDE A SITE TO PLANT   (" + dropKeyName() + " DROPS)"
			col = colGood
		case d.Bomb.State == BOMB_CARRIED:
			line = "ESCORT THE BOMB TO A SITE"
		case d.Bomb.State == BOMB_DROPPED && p.Team == DEF_ATK:
			line = "PICK UP THE DROPPED BOMB"
			col = colCyan
		case d.Bomb.State == BOMB_DROPPED:
			line = "THE BOMB IS DOWN — HOLD IT"
		case d.Bomb.State == BOMB_PLANTED && p.Team == DEF_DEF:
			if _, in := g.InBombSite(p.Pos); in {
				line = "HOLD " + useKeyName() + " TO DEFUSE"
				col = colCyan
			} else {
				line = "GET TO THE BOMB AND HOLD " + useKeyName() + " TO DEFUSE"
				col = colWarn
			}
		case d.Bomb.State == BOMB_PLANTED:
			line = "DEFEND THE BOMB UNTIL IT DETONATES"
		}
	case MODE_CTF:
		switch {
		case p.Carrying == 1 && p.Team == 0:
			line = "CARRY THE BLUE CHEESE TO THE RED NEST"
			col = colGood
		case p.Carrying == 0 && p.Team == 1:
			line = "CARRY THE RED CHEESE TO THE BLUE NEST"
			col = colGood
		case p.Carrying >= 0:
			line = "GRAB THE ENEMY CHEESE AND RUN IT HOME"
		}
	case MODE_WAVES:
		alive := 0
		for _, a := range g.Actors {
			if a.IsBot && a.Alive {
				alive++
			}
		}
		if alive == 0 {
			line = "SWARM " + itoa(g.Wave) + " CLEARED"
			col = colGood
		} else {
			line = "CLEAR THE SWARM — " + itoa(alive) + " RATS LEFT"
			col = colText
		}
	case MODE_DM:
		if p.Frags >= g.FragLim-1 && g.FragLim > 0 {
			line = "ONE MORE BITE WINS IT"
			col = colGood
		}
	case MODE_TDM:
		if g.Scores[p.Team] >= g.FragLim-1 && g.FragLim > 0 {
			line = "ONE MORE BITE FOR THE PACK"
			col = colGood
		}
	}
	if line != "" {
		// just above the bottom panel row (health / weapon / abilities)
		drawTextCenteredShadow(screen, line, SCRW/2, SCRH-152+botOff, 1.6, col)
	}

	// opening how-to card
	if g.Time > howToSeconds || g.Over {
		return
	}
	if g.Mode == MODE_DEFUSE && g.Def.Round > 1 {
		return
	}
	a := byte(255 * clamp((howToSeconds-g.Time)/1.0, 0, 1))
	if a < 8 {
		return
	}
	var title string
	var lines []string
	switch g.Mode {
	case MODE_DEFUSE:
		title = "BOMB DEFUSE"
		lines = []string{
			"ATTACKERS: CARRY THE BOMB INTO A SITE (A, B OR C),",
			"THEN HOLD " + useKeyName() + " TO PLANT IT",
			"DEFENDERS: STOP THE PLANT, OR HOLD " + useKeyName() + " ON THE BOMB TO DEFUSE",
			"ONE LIFE PER ROUND — SQUASHED RATS WATCH A TEAMMATE",
			dropKeyName() + " DROPS THE BOMB (ANYONE CAN PICK IT UP)",
			"FIRST TO " + itoa(g.FragLim) + " ROUNDS — OR " + itoa(g.DefFragLim) + " FRAGS — WINS",
		}
	case MODE_CTF:
		title = "CHEESE HEIST"
		lines = []string{
			"GRAB THE ENEMY CHEESE AND CARRY IT TO YOUR NEST",
			"YOU CAN ONLY SCORE WHILE YOUR OWN CHEESE IS HOME",
			"FIRST TO " + itoa(g.CtzWinScore()) + " CHEESES WINS",
		}
	case MODE_WAVES:
		title = "SWARMS"
		lines = []string{
			"RATS COME IN SWARMS — CLEAR EACH SWARM TO SURVIVE",
			"EVERY SWARM IS BIGGER THAN THE LAST",
			"YOU RESPAWN BETWEEN SWARMS — USE THE TIME TO HEAL",
		}
	case MODE_TDM:
		title = "PACK BRAWL"
		lines = []string{
			"RED VS BLUE — EVERY KILL SCORES FOR YOUR TEAM",
			"FIRST PACK TO " + itoa(g.FragLim) + " BITES WINS",
		}
	case MODE_DM:
		title = "RAT BRAWL"
		lines = []string{
			"EVERY RAT FOR ITSELF — NO ALLIES",
			"FIRST TO " + itoa(g.FragLim) + " BITES WINS",
		}
	}
	if title == "" {
		return
	}
	w, h := 560, 62+len(lines)*22
	// sit above the objective line (which is just above the bottom panels)
	x, y := SCRW/2-w/2, SCRH-440+botOff
	fillRoundRect(screen, x, y, w, h, 8, color.RGBA{8, 8, 16, byte(float64(a) * 0.82)})
	strokeRoundRect(screen, x, y, w, h, 8, 2, color.RGBA{255, 90, 110, a})
	drawTextCenteredShadow(screen, title, SCRW/2, y+12, 2.0, color.RGBA{255, 120, 140, a})
	for i, l := range lines {
		drawTextCenteredShadow(screen, l, SCRW/2, y+50+i*22, 1.15, color.RGBA{235, 235, 245, a})
	}
}

// dropKeyName is the bound key for the bomb-drop prompt.
func dropKeyName() string {
	if k, ok := settings.Controls["drop"]; ok && k != "" {
		return strings.ToUpper(k)
	}
	return "Q"
}

// useKeyName is the bound USE key, for prompts.
func useKeyName() string {
	if k, ok := settings.Controls["use"]; ok && k != "" {
		return strings.ToUpper(k)
	}
	return "E"
}

// scoreRow is one line of the scoreboard.
type scoreRow struct {
	name string
	val  int
	team int // -1 = no team
	you  bool
}

// drawScoreboard draws the top-right scoreboard for the current mode and
// returns its height (0 when the mode has none). It slides out of the way
// while zoomed, the same as the mode panel.
func drawScoreboard(g *Game, screen *ebiten.Image, p *Actor, z float64) int {
	if g.Mode == MODE_WAVES {
		return 0 // the mode panel already carries the wave state
	}
	rows := make([]scoreRow, 0, len(g.Actors))
	for _, a := range g.Actors {
		if a.Dead {
			continue
		}
		rows = append(rows, scoreRow{a.Name, a.Frags, a.Team, a == p})
	}
	// highest score first (stable enough: ties keep actor order)
	for i := 0; i < len(rows); i++ {
		for j := i + 1; j < len(rows); j++ {
			if rows[j].val > rows[i].val {
				rows[i], rows[j] = rows[j], rows[i]
			}
		}
	}
	// in team modes group by team, red above blue
	teamMode := g.Mode == MODE_TDM || g.Mode == MODE_CTF
	if teamMode {
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].team < rows[j].team })
	}

	pw := 230
	line := 18
	header := 26
	ph := header + len(rows)*line + 10
	px := SCRW - pw - 20
	sy := 20 - int(z*float64(ph+24))
	fillRect(screen, px, sy, pw, ph, colPanel)
	strokeRect(screen, px, sy, pw, ph, 2, modeAccent(g.Mode))

	title := "SCORE"
	switch g.Mode {
	case MODE_TDM:
		title = "PACK BRAWL"
	case MODE_CTF:
		title = "CHEESE HEIST"
	}
	drawText(screen, title, px+12, sy+8, 1.2, colDim)

	y := sy + header

	for i, r := range rows {
		yy := y + i*line
		c := colText
		if teamMode {
			if r.team == 0 {
				c = color.RGBA{255, 120, 120, 255}
			} else {
				c = color.RGBA{130, 170, 255, 255}
			}
		}
		if r.you {
			c = colGood
			// a small arrow marks your own row
			drawText(screen, ">", px+4, yy, 1.2, colGood)
		}
		drawText(screen, r.name, px+16, yy, 1.2, c)
		drawText(screen, itoa(r.val), px+pw-30, yy, 1.2, c)
	}
	return ph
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
	if (g.Mode == MODE_CTF || g.Mode == MODE_TDM || g.Mode == MODE_DEFUSE) && p != nil {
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
	// objective markers: CTF bases/flags, defuse bomb sites
	drawObjectiveMarkers(g, screen)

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
	if g.ClassMode && p.Class >= 0 && g.ClassDefAt(p.Class).Name != "" {
		name := g.ClassDefAt(p.Class).Name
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
	if g.Orb {
		drawText(screen, "ORB", dx+14, dy+48, 1.3, colText)
		bar(screen, dx+104, dy+50, 180, 12, 1-clamp(p.OrbCD/0.55, 0, 1), colAccent)
	} else {
		// orb disabled for this match: show the row greyed out
		drawText(screen, "ORB", dx+14, dy+48, 1.3, color.RGBA{90, 90, 110, 255})
		drawText(screen, "OFF", dx+104, dy+48, 1.2, color.RGBA{90, 90, 110, 255})
	}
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
		panelH = 164
	} else if g.Mode == MODE_TDM {
		panelH = 128
	} else if g.Mode == MODE_DEFUSE {
		panelH = 168
	}
	fillRect(screen, 20, ty, 300, panelH, colPanel)
	strokeRect(screen, 20, ty, 300, panelH, 2, acc)
	drawText(screen, modeName(g.Mode), 34, ty+12, 1.5, acc)
	switch g.Mode {
	case MODE_DM:
		drawTextShadow(screen, "BITES "+itoa(p.Frags)+" / "+itoa(g.FragLim), 34, ty+40, 2, colText)
		if g.Lives > 0 {
			// limited lives: how many respawns are left, and how many rats remain
			lc := colText
			if p.LivesLeft <= 1 {
				lc = colWarn
			}
			drawText(screen, "LIVES "+itoa(p.LivesLeft), 34, ty+66, 1.3, lc)
			drawText(screen, "RATS LEFT "+itoa(g.AliveWithLives(-1)), 150, ty+68, 1.1, colDim)
		}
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
		flagLine(0, "RED CHEESE", ty+84)
		flagLine(1, "BLUE CHEESE", ty+102)
		drawText(screen, "FIRST TO "+itoa(g.CtzWinScore())+" CHEESES", 34, ty+144, 1.1, colDim)
		if p.Carrying == 2 {
			drawText(screen, "RUN IT TO THE RED NEST", 34, ty+126, 1, colGood)
		} else if p.Carrying == 1 {
			drawText(screen, "RUN IT TO THE BLUE NEST", 34, ty+126, 1, colGood)
		} else {
			drawText(screen, "GRAB "+enemyName+" CHEESE", 34, ty+126, 1, colDim)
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
		drawText(screen, "YOUR BITES "+itoa(p.Frags), 34, ty+104, 1.2, colText)
		if g.Lives > 0 {
			lc := colText
			if p.LivesLeft <= 1 {
				lc = colWarn
			}
			drawText(screen, "LIVES "+itoa(p.LivesLeft), 190, ty+104, 1.2, lc)
		}
	case MODE_WAVES:
		drawTextShadow(screen, "SWARM "+itoa(g.Wave)+"   BITES "+itoa(p.Frags), 34, ty+40, 2, colText)
		alive, total := 0, 0
		for _, a := range g.Actors {
			if a.IsBot {
				total++
				if a.Alive {
					alive++
				}
			}
		}
		drawText(screen, "RATS ALIVE "+itoa(alive), 34, ty+66, 1, colDim)
		if total > 0 {
			// wave progress: how much of the horde is left to clear
			bar(screen, 34, ty+86, 250, 10, 1-float64(alive)/float64(total), colGood)
		}
		if alive == 0 && g.WaveT > 0 {
			drawText(screen, "NEXT SWARM IN "+fmtSecs(g.WaveT), 34, ty+104, 1.1, colCyan)
		} else if alive > 0 {
			drawText(screen, "CLEAR THE SWARM", 34, ty+104, 1.0, colDim)
		}
	case MODE_DEFUSE:
		myCol := colRed
		myRole := "ATTACKER"
		if p.Team == DEF_DEF {
			myCol = colBlue
			myRole = "DEFENDER"
		}
		fillRect(screen, 20, ty, 300, 4, myCol)
		drawTextShadow(screen, "YOU ARE "+myRole, 34, ty+24, 1.5, myCol)
		if c := g.ClassDefAt(p.Class); p.Class >= 0 && c.Name != "" {
			drawText(screen, c.Name, 210, ty+26, 1.2, colText)
		}
		// round wins, attackers left / defenders right
		drawTextShadow(screen, "ATK "+itoa(g.Scores[DEF_ATK]), 34, ty+52, 2, color.RGBA{255, 100, 100, 255})
		drawTextShadow(screen, "DEF "+itoa(g.Scores[DEF_DEF]), 150, ty+52, 2, color.RGBA{110, 150, 255, 255})
		drawText(screen, "ROUND "+itoa(g.Def.Round), 250, ty+56, 1.1, colDim)
		// team frags toward the defuse frag target
		if g.DefFragLim > 0 {
			af, df := g.DefuseTeamFrags(DEF_ATK), g.DefuseTeamFrags(DEF_DEF)
			fc := colDim
			if af >= g.DefFragLim-3 || df >= g.DefFragLim-3 {
				fc = colWarn
			}
			drawText(screen, "FRAGS "+itoa(af)+"-"+itoa(df)+" / "+itoa(g.DefFragLim), 190, ty+86, 1.2, fc)
		}
		// clock: round timer before the plant, fuse after it
		clock := g.Def.RoundT
		clockCol := colText
		if g.Def.Bomb.State == BOMB_PLANTED {
			clock = g.Def.Bomb.Fuse
			clockCol = colWarn
			if int(clock*4)%2 == 0 {
				clockCol = color.RGBA{255, 60, 60, 255}
			}
		}
		drawTextShadow(screen, fmtClock(clock), 34, ty+84, 2.4, clockCol)
		// bomb status line
		bs := "BOMB: CARRIED"
		bc := colDim
		switch g.Def.Bomb.State {
		case BOMB_CARRIED:
			if g.Def.Bomb.Carrier == p.ID {
				bs = "YOU HAVE THE BOMB"
				bc = colGood
			} else if c := g.ActorByID(g.Def.Bomb.Carrier); c != nil {
				if c.Team == DEF_DEF {
					bs = "DEFENDER HOLDS THE BOMB: " + c.Name
					bc = colWarn
				} else {
					bs = "CARRIER: " + c.Name
				}
			}
		case BOMB_DROPPED:
			bs = "BOMB DROPPED"
			bc = colCyan
		case BOMB_PLANTED:
			site := string(rune('A' + g.Def.Bomb.Site))
			bs = "PLANTED AT SITE " + site
			bc = colWarn
		case BOMB_DEFUSED:
			bs = "DEFUSED"
			bc = colGood
		case BOMB_EXPLODED:
			bs = "WENT OFF"
			bc = colWarn
		}
		drawText(screen, bs, 34, ty+118, 1.2, bc)
		// site prompt / progress
		if g.Def.Phase == DEF_LIVE {
			switch g.Def.Bomb.State {
			case BOMB_CARRIED:
				if g.Def.Bomb.Carrier == p.ID {
					if _, in := g.InBombSite(p.Pos); in {
						bar(screen, 34, ty+138, 260, 12, g.Def.PlantFrac(), colGood)
						drawText(screen, "HOLD USE TO PLANT", 34, ty+154, 1, colGood)
					} else {
						drawText(screen, "GET TO A SITE", 34, ty+138, 1, colDim)
					}
				}
			case BOMB_PLANTED:
				if p.Team == DEF_DEF && Dist2(p.Pos, g.Def.Bomb.Pos) <= g.Def.SiteR*g.Def.SiteR {
					bar(screen, 34, ty+138, 260, 12, g.Def.DefuseFrac(), colCyan)
					drawText(screen, "HOLD USE TO DEFUSE", 34, ty+154, 1, colCyan)
				}
			}
		}
	}

	// --- CTF score banner ---
	if (g.Mode == MODE_CTF || g.Mode == MODE_TDM) && g.ScoreFlash > 0 {
		a := byte(clamp(g.ScoreFlash/0.5, 0, 1) * 255)
		tc := color.RGBA{255, 90, 90, a}
		txt := "RED RATS SCORE!"
		if g.ScoreTeam == 1 {
			tc = color.RGBA{110, 150, 255, a}
			txt = "BLUE RATS SCORE!"
		}
		if p.Team == g.ScoreTeam {
			txt = "YOUR PACK SCORES!"
		}
		// flash bar behind the text
		fillRect(screen, 0, 158, SCRW, 80, color.RGBA{0, 0, 0, byte(clamp(g.ScoreFlash, 0, 1) * 140)})
		drawTextCenteredShadow(screen, txt, SCRW/2, 170, 4, tc)
	}

	// --- top-right: scoreboard / kill feed ---
	sbH := drawScoreboard(g, screen, p, z)

	// kill feed, below the scoreboard
	feedY := 232 - topOff
	if sbH > 0 {
		feedY = 20 - int(z*float64(sbH+24)) + sbH + 12
	}
	// kill feed, below the scoreboard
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
	if g.MsgT > 0 && !((g.Mode == MODE_CTF || g.Mode == MODE_TDM || g.Mode == MODE_DEFUSE) && g.ScoreFlash > 0) {
		a := byte(clamp(g.MsgT/0.5, 0, 1) * 255)
		drawTextCenteredShadow(screen, g.Msg, SCRW/2, 170, 3, color.RGBA{255, 255, 255, a})
	}

	// --- death / game over overlay ---
	if !p.Alive {
		fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{10, 0, 0, 120})
		drawTextCenteredShadow(screen, "SQUASHED", SCRW/2, SCRH/2-40, 4, colWarn)
		out := p.Out
		if g.Mode == MODE_DEFUSE || out {
			// no respawn: say so, and show who we are riding
			if spectateName != "" {
				drawTextCentered(screen, "WATCHING "+spectateName, SCRW/2, SCRH/2+20, 1.8, colCyan)
				drawTextCentered(screen, "[CLICK] NEXT RAT", SCRW/2, SCRH/2+52, 1.2, colDim)
			} else if g.Mode == MODE_DEFUSE {
				drawTextCentered(screen, "WAITING FOR THE ROUND TO END", SCRW/2, SCRH/2+20, 1.5, colDim)
			} else {
				drawTextCentered(screen, "OUT OF LIVES — NOBODY LEFT TO WATCH", SCRW/2, SCRH/2+20, 1.5, colDim)
			}
			if out {
				drawTextCentered(screen, "ELIMINATED", SCRW/2, SCRH/2-86, 2.2, colWarn)
			}
		} else {
			rs := p.Respawn
			if rs < 0 {
				rs = 0
			}
			drawTextCentered(screen, "SCURRYING BACK IN "+fmtSecs(rs), SCRW/2, SCRH/2+20, 1.5, colDim)
			// a thin bar that fills as the timer runs out
			if rs > 0 {
				frac := clamp(1-rs/3.0, 0, 1)
				bar(screen, SCRW/2-150, SCRH/2+48, 300, 8, frac, colAccent)
			}
		}
	}
	if g.Over {
		fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{0, 0, 0, 150})
		drawTextCenteredShadow(screen, g.Winner, SCRW/2, SCRH/2-60, 5, acc)
		drawTextCentered(screen, "[R] RESTART      [M] MENU", SCRW/2, SCRH/2+30, 2, colText)
	}

	// objective line + first-round how-to card
	drawObjectiveHelp(g, screen, p)
}

// drawOverlays applies vignette + scanlines after the HUD.
func drawOverlays(screen *ebiten.Image) {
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
	menuSelectAll     = false // text field contents are "selected" (typing replaces)
)

// multiplayer panel + text field geometry, shared by drawMenu and the input code
const (
	menuPanelX = 100
	menuPanelY = 430
	menuPanelW = 1080
	menuPanelH = 160
	menuFieldX = menuPanelX + 420
	menuFieldW = 380
	menuFieldH = 30
)

// menuFieldY returns the top y of field `which` (1 name, 2 server, 3 team).
func menuFieldY(which int) int {
	return menuPanelY + 16 + (which-1)*36
}

// menuFieldAt returns the field index under the cursor, or 0.
func menuFieldAt(mx, my int) int {
	for i := 1; i <= 3; i++ {
		if hit(mx, my, menuFieldX, menuFieldY(i), menuFieldW, menuFieldH) {
			return i
		}
	}
	return 0
}

func menuCards() []menuCard {
	return []menuCard{
		{34, 232, 228, 160, MODE_DM, "1", "RAT BRAWL", []string{"EVERY RAT FOR ITSELF", "FIRST TO 15 BITES"}, color.RGBA{255, 120, 60, 255}},
		{280, 232, 228, 160, MODE_CTF, "2", "CHEESE HEIST", []string{"RED VS BLUE", "5 CHEESES TO WIN"}, color.RGBA{90, 140, 255, 255}},
		{526, 232, 228, 160, MODE_WAVES, "3", "SWARMS", []string{"SURVIVE THE SWARM", "MORE RATS EACH SWARM"}, color.RGBA{120, 230, 120, 255}},
		{772, 232, 228, 160, MODE_TDM, "6", "PACK BRAWL", []string{"RED VS BLUE", "BIG ARENA"}, color.RGBA{255, 200, 90, 255}},
		{1018, 232, 228, 160, MODE_DEFUSE, "7", "BOMB DEFUSE", []string{"PLANT / DEFUSE", "ROUND BASED"}, color.RGBA{255, 90, 110, 255}},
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
	// faint grid for depth
	for gx := 0; gx < SCRW; gx += 64 {
		fillRect(screen, gx, 0, 1, SCRH, color.RGBA{255, 255, 255, 7})
	}
	for gy := 0; gy < SCRH; gy += 64 {
		fillRect(screen, 0, gy, SCRW, 1, color.RGBA{255, 255, 255, 7})
	}
	scanY := int(math.Mod(uiTime*90, SCRH))
	fillRect(screen, 0, scanY, SCRW, 3, color.RGBA{255, 120, 60, 22})

	// title with a soft accent glow
	drawTextCentered(screen, "RATRATRAT", SCRW/2-2, 52, 6.5, color.RGBA{255, 120, 60, 46})
	drawTextCentered(screen, "RATRATRAT", SCRW/2+2, 52, 6.5, color.RGBA{255, 120, 60, 46})
	drawTextCenteredShadow(screen, "RATRATRAT", SCRW/2, 50, 6.5, color.RGBA{250, 240, 230, 255})
	fillRoundRect(screen, SCRW/2-260, 156, 520, 5, 3, color.RGBA{255, 120, 60, 255})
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
		cy := c.y
		if hover {
			cy -= 5
			fillRoundRect(screen, c.x-5, cy-5, c.w+10, c.h+10, 21, color.RGBA{c.accent.R, c.accent.G, c.accent.B, 40})
		}
		card(screen, c.x, cy, c.w, c.h, 16, color.RGBA{16, 16, 28, 228})
		if hover {
			fillRoundRect(screen, c.x, cy, c.w, c.h, 16, color.RGBA{32, 32, 52, 235})
			strokeRoundRect(screen, c.x, cy, c.w, c.h, 16, 2, c.accent)
		} else {
			strokeRoundRect(screen, c.x, cy, c.w, c.h, 16, 2, color.RGBA{58, 58, 84, 255})
		}
		// accent badge with the hotkey number
		fillRoundRect(screen, c.x+16, cy+18, 44, 44, 12, color.RGBA{c.accent.R, c.accent.G, c.accent.B, 44})
		strokeRoundRect(screen, c.x+16, cy+18, 44, 44, 12, 2, c.accent)
		drawTextCenteredShadow(screen, c.num, c.x+38, cy+28, 2.6, c.accent)
		drawTextShadow(screen, c.name, c.x+72, cy+32, 1.4, color.RGBA{240, 240, 250, 255})
		for j, d := range c.desc {
			drawText(screen, d, c.x+18, cy+84+j*19, 1.05, color.RGBA{170, 170, 190, 255})
		}
		// "press" pill
		fillRoundRect(screen, c.x+16, cy+124, 92, 24, 8, color.RGBA{24, 24, 40, 240})
		strokeRoundRect(screen, c.x+16, cy+124, 92, 24, 8, 1, color.RGBA{c.accent.R, c.accent.G, c.accent.B, 150})
		drawText(screen, "PRESS "+c.num, c.x+26, cy+129, 1.05, color.RGBA{210, 210, 230, 255})
	}

	// ---- multiplayer panel ----
	px, py, pw, ph := menuPanelX, menuPanelY, menuPanelW, menuPanelH
	card(screen, px, py, pw, ph, 18, color.RGBA{14, 14, 26, 230})
	strokeRoundRect(screen, px, py, pw, ph, 18, 2, color.RGBA{120, 220, 200, 255})
	fillRoundRect(screen, px+20, py+14, 4, 30, 2, color.RGBA{120, 220, 200, 255})
	drawTextShadow(screen, "MULTIPLAYER", px+34, py+16, 2, color.RGBA{120, 220, 200, 255})
	drawText(screen, "PLAY ON A RATSERVER (UDP)", px+34, py+44, 1.3, color.RGBA{150, 160, 180, 255})

	field := func(label, val string, which int, editing bool) {
		fy := menuFieldY(which)
		drawText(screen, label, menuFieldX-130, fy+8, 1.4, color.RGBA{150, 150, 170, 255})
		bg := color.RGBA{20, 20, 34, 240}
		bd := color.RGBA{60, 60, 86, 255}
		bt := 1
		if editing {
			bg = color.RGBA{26, 28, 48, 245}
			bd = color.RGBA{255, 200, 80, 255}
			bt = 2
			fillRoundRect(screen, menuFieldX-3, fy-3, menuFieldW+6, menuFieldH+6, 13, color.RGBA{255, 200, 80, 36})
		}
		fillRoundRect(screen, menuFieldX, fy, menuFieldW, menuFieldH, 10, bg)
		strokeRoundRect(screen, menuFieldX, fy, menuFieldW, menuFieldH, 10, bt, bd)
		txt := val
		if editing && menuSelectAll && txt != "" {
			tw := textW(txt, 1.4)
			if tw > menuFieldW-20 {
				tw = menuFieldW - 20
			}
			fillRoundRect(screen, menuFieldX+8, fy+5, tw+6, 20, 6, color.RGBA{255, 200, 80, 110})
		}
		if editing && !menuSelectAll && int(uiTime*3)%2 == 0 {
			txt += "_"
		}
		drawText(screen, txt, menuFieldX+10, fy+8, 1.4, color.RGBA{232, 232, 246, 255})
	}
	field("NAME  [N]", menuName, 1, menuEdit == 1)
	field("SERVER [A]", menuAddr, 2, menuEdit == 2)
	field("TEAM  [T]", teamLabel(menuTeam), 3, false)

	// connect button
	bx, by, bw, bh := px+830, py+36, 220, 60
	menuConnectHover = mx >= bx && mx < bx+bw && my >= by && my < by+bh
	if menuConnectHover {
		fillRoundRect(screen, bx-5, by-5, bw+10, bh+10, 21, color.RGBA{120, 220, 200, 44})
	}
	cbg := color.RGBA{18, 60, 54, 235}
	if menuConnectHover {
		cbg = color.RGBA{28, 96, 86, 245}
	}
	card(screen, bx, by, bw, bh, 16, cbg)
	strokeRoundRect(screen, bx, by, bw, bh, 16, 2, color.RGBA{120, 220, 200, 255})
	drawTextCenteredShadow(screen, "[4] CONNECT", bx+bw/2, by+20, 1.8, color.RGBA{235, 255, 250, 255})

	// settings button (top right)
	sbx, sby, sbw, sbh := 1030, 60, 170, 56
	menuSettingsHover = mx >= sbx && mx < sbx+sbw && my >= sby && my < sby+sbh
	if menuSettingsHover {
		fillRoundRect(screen, sbx-5, sby-5, sbw+10, sbh+10, 19, color.RGBA{150, 140, 220, 44})
	}
	sbg := color.RGBA{24, 22, 40, 235}
	if menuSettingsHover {
		sbg = color.RGBA{42, 38, 70, 245}
	}
	card(screen, sbx, sby, sbw, sbh, 14, sbg)
	strokeRoundRect(screen, sbx, sby, sbw, sbh, 14, 2, color.RGBA{150, 140, 220, 255})
	drawTextCenteredShadow(screen, "[5] SETTINGS", sbx+sbw/2, sby+19, 1.6, color.RGBA{235, 230, 255, 255})

	// hint + status line
	drawText(screen, "CLICK A FIELD TO EDIT  ·  CTRL+C COPY  ·  CTRL+V PASTE  ·  CTRL+A SELECT ALL", px+300, py+124, 1.05, color.RGBA{120, 130, 150, 255})
	if menuStatusT > 0 && menuStatus != "" {
		drawText(screen, menuStatus, px+34, py+ph-24, 1.4, color.RGBA{255, 170, 110, 255})
	}

	// footer
	fy := 592
	fillRect(screen, 100, fy, 1080, 1, color.RGBA{70, 70, 96, 255})
	drawTextCentered(screen, "WASD MOVE   SPACE JUMP   SHIFT DASH   C SLIDE   LMB FIRE   RMB ZOOM   F ORB   G GRENADE   T TORCH", SCRW/2, fy+16, 1.35, color.RGBA{200, 200, 220, 255})
	drawTextCentered(screen, "1-4 WEAPONS    M MENU    ESC RELEASE MOUSE / QUIT    F11 FULLSCREEN", SCRW/2, fy+42, 1.4, color.RGBA{140, 140, 160, 255})
	drawTextCentered(screen, "SINGLE PLAYER: KEYS 1-3     MULTIPLAYER: KEY 4     SETTINGS: KEY 5", SCRW/2, fy+72, 1.35, color.RGBA{120, 200, 190, 255})
	drawTextCentered(screen, "RATRATRAT  v1.0", SCRW/2, fy+98, 1.2, color.RGBA{110, 110, 130, 255})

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
		if g.ClassMode {
			if c := g.ClassDefAt(a.Class); c.Name != "" {
				if c.Weapon == a.Weapon {
					label = a.Name + " · " + c.Name
				} else if a.Weapon >= 0 && a.Weapon < NUMW {
					// the gun in their hands disagrees with the class: show
					// what they are actually holding instead of lying
					label = a.Name + " · " + weapons[a.Weapon].Name
				}
			}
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
