package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Class pick overlay for class mode: shown at the start of a game and while
// dead (pick the class you respawn as).

// how the overlay was opened, which decides what closing it does
const (
	classPickStart  = iota // mandatory pick at the start of a game; picking resumes
	classPickDeath         // dead in offline play; ESC cancels
	classPickMenu          // from the pause menu; ESC goes back to the pause menu
	classPickOnline        // online mid-game; ESC cancels, the game keeps running
)

var (
	classPickOpen bool
	classPickMode = classPickStart
	classHover    = -1
	// classPickArmed is true once the player has been alive since the last
	// pick, so the death picker opens once per death (not every frame while
	// waiting for the server to respawn us).
	classPickArmed = true
)

func openClassPick(mode int) {
	classPickOpen = true
	classPickMode = mode
	classHover = -1
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
}

// closeClassPick ends the overlay after a pick (or a cancel).
func closeClassPick() {
	classPickOpen = false
	switch classPickMode {
	case classPickStart, classPickDeath, classPickMenu:
		// offline: picking resumes play
		if !netMode {
			paused = false
		}
	}
	if classPickMode == classPickMenu && paused {
		// cancelled back to the pause menu: keep the cursor free
		return
	}
	if !modeMenu {
		ebiten.SetCursorMode(ebiten.CursorModeCaptured)
		mouseInit = false
	}
}

// cancelClassPick closes the overlay without picking a class.
func cancelClassPick() {
	classPickOpen = false
	if classPickMode == classPickMenu {
		// back to the pause menu, still paused
		return
	}
	if classPickMode == classPickStart {
		return // mandatory pick: ignore
	}
	if !netMode {
		paused = false
	}
	if !modeMenu {
		ebiten.SetCursorMode(ebiten.CursorModeCaptured)
		mouseInit = false
	}
}

// classPickCols is the grid layout for the class buttons.
const (
	classCols = 5
	classBW   = 220
	classBH   = 110
	classGapX = 16
	classGapY = 16
)

func classPickLayout() (x0, y0 int) {
	return classPickLayoutN(classCols)
}

func classPickLayoutN(n int) (x0, y0 int) {
	if n < 1 {
		n = 1
	}
	if n > classCols {
		n = classCols
	}
	totalW := n*classBW + (n-1)*classGapX
	return (SCRW - totalW) / 2, 190
}

// classPickList returns the class indices the player may choose: every
// class normally, or just their team's three in BOMB DEFUSE.
func classPickList(g *Game) []int {
	if g == nil || g.Player == nil {
		return nil
	}
	if g.Mode == MODE_DEFUSE {
		return g.PickableClasses(g.Player.Team)
	}
	out := make([]int, len(Classes))
	for i := range out {
		out[i] = i
	}
	return out
}

func updateClassPick() {
	if gameInst == nil {
		classPickOpen = false
		return
	}
	g := gameInst
	p := g.Player

	mx, my := ebiten.CursorPosition()
	list := classPickList(g)
	cols := len(list)
	if cols < 1 {
		cols = 1
	}
	if cols > classCols {
		cols = classCols
	}
	x0, y0 := classPickLayoutN(cols)
	classHover = -1
	for i, ci := range list {
		cx := x0 + (i%cols)*(classBW+classGapX)
		cy := y0 + (i/cols)*(classBH+classGapY)
		if mx >= cx && mx < cx+classBW && my >= cy && my < cy+classBH {
			classHover = ci
		}
	}

	pick := func(idx int) {
		if idx < 0 || idx >= g.ClassCount() {
			return
		}
		if p != nil {
			g.PickClass(p, idx)
		}
		if netMode {
			netClassPick = idx // sent with every input so the server applies it
		}
		classPickArmed = false // don't reopen until we're alive again
		closeClassPick()
	}

	// number keys: 1-9 then 0 for the 10th
	keys := []ebiten.Key{
		ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5,
		ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9, ebiten.Key0,
	}
	for i, k := range keys {
		if i < len(list) && inpututil.IsKeyJustPressed(k) {
			pick(list[i])
			return
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && classHover >= 0 {
		pick(classHover)
		return
	}
	// ESC cancels unless this is the mandatory start-of-game pick
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) && classPickMode != classPickStart {
		cancelClassPick()
	}
}

func drawClassPick(screen *ebiten.Image) {
	initUI()
	fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{8, 7, 16, 232})
	drawTextCenteredShadow(screen, "CHOOSE A CLASS", SCRW/2, 60, 4, color.RGBA{250, 240, 230, 255})
	sub := "KNIFE + YOUR CLASS WEAPON"
	mustPick := gameInst != nil && gameInst.Player != nil && gameInst.Player.MustPick
	switch {
	case mustPick:
		sub = "PICK YOUR CLASS TO SPAWN"
	case classPickMode == classPickDeath || classPickMode == classPickOnline:
		sub = "PICK YOUR CLASS TO RESPAWN"
	}
	drawTextCentered(screen, sub, SCRW/2, 130, 1.6, color.RGBA{170, 170, 190, 255})

	mx, my := ebiten.CursorPosition()
	list := classPickList(gameInst)
	cols := len(list)
	if cols < 1 {
		cols = 1
	}
	if cols > classCols {
		cols = classCols
	}
	x0, y0 := classPickLayoutN(cols)
	for li, ci := range list {
		c := gameInst.ClassDefAt(ci)
		i := li
		cx := x0 + (i%cols)*(classBW+classGapX)
		cy := y0 + (i/cols)*(classBH+classGapY)
		hover := mx >= cx && mx < cx+classBW && my >= cy && my < cy+classBH
		selected := gameInst != nil && gameInst.Player != nil && gameInst.Player.Class == ci
		bg := color.RGBA{18, 18, 30, 240}
		bd := color.RGBA{70, 70, 96, 255}
		if selected {
			bg = color.RGBA{36, 32, 52, 245}
			bd = colAccent
		}
		if hover {
			bg = color.RGBA{40, 36, 62, 245}
			bd = colAccent
		}
		fillRect(screen, cx, cy, classBW, classBH, bg)
		strokeRect(screen, cx, cy, classBW, classBH, 2, bd)
		// number badge
		drawTextShadow(screen, itoa(li+1), cx+12, cy+8, 2, colAccent)
		drawTextShadow(screen, c.Name, cx+12, cy+38, 1.8, color.RGBA{240, 240, 250, 255})
		drawText(screen, c.Desc, cx+12, cy+64, 1.0, color.RGBA{160, 160, 180, 255})
		// weapon + stats
		wname := ""
		if c.Weapon >= 0 && c.Weapon < NUMW {
			wname = weapons[c.Weapon].Name
		}
		drawText(screen, "WEAPON: "+wname, cx+12, cy+80, 1.0, color.RGBA{170, 220, 255, 255})
		hp := int(float64(100)*c.Health + 0.5)
		drawText(screen, "HP "+itoa(hp)+"  SPD x"+fmtF2(c.Speed), cx+12, cy+94, 1.0, color.RGBA{170, 170, 190, 255})
	}
	drawTextCentered(screen, "CLICK OR PRESS 1-0 TO PICK", SCRW/2, 620, 1.4, color.RGBA{120, 120, 140, 255})
}
