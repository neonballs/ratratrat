package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// First-person weapon: simple, centred, seen from behind, pointing away.
// A handful of flat shapes that taper toward the crosshair.

// fillTrap draws a vertical trapezoid centred on cx, full width wTop at yTop
// widening to wBot at yBot.
func fillTrap(screen *ebiten.Image, cx, yTop, yBot, wTop, wBot float64, c color.RGBA) {
	if yBot <= yTop {
		return
	}
	for y := int(yTop); y < int(yBot); y++ {
		t := (float64(y) - yTop) / (yBot - yTop)
		w := wTop + (wBot-wTop)*t
		fillRect(screen, int(cx-w/2), y, int(w)+1, 1, c)
	}
}

func drawViewModel(g *Game, screen *ebiten.Image) {
	p := g.Player
	if p == nil || !p.Alive {
		return
	}

	rec := clamp(p.Recoil, 0, 1)
	rec = rec * rec

	cx := float64(SCRW)/2 + math.Sin(g.Time*1.9)*4 // gentle sway
	tipY := float64(SCRH)*0.5 + 110                // barrel tip, below crosshair
	botY := float64(SCRH) + 20 + rec*30            // runs off the bottom edge

	metal := color.RGBA{104, 110, 128, 255}
	metalDark := color.RGBA{54, 58, 72, 255}
	metalLite := color.RGBA{156, 164, 188, 255}

	switch p.Weapon {
	case W_RAIL:
		// simple: two thin rails and a bright core line
		fillTrap(screen, cx-9, tipY, botY, 3, 12, metal)          // left rail
		fillTrap(screen, cx+9, tipY, botY, 3, 12, metal)          // right rail
		fillTrap(screen, cx, tipY+4, botY, 1, 5, color.RGBA{110, 240, 170, 255})
		fillTrap(screen, cx, botY-30, botY, 60, 110, metalDark)   // base block
		drawMuzzle(screen, int(cx), int(tipY), p.Muzzle, color.RGBA{140, 255, 190, 255})

	case W_SHOTGUN:
		// simple: one block, two bores
		fillTrap(screen, cx, tipY, botY, 26, 92, metal)
		fillTrap(screen, cx, tipY, tipY+70, 10, 26, metalDark)
		fillRect(screen, int(cx-9), int(tipY-2), 7, 10, color.RGBA{16, 16, 22, 255})
		fillRect(screen, int(cx+2), int(tipY-2), 7, 10, color.RGBA{16, 16, 22, 255})
		fillTrap(screen, cx, botY-34, botY, 60, 110, metalDark)
		drawMuzzle(screen, int(cx), int(tipY), p.Muzzle, color.RGBA{255, 210, 120, 255})

	case W_MGUN:
		// simple: one barrel, one block
		fillTrap(screen, cx, tipY, botY, 4, 14, metalLite)
		fillTrap(screen, cx, tipY+56, botY, 18, 78, metal)
		fillTrap(screen, cx, botY-28, botY, 62, 104, metalDark)
		drawMuzzle(screen, int(cx), int(tipY), p.Muzzle, color.RGBA{255, 235, 150, 255})
	}

	// instagib cooldown, a thin line under the weapon
	if p.Weapon == W_RAIL && p.Cool[W_RAIL] > 0 {
		frac := 1 - p.Cool[W_RAIL]/weapons[W_RAIL].CD
		fillRect(screen, int(cx-50), int(botY-58), 100, 4, color.RGBA{20, 20, 30, 220})
		fillRect(screen, int(cx-50), int(botY-58), int(100*frac), 4, color.RGBA{120, 255, 170, 255})
	}
}

// drawMuzzle draws a small star flash at the barrel tip.
func drawMuzzle(screen *ebiten.Image, x, y int, t float64, c color.RGBA) {
	if t <= 0 {
		return
	}
	k := clamp(t/0.14, 0, 1)
	size := int(12 + 22*k)
	fillRect(screen, x-3, y-3, 6, 6, color.RGBA{255, 255, 255, 255})
	fillRect(screen, x-size, y-1, size*2, 2, c)
	fillRect(screen, x-1, y-size, 2, size*2, c)
	for i := 0; i < size/2; i++ {
		fillRect(screen, x+i, y+i, 2, 2, c)
		fillRect(screen, x-i, y+i, 2, 2, c)
		fillRect(screen, x+i, y-i, 2, 2, c)
		fillRect(screen, x-i, y-i, 2, 2, c)
	}
}
