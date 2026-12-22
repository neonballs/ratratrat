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

	z := clamp(zoomAmount, 0, 1)
	// zoomed: the gun gets wider (closer to the eye) and pushed further down
	wScale := 1 + 0.85*z

	cx := float64(SCRW)/2 + math.Sin(g.Time*1.9)*4 // gentle sway
	tipY := float64(SCRH)*0.5 + 110 + z*95         // barrel tip, below crosshair
	botY := float64(SCRH) + 20 + rec*30 + z*120    // runs off the bottom edge

	// trap draws a width-scaled vertical trapezoid centred on cx
	trap := func(yTop, yBot, wTop, wBot float64, c color.RGBA) {
		fillTrap(screen, cx, yTop, yBot, wTop*wScale, wBot*wScale, c)
	}

	metal := color.RGBA{104, 110, 128, 255}
	metalDark := color.RGBA{54, 58, 72, 255}
	metalLite := color.RGBA{156, 164, 188, 255}

	switch p.Weapon {
	case W_RAIL:
		trap(tipY, botY, 22, 82, metal)
		trap(tipY, tipY+70, 8, 22, metalDark)
		trap(tipY+6, botY-40, 2, 6, color.RGBA{110, 240, 170, 255})
		trap(botY-34, botY, 56, 104, metalDark)
		drawMuzzle(screen, int(cx), int(tipY), p.Muzzle, color.RGBA{140, 255, 190, 255})

	case W_SHOTGUN:
		trap(tipY, botY, 26, 92, metal)
		trap(tipY, tipY+70, 10, 26, metalDark)
		fillRect(screen, int(cx-9*wScale), int(tipY-2), int(7*wScale), 10, color.RGBA{16, 16, 22, 255})
		fillRect(screen, int(cx+2*wScale), int(tipY-2), int(7*wScale), 10, color.RGBA{16, 16, 22, 255})
		trap(botY-34, botY, 60, 110, metalDark)
		drawMuzzle(screen, int(cx), int(tipY), p.Muzzle, color.RGBA{255, 210, 120, 255})

	case W_MGUN, W_AR:
		trap(tipY+70, botY, 20, 74, metal)
		trap(tipY, tipY+70, 4, 16, metalLite)
		trap(botY-34, botY, 56, 100, metalDark)
		drawMuzzle(screen, int(cx), int(tipY), p.Muzzle, color.RGBA{255, 235, 150, 255})

	case W_KNIFE:
		// diagonal blade with a crossguard, sweeping left on a swing
		sweep := rec * 120 // recoil drives the slash
		bladeX := cx + 60 - sweep
		// blade: stepped diagonal from the guard up-left
		for i := 0; i < 26; i++ {
			t := float64(i) / 25.0
			bx := bladeX - t*90
			by := botY - 60 - t*150
			w := 10 - t*6
			fillRect(screen, int(bx-w/2), int(by), int(w), 8, metalLite)
		}
		// crossguard
		fillRect(screen, int(bladeX-26), int(botY-66), 62, 10, metalDark)
		// grip
		fillRect(screen, int(bladeX-8), int(botY-58), 22, 60, color.RGBA{74, 50, 36, 255})
		if p.Muzzle > 0 {
			// slash flash at the blade tip
			drawMuzzle(screen, int(bladeX-90), int(botY-210), p.Muzzle, color.RGBA{255, 245, 220, 255})
		}

	case W_KNIVES:
		// throwing knife: a short blade held low
		trap(tipY+60, botY-30, 4, 12, metalLite)
		trap(botY-30, botY, 16, 34, metalDark)

	case W_DBLBARREL:
		trap(tipY, botY, 34, 104, metal)
		trap(tipY, tipY+80, 14, 36, metalDark)
		fillRect(screen, int(cx-16*wScale), int(tipY-2), int(10*wScale), 12, color.RGBA{16, 16, 22, 255})
		fillRect(screen, int(cx+6*wScale), int(tipY-2), int(10*wScale), 12, color.RGBA{16, 16, 22, 255})
		trap(botY-34, botY, 66, 116, metalDark)
		drawMuzzle(screen, int(cx), int(tipY), p.Muzzle, color.RGBA{255, 210, 120, 255})

	case W_ROCKET, W_STICKY, W_MOLOTOV:
		// fat tube
		trap(tipY, botY, 30, 96, metalDark)
		trap(tipY+4, tipY+80, 18, 40, metal)
		fillRect(screen, int(cx-18*wScale), int(tipY-4), int(36*wScale), 8, color.RGBA{16, 16, 22, 255})
		trap(botY-34, botY, 60, 110, metalDark)
		drawMuzzle(screen, int(cx), int(tipY), p.Muzzle, color.RGBA{255, 170, 80, 255})

	case W_BOW:
		// thin bow limbs
		trap(tipY, botY-20, 2, 10, metalLite)
		trap(botY-20, botY, 14, 34, metalDark)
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
