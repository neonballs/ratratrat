package main

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// Internal render resolution (mutable: changed by the resolution setting).
var (
	SW = 480
	SH = 270
)

var (
	fb   = make([]byte, SW*SH*4)
	zbuf = make([]float64, SW*SH)
)

// setResolution resizes the software framebuffer.
func setResolution(w, h int) {
	if w == SW && h == SH {
		return
	}
	SW, SH = w, h
	fb = make([]byte, SW*SH*4)
	zbuf = make([]float64, SW*SH)
	if screenImg != nil {
		screenImg = ebiten.NewImage(SW, SH)
	}
}

var fogColor = [3]byte{20, 18, 30}
var fogStart, fogEnd = 26.0, 90.0
var fogLUT [1024]float64

func initFog() {
	for i := range fogLUT {
		d := float64(i) / 1024.0 * (fogEnd + 4)
		t := (d - fogStart) / (fogEnd - fogStart)
		fogLUT[i] = clamp(t, 0, 1)
	}
}

func fogAt(d float64) float64 {
	i := int(d / (fogEnd + 4) * 1024)
	if i < 0 {
		i = 0
	}
	if i > 1023 {
		i = 1023
	}
	return fogLUT[i]
}

func clearFrame() {
	for i := 0; i < SW*SH; i++ {
		fb[i*4+0] = fogColor[0]
		fb[i*4+1] = fogColor[1]
		fb[i*4+2] = fogColor[2]
		fb[i*4+3] = 255
		zbuf[i] = 1e30
	}
}

type Camera struct {
	Pos        Vec3
	Yaw, Pitch float64
	Focal      float64
	Right, Up  Vec3
	Fwd        Vec3
}

func (c *Camera) Setup() {
	cp, sp := math.Cos(c.Pitch), math.Sin(c.Pitch)
	cy, sy := math.Cos(c.Yaw), math.Sin(c.Yaw)
	c.Fwd = Vec3{cy * cp, sy * cp, sp}
	c.Right = Vec3{sy, -cy, 0}
	c.Up = c.Right.Cross(c.Fwd)
	fov := settings.FOV
	if fov < 60 {
		fov = 60
	}
	if fov > 130 {
		fov = 130
	}
	c.Focal = float64(SW) / 2 / math.Tan(fov*0.5*math.Pi/180)
}

func (c *Camera) ToCam(p Vec3) Vec3 {
	d := p.Sub(c.Pos)
	return Vec3{d.Dot(c.Right), d.Dot(c.Up), d.Dot(c.Fwd)}
}

type vtx struct {
	sx, sy float64
	invz   float64
	u, v   float64
}

// rasterTri fills a screen-space triangle with a texture.
func rasterTri(a, b, c vtx, tex *Texture, level int) {
	area := (b.sx-a.sx)*(c.sy-a.sy) - (c.sx-a.sx)*(b.sy-a.sy)
	if math.Abs(area) < 1e-7 {
		return
	}
	minx := int(math.Floor(math.Min(a.sx, math.Min(b.sx, c.sx))))
	maxx := int(math.Ceil(math.Max(a.sx, math.Max(b.sx, c.sx))))
	miny := int(math.Floor(math.Min(a.sy, math.Min(b.sy, c.sy))))
	maxy := int(math.Ceil(math.Max(a.sy, math.Max(b.sy, c.sy))))
	if minx < 0 {
		minx = 0
	}
	if miny < 0 {
		miny = 0
	}
	if maxx > SW-1 {
		maxx = SW - 1
	}
	if maxy > SH-1 {
		maxy = SH - 1
	}
	if minx > maxx || miny > maxy {
		return
	}
	inv := 1.0 / area
	sh := &tex.Shaded[level]
	for y := miny; y <= maxy; y++ {
		py := float64(y) + 0.5
		for x := minx; x <= maxx; x++ {
			px := float64(x) + 0.5
			w0 := ((b.sx-px)*(c.sy-py) - (c.sx-px)*(b.sy-py)) * inv
			w1 := ((c.sx-px)*(a.sy-py) - (a.sx-px)*(c.sy-py)) * inv
			w2 := 1 - w0 - w1
			if w0 < 0 || w1 < 0 || w2 < 0 {
				continue
			}
			invz := w0*a.invz + w1*b.invz + w2*c.invz
			if invz <= 0 {
				continue
			}
			depth := 1 / invz
			idx := y*SW + x
			if depth >= zbuf[idx] {
				continue
			}
			u := (w0*a.u*a.invz + w1*b.u*b.invz + w2*c.u*c.invz) / invz
			v := (w0*a.v*a.invz + w1*b.v*b.invz + w2*c.v*c.invz) / invz
			tx := int(u*16) & 15
			ty := int(v*16) & 15
			ti := (ty*16 + tx) * 3
			r, g, bl := sh[ti], sh[ti+1], sh[ti+2]
			f := fogAt(depth)
			if f > 0 {
				r = byte(float64(r)*(1-f) + float64(fogColor[0])*f)
				g = byte(float64(g)*(1-f) + float64(fogColor[1])*f)
				bl = byte(float64(bl)*(1-f) + float64(fogColor[2])*f)
			}
			zbuf[idx] = depth
			fb[idx*4+0] = r
			fb[idx*4+1] = g
			fb[idx*4+2] = bl
			fb[idx*4+3] = 255
		}
	}
}

// drawQuad draws a textured world quad through the camera with near-plane clipping.
func drawQuad(cam *Camera, p [4]Vec3, uvs [4][2]float64, tex *Texture, level int) {
	type cv struct {
		c Vec3
		u [2]float64
	}
	poly := make([]cv, 0, 8)
	for i := 0; i < 4; i++ {
		poly = append(poly, cv{cam.ToCam(p[i]), uvs[i]})
	}
	const near = 0.08
	out := make([]cv, 0, 8)
	for i := 0; i < len(poly); i++ {
		cur := poly[i]
		nxt := poly[(i+1)%len(poly)]
		cin := cur.c.Z >= near
		nin := nxt.c.Z >= near
		if cin {
			out = append(out, cur)
		}
		if cin != nin {
			t := (near - cur.c.Z) / (nxt.c.Z - cur.c.Z)
			nc := Vec3{lerp(cur.c.X, nxt.c.X, t), lerp(cur.c.Y, nxt.c.Y, t), near}
			nu := [2]float64{lerp(cur.u[0], nxt.u[0], t), lerp(cur.u[1], nxt.u[1], t)}
			out = append(out, cv{nc, nu})
		}
	}
	if len(out) < 3 {
		return
	}
	proj := make([]vtx, len(out))
	for i, q := range out {
		invz := 1 / q.c.Z
		proj[i] = vtx{
			sx:   float64(SW)/2 + q.c.X*cam.Focal*invz,
			sy:   float64(SH)/2 - q.c.Y*cam.Focal*invz,
			invz: invz,
			u:    q.u[0],
			v:    q.u[1],
		}
	}
	for i := 1; i+1 < len(proj); i++ {
		rasterTri(proj[0], proj[i], proj[i+1], tex, level)
	}
}

// ---------- post-processing ----------

var (
	lutBC   [256]byte
	bloomBuf []byte
	bloomTmp []byte
)

// buildLUT precomputes brightness + contrast for each channel value.
func buildLUT() {
	b := settings.Brightness
	c := settings.Contrast
	for i := 0; i < 256; i++ {
		v := float64(i) / 255.0
		v = (v-0.5)*c + 0.5
		v *= b
		if v < 0 {
			v = 0
		}
		if v > 1 {
			v = 1
		}
		lutBC[i] = byte(v*255 + 0.5)
	}
}

// postProcess applies brightness, contrast, saturation and bloom to fb.
func postProcess() {
	buildLUT()
	sat := settings.Saturation
	n := SW * SH
	for i := 0; i < n; i++ {
		o := i * 4
		r := float64(lutBC[fb[o]])
		g := float64(lutBC[fb[o+1]])
		b := float64(lutBC[fb[o+2]])
		if sat != 1.0 {
			luma := 0.2126*r + 0.7152*g + 0.0722*b
			r = luma + (r-luma)*sat
			g = luma + (g-luma)*sat
			b = luma + (b-luma)*sat
			if r < 0 {
				r = 0
			} else if r > 255 {
				r = 255
			}
			if g < 0 {
				g = 0
			} else if g > 255 {
				g = 255
			}
			if b < 0 {
				b = 0
			} else if b > 255 {
				b = 255
			}
		}
		fb[o] = byte(r)
		fb[o+1] = byte(g)
		fb[o+2] = byte(b)
	}
	bloom := settings.Bloom
	if bloom > 0.01 {
		applyBloom(bloom)
	}
}

// applyBloom does a cheap bright-pass + separable box blur + additive combine.
func applyBloom(amount float64) {
	const div = 4
	bw, bh := SW/div, SH/div
	if bw < 2 || bh < 2 {
		return
	}
	if len(bloomBuf) != bw*bh*3 {
		bloomBuf = make([]byte, bw*bh*3)
		bloomTmp = make([]byte, bw*bh*3)
	}
	// bright pass + downsample (max of the 4x4 block, thresholded)
	for y := 0; y < bh; y++ {
		for x := 0; x < bw; x++ {
			var mr, mg, mb float64
			for sy := 0; sy < div; sy++ {
				for sx := 0; sx < div; sx++ {
					px := x*div + sx
					py := y*div + sy
					o := (py*SW + px) * 4
					r := float64(fb[o])
					g := float64(fb[o+1])
					b := float64(fb[o+2])
					l := 0.2126*r + 0.7152*g + 0.0722*b
					if l > 110 {
						if r > mr {
							mr = r
						}
						if g > mg {
							mg = g
						}
						if b > mb {
							mb = b
						}
					}
				}
			}
			o := (y*bw + x) * 3
			bloomBuf[o] = byte(mr * 0.8)
			bloomBuf[o+1] = byte(mg * 0.8)
			bloomBuf[o+2] = byte(mb * 0.8)
		}
	}
	// horizontal blur
	for y := 0; y < bh; y++ {
		for x := 0; x < bw; x++ {
			var sr, sg, sb, cnt float64
			for k := -3; k <= 3; k++ {
				xx := x + k
				if xx < 0 || xx >= bw {
					continue
				}
				o := (y*bw + xx) * 3
				sr += float64(bloomBuf[o])
				sg += float64(bloomBuf[o+1])
				sb += float64(bloomBuf[o+2])
				cnt++
			}
			o := (y*bw + x) * 3
			bloomTmp[o] = byte(sr / cnt)
			bloomTmp[o+1] = byte(sg / cnt)
			bloomTmp[o+2] = byte(sb / cnt)
		}
	}
	// vertical blur + additive combine
	for y := 0; y < bh; y++ {
		for x := 0; x < bw; x++ {
			var sr, sg, sb, cnt float64
			for k := -3; k <= 3; k++ {
				yy := y + k
				if yy < 0 || yy >= bh {
					continue
				}
				o := (yy*bw + x) * 3
				sr += float64(bloomTmp[o])
				sg += float64(bloomTmp[o+1])
				sb += float64(bloomTmp[o+2])
				cnt++
			}
			br := sr / cnt * amount
			bg := sg / cnt * amount
			bb := sb / cnt * amount
			for sy := 0; sy < div; sy++ {
				for sx := 0; sx < div; sx++ {
					px := x*div + sx
					py := y*div + sy
					if px >= SW || py >= SH {
						continue
					}
					o := (py*SW + px) * 4
					v := float64(fb[o]) + br
					if v > 255 {
						v = 255
					}
					fb[o] = byte(v)
					v = float64(fb[o+1]) + bg
					if v > 255 {
						v = 255
					}
					fb[o+1] = byte(v)
					v = float64(fb[o+2]) + bb
					if v > 255 {
						v = 255
					}
					fb[o+2] = byte(v)
				}
			}
		}
	}
}
