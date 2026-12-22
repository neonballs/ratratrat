package main

import (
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

	type face struct {
		n  Vec3
		p  [4]Vec3
		uv [4][2]float64
	}
	faces := [6]face{
		{V3(-1, 0, 0), [4]Vec3{{x0, y0, z0}, {x0, y1, z0}, {x0, y1, z1}, {x0, y0, z1}}, [4][2]float64{{y0 / 2, z0 / 2}, {y1 / 2, z0 / 2}, {y1 / 2, z1 / 2}, {y0 / 2, z1 / 2}}},
		{V3(1, 0, 0), [4]Vec3{{x1, y0, z0}, {x1, y0, z1}, {x1, y1, z1}, {x1, y1, z0}}, [4][2]float64{{y0 / 2, z0 / 2}, {y0 / 2, z1 / 2}, {y1 / 2, z1 / 2}, {y1 / 2, z0 / 2}}},
		{V3(0, -1, 0), [4]Vec3{{x0, y0, z0}, {x0, y0, z1}, {x1, y0, z1}, {x1, y0, z0}}, [4][2]float64{{x0 / 2, z0 / 2}, {x0 / 2, z1 / 2}, {x1 / 2, z1 / 2}, {x1 / 2, z0 / 2}}},
		{V3(0, 1, 0), [4]Vec3{{x0, y1, z0}, {x1, y1, z0}, {x1, y1, z1}, {x0, y1, z1}}, [4][2]float64{{x0 / 2, z0 / 2}, {x1 / 2, z0 / 2}, {x1 / 2, z1 / 2}, {x0 / 2, z1 / 2}}},
		{V3(0, 0, -1), [4]Vec3{{x0, y0, z0}, {x1, y0, z0}, {x1, y1, z0}, {x0, y1, z0}}, [4][2]float64{{x0 / 2, y0 / 2}, {x1 / 2, y0 / 2}, {x1 / 2, y1 / 2}, {x0 / 2, y1 / 2}}},
		{V3(0, 0, 1), [4]Vec3{{x0, y0, z1}, {x0, y1, z1}, {x1, y1, z1}, {x1, y0, z1}}, [4][2]float64{{x0 / 2, y0 / 2}, {x0 / 2, y1 / 2}, {x1 / 2, y1 / 2}, {x1 / 2, y0 / 2}}},
	}
	for i := range faces {
		f := &faces[i]
		cx := (f.p[0].X + f.p[1].X + f.p[2].X + f.p[3].X) / 4
		cy := (f.p[0].Y + f.p[1].Y + f.p[2].Y + f.p[3].Y) / 4
		cz := (f.p[0].Z + f.p[1].Z + f.p[2].Z + f.p[3].Z) / 4
		if f.n.Dot(cam.Pos.Sub(V3(cx, cy, cz))) <= 0 {
			continue
		}
		drawQuad(cam, f.p, f.uv, tex, lightLevel(f.n))
	}
}

var solidCache = map[[3]byte]*Texture{}

func solidTex(c [3]byte) *Texture {
	if t, ok := solidCache[c]; ok {
		return t
	}
	t := &Texture{}
	for i := 0; i < 256; i++ {
		v := 1.0
		if (i/16+i%16)%2 == 0 {
			v = 0.86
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
	applyResolution()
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
		}
		out := "/tmp/ratratrat_shot.png"
		if len(os.Args) > 3 {
			out = os.Args[3]
		}
		headlessShot(out, mode, 40)
		return
	}
	initFog()
	buildTextures()
	initSFX()
	screenImg = ebiten.NewImage(SW, SH)
	ebiten.SetWindowSize(SCRW, SCRH)
	ebiten.SetWindowTitle("ratratrat")
	ebiten.SetTPS(60)
	// every frame is fully redrawn by the software renderer, so the
	// automatic screen clear is wasted GPU work
	ebiten.SetScreenClearedEveryFrame(false)
	if err := ebiten.RunGame(&App{}); err != nil {
		panic(err)
	}
}
