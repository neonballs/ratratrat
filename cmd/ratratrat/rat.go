package main

import "math"

func shade(c [3]byte, f float64) [3]byte {
	return [3]byte{
		byte(clamp(float64(c[0])*f, 0, 255)),
		byte(clamp(float64(c[1])*f, 0, 255)),
		byte(clamp(float64(c[2])*f, 0, 255)),
	}
}

// drawRotBox draws an oriented box: hf along facing, hl to the right, hu up.
// ratRoll is the roll applied to the rat's parts while drawing (0 normally,
// set by drawRat while wall running so the legs touch the wall).
var ratRoll float64

func drawRotBox(cam *Camera, c Vec3, hf, hl, hu, yaw float64, col [3]byte) {
	drawRotBoxTexRoll(cam, c, hf, hl, hu, yaw, ratRoll, solidTex(col))
}

// drawRotBoxTex draws an oriented box using an explicit texture.
func drawRotBoxTex(cam *Camera, c Vec3, hf, hl, hu, yaw float64, tex *Texture) {
	drawRotBoxTexRoll(cam, c, hf, hl, hu, yaw, 0, tex)
}

// drawRotBoxTexRoll is drawRotBoxTex with a roll around the forward axis
// (used so a wall-running rat's legs touch the wall).
func drawRotBoxTexRoll(cam *Camera, c Vec3, hf, hl, hu, yaw, roll float64, tex *Texture) {
	cy, sy := math.Cos(yaw), math.Sin(yaw)
	fwd := V3(cy, sy, 0)
	lat := V3(sy, -cy, 0)
	up := V3(0, 0, 1)
	if roll != 0 {
		cr, sr := math.Cos(roll), math.Sin(roll)
		l0, u0 := lat, up
		lat = l0.Mul(cr).Add(u0.Mul(sr))
		up = u0.Mul(cr).Sub(l0.Mul(sr))
	}
	corner := func(sf, sl, su float64) Vec3 {
		return c.Add(fwd.Mul(sf * hf)).Add(lat.Mul(sl * hl)).Add(up.Mul(su * hu))
	}
	type faceDef struct {
		n Vec3
		p [4]Vec3
	}
	faces := []faceDef{
		{fwd, [4]Vec3{corner(1, -1, -1), corner(1, 1, -1), corner(1, 1, 1), corner(1, -1, 1)}},
		{fwd.Mul(-1), [4]Vec3{corner(-1, 1, -1), corner(-1, -1, -1), corner(-1, -1, 1), corner(-1, 1, 1)}},
		{lat, [4]Vec3{corner(1, 1, -1), corner(-1, 1, -1), corner(-1, 1, 1), corner(1, 1, 1)}},
		{lat.Mul(-1), [4]Vec3{corner(-1, -1, -1), corner(1, -1, -1), corner(1, -1, 1), corner(-1, -1, 1)}},
		{up, [4]Vec3{corner(-1, -1, 1), corner(1, -1, 1), corner(1, 1, 1), corner(-1, 1, 1)}},
		{up.Mul(-1), [4]Vec3{corner(-1, 1, -1), corner(1, 1, -1), corner(1, -1, -1), corner(-1, -1, -1)}},
	}
	uvs := [4][2]float64{{0, 0}, {1, 0}, {1, 1}, {0, 1}}
	for _, f := range faces {
		var fc Vec3
		for _, p := range f.p {
			fc = fc.Add(p)
		}
		fc = fc.Mul(0.25)
		if f.n.Dot(cam.Pos.Sub(fc)) <= 0 {
			continue
		}
		// flat per-face light from the sun, slightly lifted so actors read
		l := 0.42 + 0.58*math.Max(0, f.n.Dot(SunDir))
		drawQuad(cam, f.p, uvs, tex, [4]float64{l, l, l, l})
	}
}

// drawRat draws a low-poly rat. Local coords: f forward, l lateral (+right), u up.
func drawRat(cam *Camera, a *Actor, flash bool, skin [3]byte, collar [3]byte) {
	base := skin
	if flash {
		base = [3]byte{255, 255, 255}
	}
	body := shade(base, 0.92)
	dark := shade(base, 0.58)
	light := shade(base, 1.22)
	pink := [3]byte{214, 132, 140}
	eye := [3]byte{255, 70, 60}
	if flash {
		collar = [3]byte{255, 255, 255}
	}

	y := a.Yaw
	p := a.Pos
	// sliding squashes the whole model flat (and spreads it sideways) so it
	// reads as a pancake with thickness
	squash := 1.0
	spread := 1.0
	if a.Sliding {
		squash = SLIDE_HEIGHT / PH
		spread = SLIDE_RADIUS / PR
	}
	roll := a.WallRoll
	ratRoll = roll
	cr, sr := 1.0, 0.0
	if roll != 0 {
		cr, sr = math.Cos(roll), math.Sin(roll)
	}
	at := func(f, l, u float64) Vec3 {
		cy, sy := math.Cos(y), math.Sin(y)
		// roll around the forward axis: legs point at the wall
		l2 := l*cr - u*sr
		u2 := l*sr + u*cr
		return V3(p.X+f*cy+l2*spread*sy, p.Y+f*sy-l2*spread*cy, p.Z+u2*squash)
	}

	// legs (four stubby blocks)
	for _, sf := range []float64{0.34, -0.36} {
		for _, sl := range []float64{0.22, -0.22} {
			drawRotBox(cam, at(sf, sl, 0.12), 0.10, 0.09, 0.12, y, dark)
		}
	}
	// main body
	drawRotBox(cam, at(0, 0, 0.44), 0.52, 0.30, 0.28, y, body)
	// belly (bottom sits just above the body's underside: no coplanar faces)
	drawRotBox(cam, at(0.02, 0, 0.275), 0.42, 0.22, 0.095, y, light)
	// rump (top sits just below the body's top: no coplanar faces)
	drawRotBox(cam, at(-0.46, 0, 0.455), 0.24, 0.27, 0.25, y, dark)
	// head
	drawRotBox(cam, at(0.56, 0, 0.60), 0.24, 0.22, 0.22, y, body)
	// snout
	drawRotBox(cam, at(0.84, 0, 0.52), 0.16, 0.13, 0.12, y, pink)
	// nose tip
	drawRotBox(cam, at(1.0, 0, 0.52), 0.05, 0.05, 0.05, y, dark)
	// ears
	drawRotBox(cam, at(0.50, 0.20, 0.86), 0.09, 0.09, 0.12, y, pink)
	drawRotBox(cam, at(0.50, -0.20, 0.86), 0.09, 0.09, 0.12, y, pink)
	// collar band around the neck (player-chosen colour): a chunky ring that
	// protrudes past the body silhouette so it is actually visible
	ctex := solidTexRaw(collar)
	drawRotBoxTex(cam, at(0.24, 0, 0.58), 0.10, 0.40, 0.24, y, ctex)
	drawRotBoxTex(cam, at(0.24, 0, 0.34), 0.09, 0.37, 0.06, y, ctex)
	// eyes
	drawRotBox(cam, at(0.70, 0.235, 0.66), 0.04, 0.035, 0.045, y, eye)
	drawRotBox(cam, at(0.70, -0.235, 0.66), 0.04, 0.035, 0.045, y, eye)
	// tail (three tapering segments)
	drawRotBox(cam, at(-0.84, 0, 0.52), 0.18, 0.06, 0.06, y, pink)
	drawRotBox(cam, at(-1.12, 0.04, 0.58), 0.16, 0.05, 0.05, y, pink)
	drawRotBox(cam, at(-1.38, 0.12, 0.66), 0.14, 0.04, 0.04, y, pink)
	ratRoll = 0
}

// projectPoint projects a world point to screen pixels. ok=false if behind camera.
func projectPoint(cam *Camera, p Vec3) (float64, float64, bool) {
	c := cam.ToCam(p)
	if c.Z < 0.12 {
		return 0, 0, false
	}
	invz := 1 / c.Z
	return float64(SW)/2 + c.X*cam.Focal*invz, float64(SH)/2 - c.Y*cam.Focal*invz, true
}

// fillRectFB fills a rectangle in the software framebuffer.
func fillRectFB(x, y, w, h int, c [3]byte) {
	for yy := y; yy < y+h; yy++ {
		if yy < 0 || yy >= SH {
			continue
		}
		for xx := x; xx < x+w; xx++ {
			if xx < 0 || xx >= SW {
				continue
			}
			i := (yy*SW + xx) * 4
			fb[i] = c[0]
			fb[i+1] = c[1]
			fb[i+2] = c[2]
		}
	}
}
