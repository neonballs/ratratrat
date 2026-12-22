package main

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Class pick overlay for class mode: shown at the start of a game and while
// dead (pick the class you respawn as).

var (
	classPickOpen bool
	classPickPause bool // was the game paused when the overlay opened
	classHover    = -1
)

func openClassPick(pause bool) {
	classPickOpen = true
	classPickPause = pause
	classHover = -1
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
}

func closeClassPick() {
	classPickOpen = false
	if classPickPause {
		classPickPause = false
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
	totalW := classCols*classBW + (classCols-1)*classGapX
	return (SCRW - totalW) / 2, 190
}

func updateClassPick() {
	if gameInst == nil {
		classPickOpen = false
		return
	}
	g := gameInst
	p := g.Player

	mx, my := ebiten.CursorPosition()
	x0, y0 := classPickLayout()
	classHover = -1
	for i := range Classes {
		cx := x0 + (i%classCols)*(classBW+classGapX)
		cy := y0 + (i/classCols)*(classBH+classGapY)
		if mx >= cx && mx < cx+classBW && my >= cy && my < cy+classBH {
			classHover = i
		}
	}

	pick := func(idx int) {
		if idx < 0 || idx >= len(Classes) {
			return
		}
		if p != nil {
			g.PickClass(p, idx)
		}
		closeClassPick()
	}

	// number keys: 1-9 then 0 for the 10th
	keys := []ebiten.Key{
		ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4, ebiten.Key5,
		ebiten.Key6, ebiten.Key7, ebiten.Key8, ebiten.Key9, ebiten.Key0,
	}
	for i, k := range keys {
		if i < len(Classes) && inpututil.IsKeyJustPressed(k) {
			pick(i)
			return
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) && classHover >= 0 {
		pick(classHover)
		return
	}
	// ESC only closes when not a mandatory start-of-game pick
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) && !classPickPause {
		closeClassPick()
	}
}

func drawClassPick(screen *ebiten.Image) {
	initUI()
	fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{8, 7, 16, 232})
	drawTextCenteredShadow(screen, "CHOOSE A CLASS", SCRW/2, 60, 4, color.RGBA{250, 240, 230, 255})
	sub := "KNIFE + YOUR CLASS WEAPON"
	if classPickPause {
		sub = "PICK YOUR CLASS TO START"
	} else {
		sub = "PICK YOUR CLASS TO RESPAWN"
	}
	drawTextCentered(screen, sub, SCRW/2, 130, 1.6, color.RGBA{170, 170, 190, 255})

	mx, my := ebiten.CursorPosition()
	x0, y0 := classPickLayout()
	for i, c := range Classes {
		cx := x0 + (i%classCols)*(classBW+classGapX)
		cy := y0 + (i/classCols)*(classBH+classGapY)
		hover := mx >= cx && mx < cx+classBW && my >= cy && my < cy+classBH
		selected := gameInst != nil && gameInst.Player != nil && gameInst.Player.Class == i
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
		drawTextShadow(screen, itoa(i+1), cx+12, cy+8, 2, colAccent)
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
