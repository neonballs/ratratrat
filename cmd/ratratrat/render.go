package main

import "math"

const (
	SW  = 480
	SH  = 270
	FOV = 90.0
)

var (
	fb   = make([]byte, SW*SH*4)
	zbuf = make([]float64, SW*SH)
)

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
	c.Focal = float64(SW) / 2 / math.Tan(FOV*0.5*math.Pi/180)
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
