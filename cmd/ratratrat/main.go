package main

import (
	"math"
	"math/rand"
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	rr "ratratrat"
)

const (
	SCRW = 1280
	SCRH = 720
)

var sunDir = V3(0.35, 0.45, 0.82).Norm()

func lightLevel(n Vec3) int {
	d := n.Dot(sunDir)
	if d < 0 {
		d = 0
	}
	b := 0.52 + 0.48*d
	l := int(b * 15)
	if l < 1 {
		l = 1
	}
	if l > 15 {
		l = 15
	}
	return l
}

func drawBox(cam *Camera, b Box) {
	tex := textures[b.Tex]
	if tex == nil {
		return
	}
	x0, y0, z0 := b.Min.X, b.Min.Y, b.Min.Z
	x1, y1, z1 := b.Max.X, b.Max.Y, b.Max.Z

	// UVs per face, matching Box.FaceCorners winding
	uvs := [6][4][2]float64{
		{{y0 / 2, z0 / 2}, {y1 / 2, z0 / 2}, {y1 / 2, z1 / 2}, {y0 / 2, z1 / 2}},
		{{y0 / 2, z0 / 2}, {y0 / 2, z1 / 2}, {y1 / 2, z1 / 2}, {y1 / 2, z0 / 2}},
		{{x0 / 2, z0 / 2}, {x0 / 2, z1 / 2}, {x1 / 2, z1 / 2}, {x1 / 2, z0 / 2}},
		{{x0 / 2, z0 / 2}, {x1 / 2, z0 / 2}, {x1 / 2, z1 / 2}, {x0 / 2, z1 / 2}},
		{{x0 / 2, y0 / 2}, {x1 / 2, y0 / 2}, {x1 / 2, y1 / 2}, {x0 / 2, y1 / 2}},
		{{x0 / 2, y0 / 2}, {x0 / 2, y1 / 2}, {x1 / 2, y1 / 2}, {x1 / 2, y0 / 2}},
	}
	for i := 0; i < 6; i++ {
		p := b.FaceCorners(i)
		var n Vec3
		switch i {
		case 0:
			n = V3(-1, 0, 0)
		case 1:
			n = V3(1, 0, 0)
		case 2:
			n = V3(0, -1, 0)
		case 3:
			n = V3(0, 1, 0)
		case 4:
			n = V3(0, 0, -1)
		default:
			n = V3(0, 0, 1)
		}
		cx := (p[0].X + p[1].X + p[2].X + p[3].X) / 4
		cy := (p[0].Y + p[1].Y + p[2].Y + p[3].Y) / 4
		cz := (p[0].Z + p[1].Z + p[2].Z + p[3].Z) / 4
		if n.Dot(cam.Pos.Sub(V3(cx, cy, cz))) <= 0 {
			continue
		}
		// draw the face as a grid of quads so the baked light can vary across it
		nx, ny := b.LNX[i], b.LNY[i]
		grid := b.L[i]
		if nx < 1 || ny < 1 || len(grid) == 0 {
			drawQuad(cam, p, uvs[i], tex, [4]float64{1, 1, 1, 1})
			continue
		}
		e1 := p[1].Sub(p[0])
		e2 := p[3].Sub(p[0])
		uv := uvs[i]
		du := [2]float64{uv[1][0] - uv[0][0], uv[1][1] - uv[0][1]}
		dv := [2]float64{uv[3][0] - uv[0][0], uv[3][1] - uv[0][1]}
		pt := func(iu, iv int) Vec3 {
			return p[0].Add(e1.Mul(float64(iu) / float64(nx))).Add(e2.Mul(float64(iv) / float64(ny)))
		}
		uvAt := func(iu, iv int) [2]float64 {
			fu := float64(iu) / float64(nx)
			fv := float64(iv) / float64(ny)
			return [2]float64{uv[0][0] + du[0]*fu + dv[0]*fv, uv[0][1] + du[1]*fu + dv[1]*fv}
		}
		lat := func(iu, iv int) float64 { return grid[iv*(nx+1)+iu] }
		for j := 0; j < ny; j++ {
			for k := 0; k < nx; k++ {
				q := [4]Vec3{pt(k, j), pt(k+1, j), pt(k+1, j+1), pt(k, j+1)}
				quv := [4][2]float64{uvAt(k, j), uvAt(k+1, j), uvAt(k+1, j+1), uvAt(k, j+1)}
				ql := [4]float64{lat(k, j), lat(k+1, j), lat(k+1, j+1), lat(k, j+1)}
				drawQuad(cam, q, quv, tex, ql)
			}
		}
	}
}

var solidCache = map[[3]byte]*Texture{}
var solidRawCache = map[[3]byte]*Texture{}

// solidTexRaw is solidTex without palette quantisation (exact colour).
func solidTexRaw(c [3]byte) *Texture {
	if t, ok := solidRawCache[c]; ok {
		return t
	}
	t := &Texture{}
	for i := 0; i < TS*TS; i++ {
		t.Base[i*3+0] = c[0]
		t.Base[i*3+1] = c[1]
		t.Base[i*3+2] = c[2]
	}
	t.buildRaw()
	solidRawCache[c] = t
	return t
}

func solidTex(c [3]byte) *Texture {
	if t, ok := solidCache[c]; ok {
		return t
	}
	t := &Texture{}
	for i := 0; i < TS*TS; i++ {
		v := 1.0
		if ((i/TS)+(i%TS))%2 == 0 {
			v = 0.88
		}
		t.Base[i*3+0] = byte(float64(c[0]) * v)
		t.Base[i*3+1] = byte(float64(c[1]) * v)
		t.Base[i*3+2] = byte(float64(c[2]) * v)
	}
	t.build()
	solidCache[c] = t
	return t
}

func drawSprite(cam *Camera, p Vec3, size float64, col [3]byte) {
	cc := cam.ToCam(p)
	if cc.Z < 0.1 {
		return
	}
	invz := 1 / cc.Z
	sx := float64(SW)/2 + cc.X*cam.Focal*invz
	sy := float64(SH)/2 - cc.Y*cam.Focal*invz
	px := size * cam.Focal * invz
	if px < 0.6 {
		px = 0.6
	}
	x0 := int(sx - px/2)
	x1 := int(sx + px/2)
	y0 := int(sy - px/2)
	y1 := int(sy + px/2)
	depth := cc.Z
	f := fogAt(depth)
	r := byte(float64(col[0])*(1-f) + float64(fogColor[0])*f)
	g := byte(float64(col[1])*(1-f) + float64(fogColor[1])*f)
	bl := byte(float64(col[2])*(1-f) + float64(fogColor[2])*f)
	for y := y0; y <= y1; y++ {
		if y < 0 || y >= SH {
			continue
		}
		for x := x0; x <= x1; x++ {
			if x < 0 || x >= SW {
				continue
			}
			idx := y*SW + x
			if depth >= zbuf[idx] {
				continue
			}
			zbuf[idx] = depth
			fb[idx*4+0] = r
			fb[idx*4+1] = g
			fb[idx*4+2] = bl
		}
	}
}

var glowLUT [1024]float64
var glowLUTOnce bool

func initGlowLUT() {
	if glowLUTOnce {
		return
	}
	glowLUTOnce = true
	for i := 0; i < 1024; i++ {
		t := float64(i) / 1023.0
		v := math.Exp(-t*4.5) - math.Exp(-4.5)
		if v < 0 {
			v = 0
		}
		glowLUT[i] = v
	}
}

// drawSmoke draws a soft, occlusion-aware smoke puff: it alpha-blends the
// framebuffer toward the smoke colour with a radial falloff (unlike drawGlow
// which is additive and blows out to flat white on bright backgrounds).
func drawSmoke(cam *Camera, p Vec3, size float64, col [3]byte, alpha float64) {
	cc := cam.ToCam(p)
	if cc.Z < 0.2 {
		return
	}
	invz := 1 / cc.Z
	sx := float64(SW)/2 + cc.X*cam.Focal*invz
	sy := float64(SH)/2 - cc.Y*cam.Focal*invz
	px := size * cam.Focal * invz
	if px < 2 {
		px = 2
	}
	if px > float64(SW)*1.5 {
		px = float64(SW) * 1.5
	}
	r := px * 0.5
	x0, x1 := int(sx-r), int(sx+r)
	y0, y1 := int(sy-r), int(sy+r)
	depth := cc.Z
	f := fogAt(depth)
	if f > 0.95 {
		return
	}
	k := alpha * (1 - f)
	if k <= 0.01 {
		return
	}
	invR := 1 / r
	for y := y0; y <= y1; y++ {
		if y < 0 || y >= SH {
			continue
		}
		dy := (float64(y) - sy) * invR
		for x := x0; x <= x1; x++ {
			if x < 0 || x >= SW {
				continue
			}
			dx := (float64(x) - sx) * invR
			d2 := dx*dx + dy*dy
			if d2 >= 1 {
				continue
			}
			idx := y*SW + x
			if zbuf[idx] < depth-0.05 {
				continue // behind geometry
			}
			// chunky, pixel-art smoke: a flat core with a short rim, quantized
			// into a few bands so it matches the low-poly look (no soft blur)
			g := (1 - d2) * 3.2
			if g > 1 {
				g = 1
			}
			if g < 0 {
				continue
			}
			// quantize to 4 steps
			g = math.Floor(g*4+0.5) / 4
			if g <= 0 {
				continue
			}
			a := g * k
			if a > 0.96 {
				a = 0.96
			}
			o := idx * 4
			fb[o] = clampByte(float64(fb[o])*(1-a) + float64(col[0])*a)
			fb[o+1] = clampByte(float64(fb[o+1])*(1-a) + float64(col[1])*a)
			fb[o+2] = clampByte(float64(fb[o+2])*(1-a) + float64(col[2])*a)
		}
	}
}

// drawGlow draws a soft radial additive glow at a world point.
//
// It is occlusion-aware: each pixel is only lit if the geometry already
// rendered there is not closer than the glow's own depth, so a glow behind
// a wall does not show through it. The falloff is a smooth gaussian that
// reaches zero at the edge of the sprite, so there is no square cutoff.
func drawGlow(cam *Camera, p Vec3, size float64, col [3]byte, strength float64) {
	initGlowLUT()
	cc := cam.ToCam(p)
	if cc.Z < 0.2 {
		return
	}
	invz := 1 / cc.Z
	sx := float64(SW)/2 + cc.X*cam.Focal*invz
	sy := float64(SH)/2 - cc.Y*cam.Focal*invz
	px := size * cam.Focal * invz
	if px < 2 {
		px = 2
	}
	if px > float64(SW)*1.2 {
		px = float64(SW) * 1.2
	}
	r := px * 0.5
	x0 := int(sx - r)
	x1 := int(sx + r)
	y0 := int(sy - r)
	y1 := int(sy + r)
	depth := cc.Z
	f := fogAt(depth)
	if f > 0.95 {
		return
	}
	k := strength * (1 - f)
	if k <= 0.01 {
		return
	}
	// parallel over screen rows (the glow can cover a large part of the frame)
	gy0, gy1 := y0, y1
	gx0, gx1 := x0, x1
	if gy0 < 0 {
		gy0 = 0
	}
	if gx0 < 0 {
		gx0 = 0
	}
	if gy1 >= SH {
		gy1 = SH - 1
	}
	if gx1 >= SW {
		gx1 = SW - 1
	}
	if gy0 > gy1 || gx0 > gx1 {
		return
	}
	invR := 1 / r
	parallelFor(func(band, bands int) {
		b0 := gy0 + band*(gy1-gy0+1)/bands
		b1 := gy0 + (band+1)*(gy1-gy0+1)/bands
		for y := b0; y < b1; y++ {
			dy := (float64(y) - sy) * invR
			dy2 := dy * dy
			row := y * SW
			for x := gx0; x <= gx1; x++ {
				dx := (float64(x) - sx) * invR
				d2 := dx*dx + dy2
				if d2 >= 1 {
					continue
				}
				idx := row + x
				if zbuf[idx] < depth-0.05 {
					continue
				}
				g := glowLUT[int(d2*1023)]
				if g <= 0 {
					continue
				}
				g *= k
				o := idx * 4
				fb[o] = clampByte(float64(fb[o]) + float64(col[0])*g)
				fb[o+1] = clampByte(float64(fb[o+1]) + float64(col[1])*g)
				fb[o+2] = clampByte(float64(fb[o+2]) + float64(col[2])*g)
			}
		}
	})
}

func drawLine3D(cam *Camera, a, b Vec3, col [3]byte) {
	ca := cam.ToCam(a)
	cb := cam.ToCam(b)
	if ca.Z < 0.1 && cb.Z < 0.1 {
		return
	}
	if ca.Z < 0.1 {
		t := (0.1 - ca.Z) / (cb.Z - ca.Z)
		ca = Vec3{X: lerp(ca.X, cb.X, t), Y: lerp(ca.Y, cb.Y, t), Z: 0.1}
	}
	if cb.Z < 0.1 {
		t := (0.1 - cb.Z) / (ca.Z - cb.Z)
		cb = Vec3{X: lerp(ca.X, cb.X, t), Y: lerp(ca.Y, cb.Y, t), Z: 0.1}
	}
	ia, ib := 1/ca.Z, 1/cb.Z
	ax := float64(SW)/2 + ca.X*cam.Focal*ia
	ay := float64(SH)/2 - ca.Y*cam.Focal*ia
	bx := float64(SW)/2 + cb.X*cam.Focal*ib
	by := float64(SH)/2 - cb.Y*cam.Focal*ib
	// depth-tested so beams are hidden by walls
	drawLine3DDepth(int(ax), int(ay), int(bx), int(by), ca.Z, cb.Z, col)
}

// drawLine3DDepth is a Bresenham line that respects the z-buffer: the depth
// is interpolated in 1/z space (as the perspective-correct rasterizer does)
// and each pixel is only drawn if it is in front of what is already there.
func drawLine3DDepth(x0, y0, x1, y1 int, z0, z1 float64, col [3]byte) {
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	steps := dx
	if dy > steps {
		steps = dy
	}
	if steps < 1 {
		steps = 1
	}
	inv0, inv1 := 1/z0, 1/z1
	err := dx - dy
	step := 0
	for {
		t := float64(step) / float64(steps)
		depth := 1 / (inv0 + (inv1-inv0)*t)
		if x0 >= 0 && x0 < SW && y0 >= 0 && y0 < SH {
			idx := y0*SW + x0
			if depth <= zbuf[idx]+0.02 {
				o := idx * 4
				fb[o] = col[0]
				fb[o+1] = col[1]
				fb[o+2] = col[2]
			}
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
		step++
	}
}

func drawLine2D(x0, y0, x1, y1 int, col [3]byte) {
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx - dy
	for {
		if x0 >= 0 && x0 < SW && y0 >= 0 && y0 < SH {
			i := (y0*SW + x0) * 4
			fb[i] = col[0]
			fb[i+1] = col[1]
			fb[i+2] = col[2]
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

var (
	screenImg *ebiten.Image
	rng       = rand.New(rand.NewSource(12345))
)

func main() {
	loadSettings()
	syncMenuFromSettings()
	applyResolution()
	for _, a := range os.Args[1:] {
		if a == "-fpslog" {
			fpsLog = true
		}
	}
	if len(os.Args) > 1 && os.Args[1] == "-bench" {
		benchRender(900)
		return
	}
	if len(os.Args) > 2 && os.Args[1] == "-shot" {
		mode := rr.MODE_DM
		switch os.Args[2] {
		case "ctf":
			mode = rr.MODE_CTF
		case "waves":
			mode = rr.MODE_WAVES
		case "tdm":
			mode = rr.MODE_TDM
		case "defuse":
			mode = rr.MODE_DEFUSE
		}
		out := "/tmp/ratratrat_shot.png"
		if len(os.Args) > 3 {
			out = os.Args[3]
		}
		mapName := ""
		if len(os.Args) > 4 {
			mapName = os.Args[4]
		}
		headlessShotOn(out, mode, mapName, 40)
		return
	}
	initFog()
	buildTextures()
	initSFX()
	screenImg = ebiten.NewImage(SW, SH)
	ebiten.SetWindowSize(SCRW, SCRH)
	ebiten.SetWindowTitle("RATRATRAT")
	// Run the simulation/input at 120 Hz: mouse look and key presses are
	// sampled twice per display frame, which halves input latency.
	ebiten.SetTPS(120)
	// every frame is fully redrawn by the software renderer, so the
	// automatic screen clear is wasted GPU work
	ebiten.SetScreenClearedEveryFrame(false)
	err := ebiten.RunGame(&App{})
	// always persist settings on the way out
	saveSettings()
	if err != nil {
		panic(err)
	}
}
