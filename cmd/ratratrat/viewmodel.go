package main

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// The first-person weapon, Quake style: centred at the bottom of the screen,
// seen from behind, pointing away from you down the barrel.
//
// Everything is drawn as vertical trapezoids that narrow toward a vanishing
// point just above the centre of the screen, which gives the "line looking"
// converging perspective.

// fillTrap draws a vertical trapezoid centred on cx: half-width wTop at yTop
// widening to wBot at yBot. (w values are full widths.)
func fillTrap(screen *ebiten.Image, cx float64, yTop, yBot float64, wTop, wBot float64, c color.RGBA) {
	if yBot <= yTop {
		return
	}
	for y := int(yTop); y < int(yBot); y++ {
		t := (float64(y) - yTop) / (yBot - yTop)
		w := wTop + (wBot-wTop)*t
		fillRect(screen, int(cx-w/2), y, int(w)+1, 1, c)
	}
}

// fillTrapOff is fillTrap with the trapezoid offset sideways (for twin rails).
func fillTrapOff(screen *ebiten.Image, cx, yTop, yBot, wTop, wBot float64, c color.RGBA) {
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

	// vanishing point: the muzzle aims just under the crosshair
	cx := float64(SCRW) / 2
	vpY := float64(SCRH)*0.5 + 40
	// how far the gun is pushed toward the viewer on recoil
	recShift := rec * 46

	// idle sway
	sway := math.Sin(g.Time*1.9) * 5
	cx += sway

	bottom := float64(SCRH) + 30 + recShift // weapon extends off the bottom edge
	top := vpY + 26 + rec*18                // barrel tip

	metal := color.RGBA{96, 102, 122, 255}
	metalDark := color.RGBA{48, 52, 66, 255}
	metalLite := color.RGBA{150, 158, 182, 255}
	grip := color.RGBA{74, 50, 36, 255}

	switch p.Weapon {
	case W_RAIL:
		// --- instagib rail gun: twin rails with an energy core between them ---
		// dark housing at the base
		fillTrap(screen, cx, vpY+150, bottom, 170, 400, metalDark)
		fillTrap(screen, cx, vpY+170, bottom, 120, 320, metal)
		// energy core (bright strip down the middle)
		fillTrap(screen, cx, top+30, vpY+180, 5, 34, color.RGBA{80, 200, 140, 255})
		fillTrap(screen, cx, top+30, vpY+180, 2, 14, color.RGBA{200, 255, 225, 255})
		// twin rails either side, converging on the vanishing point
		fillTrapOff(screen, cx-34, top, bottom, 5, 46, metal)
		fillTrapOff(screen, cx+34, top, bottom, 5, 46, metal)
		fillTrapOff(screen, cx-34, top, bottom, 2, 16, metalLite)
		fillTrapOff(screen, cx+34, top, bottom, 2, 16, metalLite)
		// muzzle blocks
		fillRect(screen, int(cx-16), int(top-6), 32, 16, metalDark)
		fillRect(screen, int(cx-10), int(top-2), 20, 6, metalLite)
		drawMuzzle(screen, int(cx), int(top), p.Muzzle, color.RGBA{140, 255, 190, 255})

	case W_SHOTGUN:
		// --- pump shotgun: two fat barrels side by side ---
		fillTrap(screen, cx, vpY+120, bottom, 230, 460, metalDark)
		fillTrapOff(screen, cx-52, top+10, bottom, 22, 96, metal)
		fillTrapOff(screen, cx+52, top+10, bottom, 22, 96, metal)
		fillTrapOff(screen, cx-52, top+10, bottom, 8, 34, metalLite)
		fillTrapOff(screen, cx+52, top+10, bottom, 8, 34, metalLite)
		// dark bore holes at the far end
		fillRect(screen, int(cx-52-9), int(top+8), 18, 14, color.RGBA{18, 18, 24, 255})
		fillRect(screen, int(cx+52-9), int(top+8), 18, 14, color.RGBA{18, 18, 24, 255})
		// pump grip across the middle
		fillRect(screen, int(cx-120), int(vpY+230), 240, 30, grip)
		drawMuzzle(screen, int(cx-52), int(top+12), p.Muzzle, color.RGBA{255, 210, 120, 255})
		drawMuzzle(screen, int(cx+52), int(top+12), p.Muzzle, color.RGBA{255, 210, 120, 255})

	case W_MGUN:
		// --- machine gun: single barrel inside a boxy shroud ---
		fillTrap(screen, cx, vpY+110, bottom, 150, 360, metalDark)
		fillTrap(screen, cx, vpY+130, bottom, 100, 270, metal)
		// barrel
		fillTrap(screen, cx, top+6, vpY+140, 9, 44, metalDark)
		fillTrap(screen, cx, top+6, vpY+140, 3, 14, metalLite)
		// cooling slots down the shroud
		for i := 0; i < 5; i++ {
			yy := vpY + 150 + float64(i)*38
			fillRect(screen, int(cx-60-float64(i)*14), int(yy), int(120+float64(i)*28), 10, color.RGBA{20, 20, 28, 255})
		}
		// front sight
		fillRect(screen, int(cx-4), int(top-14), 8, 18, metalLite)
		drawMuzzle(screen, int(cx), int(top), p.Muzzle, color.RGBA{255, 235, 150, 255})
	}

	// cooldown strip for the instagib, on the housing
	if p.Weapon == W_RAIL && p.Cool[W_RAIL] > 0 {
		frac := 1 - p.Cool[W_RAIL]/weapons[W_RAIL].CD
		fillRect(screen, int(cx-90), int(vpY+300), 180, 8, color.RGBA{20, 20, 30, 230})
		fillRect(screen, int(cx-90), int(vpY+300), int(180*frac), 8, color.RGBA{120, 255, 170, 255})
	}
}

// drawMuzzle draws a star flash at the barrel tip while muzzle time remains.
func drawMuzzle(screen *ebiten.Image, x, y int, t float64, c color.RGBA) {
	if t <= 0 {
		return
	}
	k := clamp(t/0.14, 0, 1)
	size := int(26 + 40*k)
	// core
	fillRect(screen, x-5, y-5, 10, 10, color.RGBA{255, 255, 255, 255})
	// cross flare
	fillRect(screen, x-size, y-2, size*2, 4, c)
	fillRect(screen, x-2, y-size, 4, size*2, c)
	// diagonal spikes
	for i := 0; i < size/2; i++ {
		fillRect(screen, x+i, y+i, 3, 3, c)
		fillRect(screen, x-i, y+i, 3, 3, c)
		fillRect(screen, x+i, y-i, 3, 3, c)
		fillRect(screen, x-i, y-i, 3, 3, c)
	}
	// soft glow
	glowA := byte(clamp(k*90, 0, 90))
	fillRect(screen, x-size/2, y-size/2, size, size, color.RGBA{c.R, c.G, c.B, glowA})
}
