package main

import (
	"math"
	"runtime"
	"sync"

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

// lightMul scales the baked light level (1 = normal, lower = darker).
var lightMul = 1.0

// curFOV is the smoothed field of view currently rendered (zoom + move FOV).
var curFOV = 90.0

// litBuf holds the fully-lit colour of each pixel (3 bytes per pixel) when
// the world is darkened, so the flashlight can restore real colour rather
// than just adding grey brightness.
var litBuf []byte
var litActive bool

// screenLight is a point light projected to screen space (used by jump orbs).
type screenLight struct {
	sx, sy   float64 // screen position
	depth    float64 // camera-space depth of the light
	radius   float64 // world-space radius of illumination
	strength float64
	col      [3]byte
}

var orbLights []screenLight

// zoomAmount is 0..1: how far into the zoom the view currently is.
var zoomAmount = 0.0

// lastFocal is the focal length of the camera used for the last frame,
// needed by the flashlight pass in postProcess.
var lastFocal = 1.0

// setFog maps a 0..1 fog slider to near/far fog distances.
func setFog(f, darkness float64) {
	f = clamp(f, 0, 1)
	darkness = clamp(darkness, 0, 1)
	// darkness and fog both cut visibility; take the stronger of the two
	eff := math.Max(f, darkness)
	fogStart = lerp(70, 3, eff)
	fogEnd = lerp(170, 26, eff)
	// fog colour: hazy when it is only fog, but fades to near-black when
	// the scene is dark, so distant walls go dark instead of bright
	haze := lerp(0.0, 1.0, f) * (1 - darkness)
	base := [3]float64{8 + 66*haze, 8 + 72*haze, 14 + 84*haze}
	// a little of the darkness still pulls the haze down
	dim := 1 - 0.75*darkness
	fogColor = [3]byte{
		clampByte(base[0] * dim),
		clampByte(base[1] * dim),
		clampByte(base[2] * dim),
	}
	initFog()
}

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

var clearRow []byte

func clearFrame() {
	lodCounts = [8]int{}
	// a lit buffer is only needed when the world is darkened by the modifier
	litActive = lightMul < 0.999
	if litActive {
		if len(litBuf) != SW*SH*3 {
			litBuf = make([]byte, SW*SH*3)
		}
	}
	if len(clearRow) != SW*4 {
		clearRow = make([]byte, SW*4)
		for x := 0; x < SW; x++ {
			clearRow[x*4+0] = fogColor[0]
			clearRow[x*4+1] = fogColor[1]
			clearRow[x*4+2] = fogColor[2]
			clearRow[x*4+3] = 255
		}
	}
	parallelFor(func(band, bands int) {
		y0 := band * SH / bands
		y1 := (band + 1) * SH / bands
		for y := y0; y < y1; y++ {
			copy(fb[y*SW*4:(y+1)*SW*4], clearRow)
			z := zbuf[y*SW : (y+1)*SW]
			for i := range z {
				z[i] = 1e30
			}
		}
	})
}

type Camera struct {
	Pos        Vec3
	Yaw, Pitch float64
	Roll       float64 // camera lean (radians), used when wall running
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
	if c.Roll != 0 {
		// roll the view around the forward axis (lean)
		cr, sr := math.Cos(c.Roll), math.Sin(c.Roll)
		r0, u0 := c.Right, c.Up
		c.Right = r0.Mul(cr).Add(u0.Mul(sr))
		c.Up = u0.Mul(cr).Sub(r0.Mul(sr))
	}
	fov := curFOV
	if fov < 10 {
		fov = settings.FOV
	}
	if fov < 10 {
		fov = 10
	}
	if fov > 150 {
		fov = 150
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
	l      float64 // per-vertex light 0..1
}

// ---------- parallel rasterizer ----------
//
// Geometry is emitted into triQueue (single-threaded, cheap), then rasterized
// by a worker pool split into horizontal screen bands. Bands write disjoint
// rows of fb/zbuf so no locking is needed.

type drawTri struct {
	a, b, c                vtx
	tex                    *Texture
	minx, maxx, miny, maxy int
	lod                    int // mip level: 0 = full size
}

var triQueue []drawTri

// lodCounts counts triangles emitted per mip level (debug / tests).
var lodCounts [8]int

type poolJob struct {
	band, bands int
	fn          func(int, int)
}

type workerPool struct {
	n    int
	jobs chan poolJob
}

var (
	poolMu sync.Mutex
	pool   *workerPool
	poolWG sync.WaitGroup
)

// poolSize is the number of rasterizer workers: the user's setting, or all
// cores when the setting is 0 (auto). Clamped to 1..16.
func poolSize() int {
	n := settings.Threads
	if n <= 0 {
		n = runtime.GOMAXPROCS(0)
	}
	if n < 1 {
		n = 1
	}
	if n > 16 {
		n = 16
	}
	return n
}

// ensurePool returns the worker pool for the current thread setting,
// rebuilding it when the setting changes.
func ensurePool() *workerPool {
	want := poolSize()
	poolMu.Lock()
	defer poolMu.Unlock()
	if pool != nil && pool.n == want {
		return pool
	}
	if pool != nil {
		close(pool.jobs) // workers exit after finishing their current job
	}
	p := &workerPool{n: want, jobs: make(chan poolJob, want*4)}
	for i := 0; i < want; i++ {
		go func(jobs chan poolJob) {
			for j := range jobs {
				j.fn(j.band, j.bands)
				poolWG.Done()
			}
		}(p.jobs)
	}
	pool = p
	return p
}

// parallelFor runs fn(band, bands) across the worker pool and waits.
// It hands out more chunks than there are workers so that uneven scenes
// (lots of geometry on the horizon, empty sky bands) still balance out.
func parallelFor(fn func(int, int)) {
	p := ensurePool()
	if p.n <= 1 {
		fn(0, 1)
		return
	}
	bands := p.n * 4
	if bands > 96 {
		bands = 96
	}
	poolWG.Add(bands)
	for i := 0; i < bands; i++ {
		p.jobs <- poolJob{band: i, bands: bands, fn: fn}
	}
	poolWG.Wait()
}

// emitTri queues a screen-space triangle for rasterization.
func emitTri(a, b, c vtx, tex *Texture) {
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
	// choose a mip level: compare the triangle's texel footprint to its
	// screen area (texels per pixel), so distant textures stop aliasing
	lod := 0
	uvArea := (b.u-a.u)*(c.v-a.v) - (c.u-a.u)*(b.v-a.v)
	if uvArea < 0 {
		uvArea = -uvArea
	}
	screenArea := math.Abs(area) * 0.5
	texelsPerPix := 0.0
	if screenArea > 0.01 && tex != nil && len(tex.Mips) > 0 {
		texelsPerPix = math.Sqrt(uvArea * TS * TS / screenArea)
	}
	if texelsPerPix > 1 {
		lod = int(math.Floor(math.Log2(texelsPerPix) + 0.5))
	}
	if settings.SmoothTextures {
		// blurry-texture option: bias toward a smaller mip and always filter
		lod++
	}
	if tex != nil && lod >= len(tex.Mips) {
		lod = len(tex.Mips) - 1
	}
	if lod >= 0 && lod < len(lodCounts) {
		lodCounts[lod]++
	}
	triQueue = append(triQueue, drawTri{
		a: a, b: b, c: c, tex: tex,
		minx: minx, maxx: maxx, miny: miny, maxy: maxy,
		lod: lod,
	})
}

// rasterizeAll flushes triQueue through the worker pool.
func rasterizeAll() {
	if len(triQueue) == 0 {
		return
	}
	parallelFor(rasterBand)
	triQueue = triQueue[:0]
}

func rasterBand(band, bands int) {
	y0 := band * SH / bands
	y1 := (band + 1) * SH / bands
	if y0 >= y1 {
		return
	}
	for i := range triQueue {
		t := &triQueue[i]
		if t.maxy < y0 || t.miny >= y1 {
			continue
		}
		ys := t.miny
		if ys < y0 {
			ys = y0
		}
		ye := t.maxy
		if ye >= y1 {
			ye = y1 - 1
		}
		rasterTriRows(t, ys, ye)
	}
}

// rasterTriRows fills rows [ys..ye] of one triangle with incremental
// barycentric stepping.
func rasterTriRows(t *drawTri, ys, ye int) {
	a, b, c := t.a, t.b, t.c
	area := (b.sx-a.sx)*(c.sy-a.sy) - (c.sx-a.sx)*(b.sy-a.sy)
	if math.Abs(area) < 1e-7 {
		return
	}
	inv := 1.0 / area
	dw0dx := (b.sy - c.sy) * inv
	dw1dx := (c.sy - a.sy) * inv
	px0 := float64(t.minx) + 0.5
	fogR, fogG, fogB := float64(fogColor[0]), float64(fogColor[1]), float64(fogColor[2])
	// pick the mip level for this triangle
	mip := t.tex.Mips[0]
	if t.lod > 0 && t.lod < len(t.tex.Mips) {
		mip = t.tex.Mips[t.lod]
	}
	mn := mip.N
	shaded := &mip.Shade
	for y := ys; y <= ye; y++ {
		py := float64(y) + 0.5
		w0 := ((b.sx-px0)*(c.sy-py) - (c.sx-px0)*(b.sy-py)) * inv
		w1 := ((c.sx-px0)*(a.sy-py) - (a.sx-px0)*(c.sy-py)) * inv
		row := y * SW
		for x := t.minx; x <= t.maxx; x++ {
			w2 := 1 - w0 - w1
			if w0 >= 0 && w1 >= 0 && w2 >= 0 {
				invz := w0*a.invz + w1*b.invz + w2*c.invz
				if invz > 0 {
					depth := 1 / invz
					idx := row + x
					// small bias: on a tie the later-drawn triangle wins, so
					// coincident faces never flicker (z-fighting)
					if depth < zbuf[idx]-1e-4 {
						u := (w0*a.u*a.invz + w1*b.u*b.invz + w2*c.u*c.invz) / invz
						v := (w0*a.v*a.invz + w1*b.v*b.invz + w2*c.v*c.invz) / invz
						// interpolate the baked vertex light, pick a shade level
						l := (w0*a.l*a.invz + w1*b.l*b.invz + w2*c.l*c.invz) / invz
						lvl := int(l*lightMul*15 + 0.5)
						if lvl < 0 {
							lvl = 0
						} else if lvl > 15 {
							lvl = 15
						}
						sh := shaded[lvl]
						var r, g, bl byte
						var lr, lg, lb byte
						var lsh []byte
						if litActive {
							// the torch is a real light: bright, fully saturated
							ll := int((0.62+l*0.45)*15 + 0.5)
							if ll < 11 {
								ll = 11
							} else if ll > 15 {
								ll = 15
							}
							lsh = shaded[ll]
						}
						if t.lod == 0 && !settings.SmoothTextures {
							// near: crisp nearest-texel sampling
							tx := int(u*float64(mn)) & (mn - 1)
							ty := int(v*float64(mn)) & (mn - 1)
							ti := (ty*mn + tx) * 3
							r, g, bl = sh[ti], sh[ti+1], sh[ti+2]
							if lsh != nil {
								lr, lg, lb = lsh[ti], lsh[ti+1], lsh[ti+2]
							}
						} else {
							// far: bilinear filtering inside the mip level so
							// distant surfaces stop showing moire line patterns
							fu := u * float64(mn)
							fv := v * float64(mn)
							ix := int(math.Floor(fu))
							iy := int(math.Floor(fv))
							fx := fu - float64(ix)
							fy := fv - float64(iy)
							x0 := ix & (mn - 1)
							y0 := iy & (mn - 1)
							x1 := (ix + 1) & (mn - 1)
							y1 := (iy + 1) & (mn - 1)
							i00 := (y0*mn + x0) * 3
							i10 := (y0*mn + x1) * 3
							i01 := (y1*mn + x0) * 3
							i11 := (y1*mn + x1) * 3
							w00 := (1 - fx) * (1 - fy)
							w10 := fx * (1 - fy)
							w01 := (1 - fx) * fy
							w11 := fx * fy
							r = clampByte(float64(sh[i00])*w00 + float64(sh[i10])*w10 + float64(sh[i01])*w01 + float64(sh[i11])*w11 + 0.5)
							g = clampByte(float64(sh[i00+1])*w00 + float64(sh[i10+1])*w10 + float64(sh[i01+1])*w01 + float64(sh[i11+1])*w11 + 0.5)
							bl = clampByte(float64(sh[i00+2])*w00 + float64(sh[i10+2])*w10 + float64(sh[i01+2])*w01 + float64(sh[i11+2])*w11 + 0.5)
							if lsh != nil {
								lr = clampByte(float64(lsh[i00])*w00 + float64(lsh[i10])*w10 + float64(lsh[i01])*w01 + float64(lsh[i11])*w11 + 0.5)
								lg = clampByte(float64(lsh[i00+1])*w00 + float64(lsh[i10+1])*w10 + float64(lsh[i01+1])*w01 + float64(lsh[i11+1])*w11 + 0.5)
								lb = clampByte(float64(lsh[i00+2])*w00 + float64(lsh[i10+2])*w10 + float64(lsh[i01+2])*w01 + float64(lsh[i11+2])*w11 + 0.5)
							}
						}
						if depth > fogStart {
							f := fogAt(depth)
							if f > 0 {
								r = byte(float64(r)*(1-f) + fogR*f)
								g = byte(float64(g)*(1-f) + fogG*f)
								bl = byte(float64(bl)*(1-f) + fogB*f)
								if litActive {
									lr = byte(float64(lr)*(1-f) + fogR*f)
									lg = byte(float64(lg)*(1-f) + fogG*f)
									lb = byte(float64(lb)*(1-f) + fogB*f)
								}
							}
						}
						zbuf[idx] = depth
						o := idx * 4
						fb[o+0] = r
						fb[o+1] = g
						fb[o+2] = bl
						fb[o+3] = 255
						if litActive {
							lo := idx * 3
							litBuf[lo+0] = lr
							litBuf[lo+1] = lg
							litBuf[lo+2] = lb
						}
					}
				}
			}
			w0 += dw0dx
			w1 += dw1dx
		}
	}
}

// drawQuad draws a textured world quad through the camera with near-plane
// clipping. It emits triangles into triQueue; call rasterizeAll to flush.
func drawQuad(cam *Camera, p [4]Vec3, uvs [4][2]float64, tex *Texture, lights [4]float64) {
	type cv struct {
		c Vec3
		u [2]float64
		l float64
	}
	var poly [4]cv
	for i := 0; i < 4; i++ {
		poly[i] = cv{cam.ToCam(p[i]), uvs[i], lights[i]}
	}
	const near = 0.08
	var out [8]cv
	nout := 0
	for i := 0; i < 4; i++ {
		cur := poly[i]
		nxt := poly[(i+1)%4]
		cin := cur.c.Z >= near
		nin := nxt.c.Z >= near
		if cin {
			out[nout] = cur
			nout++
		}
		if cin != nin {
			t := (near - cur.c.Z) / (nxt.c.Z - cur.c.Z)
			nc := Vec3{lerp(cur.c.X, nxt.c.X, t), lerp(cur.c.Y, nxt.c.Y, t), near}
			nu := [2]float64{lerp(cur.u[0], nxt.u[0], t), lerp(cur.u[1], nxt.u[1], t)}
			out[nout] = cv{nc, nu, lerp(cur.l, nxt.l, t)}
			nout++
		}
	}
	if nout < 3 {
		return
	}
	var proj [8]vtx
	halfW := float64(SW) * 0.5
	halfH := float64(SH) * 0.5
	for i := 0; i < nout; i++ {
		q := &out[i]
		invz := 1 / q.c.Z
		proj[i] = vtx{
			sx:   halfW + q.c.X*cam.Focal*invz,
			sy:   halfH - q.c.Y*cam.Focal*invz,
			invz: invz,
			u:    q.u[0],
			v:    q.u[1],
			l:    q.l,
		}
	}
	for i := 1; i+1 < nout; i++ {
		emitTri(proj[0], proj[i], proj[i+1], tex)
	}
}

// ---------- post-processing ----------

var (
	lutBC    [256]byte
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
	parallelFor(func(band, bands int) {
		y0 := band * SH / bands
		y1 := (band + 1) * SH / bands
		for i := y0 * SW; i < y1*SW; i++ {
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
	})
	postLighting()
	if settings.AA > 0 {
		applyAA(settings.AA)
	}
	if settings.Sharpness > 0.01 {
		applySharpen(settings.Sharpness)
	}
	bloom := settings.Bloom
	if bloom > 0.01 {
		applyBloom(bloom)
	}
	if settings.Fisheye > 0.01 {
		applyFisheye(settings.Fisheye)
	}
}

// postLighting applies the software lighting passes (dynamic orb lights and
// the flashlight). They stay on the CPU because they need the depth buffer
// and the lit-colour buffer; the GPU shader runs after this.
func postLighting() {
	if len(orbLights) > 0 {
		applyOrbLights()
	}
	if flashlightOn {
		applyFlashlight(settings.FlashlightStrength)
	}
}

var fisheyeTmp []byte

// applyFisheye warps the frame with a barrel (fisheye) lens distortion.
// amount 0..1; 0 is identity.
func applyFisheye(amount float64) {
	if len(fisheyeTmp) != SW*SH*4 {
		fisheyeTmp = make([]byte, SW*SH*4)
	}
	copy(fisheyeTmp, fb)
	k := clamp(amount, 0, 1) * 0.55
	cx := float64(SW) * 0.5
	cy := float64(SH) * 0.5
	invW := 1 / cx
	invH := 1 / cy
	parallelFor(func(band, bands int) {
		y0 := band * SH / bands
		y1 := (band + 1) * SH / bands
		for y := y0; y < y1; y++ {
			v := (float64(y) - cy) * invH
			for x := 0; x < SW; x++ {
				u := (float64(x) - cx) * invW
				r2 := u*u + v*v
				// barrel: sample from closer to the centre so the middle
				// magnifies and the edges compress
				s := 1 / (1 + k*r2)
				su := u*s*float64(cx) + cx
				sv := v*s*float64(cy) + cy
				o := (y*SW + x) * 4
				// outside the source image: black, not a stretched edge line
				if su < 0 || sv < 0 || su > float64(SW-1) || sv > float64(SH-1) {
					fb[o], fb[o+1], fb[o+2], fb[o+3] = 0, 0, 0, 255
					continue
				}
				// bilinear sample (weights: horizontal x vertical)
				x0 := int(su)
				y0i := int(sv)
				fx := su - float64(x0)
				fy := sv - float64(y0i)
				x1 := x0 + 1
				y1 := y0i + 1
				if x1 >= SW {
					x1 = SW - 1
				}
				if y1 >= SH {
					y1 = SH - 1
				}
				i00 := (y0i*SW + x0) * 4
				i10 := (y0i*SW + x1) * 4
				i01 := (y1*SW + x0) * 4
				i11 := (y1*SW + x1) * 4
				w00 := (1 - fx) * (1 - fy)
				w10 := fx * (1 - fy)
				w01 := (1 - fx) * fy
				w11 := fx * fy
				for c := 0; c < 3; c++ {
					acc := float64(fisheyeTmp[i00+c])*w00 +
						float64(fisheyeTmp[i10+c])*w10 +
						float64(fisheyeTmp[i01+c])*w01 +
						float64(fisheyeTmp[i11+c])*w11
					fb[o+c] = clampByte(acc)
				}
				fb[o+3] = 255
			}
		}
	})
}

// flashlightOn is set by the renderer when the local player's torch is lit.
var flashlightOn bool

// applyOrbLights lights the world around each jump orb using the depth
// buffer, so an orb flying through the dark throws colour on nearby walls.
const (
	shadowShift = 2 // shadow grid is 4x4 pixels per cell
	shadowScale = 1 << shadowShift
	lightShift  = 2 // light buffer is evaluated every 4 pixels
	lightScale  = 1 << lightShift
)

var (
	lightHalf  []float32 // half-resolution light factor buffer
	lightHalfW int
	lightHalfH int
	lightRows  []uint8 // per half-row: 1 if any cell in it is lit
	lightMinX  []int32 // per half-row: first and last lit column
	lightMaxX  []int32
	shadowGrid []float32 // coarse shadow factor per cell (1 = lit, 0 = blocked)
	shadowW    int
	shadowH    int
	// screenF LUT: gaussian falloff indexed by r^2 (0..1)
	screenLUT     [1025]float32
	screenLUTOnce bool
)

func initScreenLUT() {
	if screenLUTOnce {
		return
	}
	screenLUTOnce = true
	for i := 0; i <= 1024; i++ {
		t := float64(i) / 1024.0
		v := math.Exp(-t*3.2) - math.Exp(-3.2)
		if v < 0 {
			v = 0
		}
		screenLUT[i] = float32(v)
	}
}

// buildShadowGrid computes, on a coarse grid, whether each pixel cell can see
// the light. Interpolating this grid is far cheaper than marching per pixel.
func buildShadowGrid(L screenLight) {
	sw := (SW + shadowScale - 1) >> shadowShift
	sh := (SH + shadowScale - 1) >> shadowShift
	if shadowW != sw || shadowH != sh || len(shadowGrid) != sw*sh {
		shadowW, shadowH = sw, sh
		shadowGrid = make([]float32, sw*sh)
	}
	// only fill the part of the grid the light actually reaches
	rpx := L.radius * lastFocal / L.depth
	rpx = math.Min(rpx, math.Min(float64(SW)*0.42, 220))
	gx0 := int(L.sx-rpx) >> shadowShift
	gx1 := int(L.sx+rpx) >> shadowShift
	gy0 := int(L.sy-rpx) >> shadowShift
	gy1 := int(L.sy+rpx) >> shadowShift
	if gx0 < 0 {
		gx0 = 0
	}
	if gy0 < 0 {
		gy0 = 0
	}
	if gx1 >= sw {
		gx1 = sw - 1
	}
	if gy1 >= sh {
		gy1 = sh - 1
	}
	invA := 1 / L.depth
	for gy := gy0; gy <= gy1; gy++ {
		py := (gy << shadowShift) + (shadowScale >> 1)
		if py >= SH {
			py = SH - 1
		}
		row := py * SW
		for gx := gx0; gx <= gx1; gx++ {
			px := (gx << shadowShift) + (shadowScale >> 1)
			if px >= SW {
				px = SW - 1
			}
			d := zbuf[row+px]
			if d > 1e29 {
				shadowGrid[gy*sw+gx] = 0
				continue
			}
			invD := 1 / d
			lit := float32(1)
			for i := 1; i < 4; i++ {
				t := float64(i) * 0.25
				mx := int(float64(px) + (L.sx-float64(px))*t)
				my := int(float64(py) + (L.sy-float64(py))*t)
				if mx < 0 || my < 0 || mx >= SW || my >= SH {
					continue
				}
				segDepth := 1 / (invD + (invA-invD)*t)
				if zbuf[my*SW+mx] < segDepth*0.9 {
					lit = 0
					break
				}
			}
			shadowGrid[gy*sw+gx] = lit
		}
	}
}

func applyOrbLights() {
	focal := lastFocal
	if focal <= 0 {
		return
	}
	initScreenLUT()
	restore := litActive && len(litBuf) == SW*SH*3
	invFocal := 1 / focal
	hw := (SW + lightShift - 1) >> lightShift
	hh := (SH + lightShift - 1) >> lightShift
	if lightHalfW != hw || lightHalfH != hh || len(lightHalf) != hw*hh {
		lightHalfW, lightHalfH = hw, hh
		lightHalf = make([]float32, hw*hh)
		lightRows = make([]uint8, hh)
		lightMinX = make([]int32, hh)
		lightMaxX = make([]int32, hh)
	}
	for _, L := range orbLights {
		rpx := L.radius * focal / L.depth
		if rpx < 1 {
			continue
		}
		// screen-space radius cap: a fraction of the width, but never more
		// than an absolute pixel budget so the pass stays cheap at high res
		rpx = math.Min(rpx, math.Min(float64(SW)*0.42, 220))
		// whole-light visibility
		lx, ly := int(L.sx), int(L.sy)
		if lx >= 0 && ly >= 0 && lx < SW && ly < SH {
			if zbuf[ly*SW+lx] < L.depth-0.05 {
				continue
			}
		}
		buildShadowGrid(L)

		// ---- pass 1: evaluate the light at half resolution ----
		hx0 := int(L.sx-rpx) >> lightShift
		hx1 := int(L.sx+rpx) >> lightShift
		hy0 := int(L.sy-rpx) >> lightShift
		hy1 := int(L.sy+rpx) >> lightShift
		if hx0 < 0 {
			hx0 = 0
		}
		if hy0 < 0 {
			hy0 = 0
		}
		if hx1 >= hw {
			hx1 = hw - 1
		}
		if hy1 >= hh {
			hy1 = hh - 1
		}
		r2 := L.radius * L.radius
		invRpx := 1 / rpx
		invR2 := 1 / r2
		sw := shadowW
		zFar := L.depth + L.radius
		zNear := L.depth - L.radius
		if zNear < 0.01 {
			zNear = 0.01
		}
		for i := hy0*hw + hx0; i <= hy1*hw+hx1; i++ {
			lightHalf[i] = 0
		}
		for i := hy0; i <= hy1; i++ {
			lightRows[i] = 0
			lightMinX[i] = int32(hw)
			lightMaxX[i] = -1
		}
		hy0c, hy1c := hy0, hy1
		parallelFor(func(band, bands int) {
			b0 := hy0c + band*(hy1c-hy0c+1)/bands
			b1 := hy0c + (band+1)*(hy1c-hy0c+1)/bands
			for hy := b0; hy < b1; hy++ {
				fy := float64(hy * lightScale)
				sdy := (fy - L.sy) * invRpx
				sdy2 := sdy * sdy
				gy := (hy * lightScale >> shadowShift)
				gyf := float64(hy*lightScale)/float64(shadowScale) - float64(gy)
				grow0 := gy * sw
				grow1 := grow0
				if gy+1 < shadowH {
					grow1 = (gy + 1) * sw
				}
				rowOut := hy * hw
				for hx := hx0; hx <= hx1; hx++ {
					fx := float64(hx * lightScale)
					sdx := (fx - L.sx) * invRpx
					sr2 := sdx*sdx + sdy2
					if sr2 >= 1 {
						continue
					}
					idx := (hy*lightScale)*SW + hx*lightScale
					d := zbuf[idx]
					if d > 1e29 || d > zFar || d < zNear {
						continue
					}
					screenF := float64(screenLUT[int(sr2*1024)])
					if screenF <= 0.0005 {
						continue
					}
					dx := (fx - L.sx) * d * invFocal
					dy := (fy - L.sy) * d * invFocal
					dz := d - L.depth
					t := (dx*dx + dy*dy + dz*dz) * invR2
					if t >= 1 {
						continue
					}
					worldF := 1/(1+8*t*t) - 1.0/9.0
					if worldF < 0 {
						continue
					}
					gx := (hx * lightScale >> shadowShift)
					gxf := float64(hx*lightScale)/float64(shadowScale) - float64(gx)
					s00 := float64(shadowGrid[grow0+gx])
					s10 := s00
					if gx+1 < sw {
						s10 = float64(shadowGrid[grow0+gx+1])
					}
					s01, s11 := s00, s10
					if grow1 != grow0 {
						s01 = float64(shadowGrid[grow1+gx])
						s11 = s01
						if gx+1 < sw {
							s11 = float64(shadowGrid[grow1+gx+1])
						}
					}
					top := s00 + (s10-s00)*gxf
					bot := s01 + (s11-s01)*gxf
					shade := top + (bot-top)*gyf
					if shade <= 0.01 {
						continue
					}
					lightHalf[rowOut+hx] = float32(screenF * worldF * shade * L.strength)
					lightRows[hy] = 1
					if int32(hx) < lightMinX[hy] {
						lightMinX[hy] = int32(hx)
					}
					if int32(hx) > lightMaxX[hy] {
						lightMaxX[hy] = int32(hx)
					}
				}
			}
		})

		// ---- pass 2: upsample bilinearly and apply to the framebuffer ----
		colR0 := float64(L.col[0]) / 255 * 1.35
		colR1 := float64(L.col[1]) / 255 * 1.35
		colR2 := float64(L.col[2]) / 255 * 1.35
		c0 := float64(L.col[0])
		c1 := float64(L.col[1])
		c2 := float64(L.col[2])
		x0 := hx0 << lightShift
		x1 := (hx1 << lightShift) + lightScale - 1
		y0 := hy0 << lightShift
		y1 := (hy1 << lightShift) + lightScale - 1
		if x1 >= SW {
			x1 = SW - 1
		}
		if y1 >= SH {
			y1 = SH - 1
		}
		ly0, ly1 := y0, y1
		fbp := fb
		lbp := litBuf
		parallelFor(func(band, bands int) {
			b0 := ly0 + band*(ly1-ly0+1)/bands
			b1 := ly0 + (band+1)*(ly1-ly0+1)/bands
			for y := b0; y < b1; y++ {
				hy := y >> lightShift
				if lightRows[hy] == 0 && (hy+1 >= hh || lightRows[hy+1] == 0) {
					continue
				}
				rx0 := lightMinX[hy]
				rx1 := lightMaxX[hy]
				if hy+1 < hh && lightRows[hy+1] != 0 {
					if lightMinX[hy+1] < rx0 {
						rx0 = lightMinX[hy+1]
					}
					if lightMaxX[hy+1] > rx1 {
						rx1 = lightMaxX[hy+1]
					}
				}
				if rx1 < 0 {
					continue
				}
				rx0--
				rx1++
				if rx0 < 0 {
					rx0 = 0
				}
				if int(rx1) > hw-1 {
					rx1 = int32(hw - 1)
				}
				xa := int(rx0) << lightShift
				xb := (int(rx1) << lightShift) + lightScale - 1
				if xa < x0 {
					xa = x0
				}
				if xb > x1 {
					xb = x1
				}
				fy := float64(y)/float64(lightScale) - float64(hy)
				row0 := hy * hw
				row1 := row0
				if hy+1 < hh {
					row1 = (hy + 1) * hw
				}
				rowOut := y * SW
				for x := xa; x <= xb; x++ {
					hx := x >> lightShift
					fx := float64(x)/float64(lightScale) - float64(hx)
					a := float64(lightHalf[row0+hx])
					b := a
					if hx+1 < hw {
						b = float64(lightHalf[row0+hx+1])
					}
					c := a
					d := b
					if row1 != row0 {
						c = float64(lightHalf[row1+hx])
						d = c
						if hx+1 < hw {
							d = float64(lightHalf[row1+hx+1])
						}
					}
					top := a + (b-a)*fx
					bot := c + (d-c)*fx
					k := top + (bot-top)*fy
					if k <= 0.004 {
						continue
					}
					o := (rowOut + x) * 4
					if restore {
						if k > 1 {
							k = 1
						}
						lo := (rowOut + x) * 3
						v := float64(fbp[o+0])
						v += (float64(lbp[lo+0])*colR0 - v) * k
						if v < 0 {
							v = 0
						} else if v > 255 {
							v = 255
						}
						fbp[o+0] = byte(v)
						v = float64(fbp[o+1])
						v += (float64(lbp[lo+1])*colR1 - v) * k
						if v < 0 {
							v = 0
						} else if v > 255 {
							v = 255
						}
						fbp[o+1] = byte(v)
						v = float64(fbp[o+2])
						v += (float64(lbp[lo+2])*colR2 - v) * k
						if v < 0 {
							v = 0
						} else if v > 255 {
							v = 255
						}
						fbp[o+2] = byte(v)
					} else {
						v := float64(fbp[o+0]) + c0*k
						if v > 255 {
							v = 255
						}
						fbp[o+0] = byte(v)
						v = float64(fbp[o+1]) + c1*k
						if v > 255 {
							v = 255
						}
						fbp[o+1] = byte(v)
						v = float64(fbp[o+2]) + c2*k
						if v > 255 {
							v = 255
						}
						fbp[o+2] = byte(v)
					}
				}
			}
		})
	}
}

// applyFlashlight lights a soft cone in the centre of the view. When the
// world is darkened it blends each pixel toward its fully-lit colour, so
// the torch restores real colour rather than just adding grey brightness.
func applyFlashlight(strength float64) {
	cx := float64(SW) * 0.5
	cy := float64(SH) * 0.5
	invDiag := 1.0 / math.Sqrt(cx*cx+cy*cy)
	rangeMax := 26.0
	peak := 0.38 * strength
	restore := litActive && len(litBuf) == SW*SH*3
	parallelFor(func(band, bands int) {
		y0 := band * SH / bands
		y1 := (band + 1) * SH / bands
		for y := y0; y < y1; y++ {
			dy := (float64(y) - cy) * invDiag
			for x := 0; x < SW; x++ {
				idx := y*SW + x
				d := zbuf[idx]
				if d > 1e29 {
					continue
				}
				dx := (float64(x) - cx) * invDiag
				rad2 := dx*dx + dy*dy
				cone := math.Exp(-rad2 * 5.0)
				if cone < 0.012 {
					continue
				}
				fall := 1 - d/rangeMax
				if fall <= 0 {
					continue
				}
				if restore {
					// full colour up close, fading with distance
					k := cone * fall * strength * 1.5
					if k > 1 {
						k = 1
					}
					o := idx * 4
					lo := idx * 3
					fb[o+0] = clampByte(float64(fb[o+0]) + (float64(litBuf[lo+0])-float64(fb[o+0]))*k)
					fb[o+1] = clampByte(float64(fb[o+1]) + (float64(litBuf[lo+1])-float64(fb[o+1]))*k)
					fb[o+2] = clampByte(float64(fb[o+2]) + (float64(litBuf[lo+2])-float64(fb[o+2]))*k)
					continue
				}
				fall *= fall
				k := cone * fall * strength
				o := idx * 4
				kk := peak * k / strength
				fb[o+0] = clampByte(float64(fb[o+0]) + 255*kk)
				fb[o+1] = clampByte(float64(fb[o+1]) + 246*kk)
				fb[o+2] = clampByte(float64(fb[o+2]) + 214*kk)
			}
		}
	})
}

var aaTmp []byte

// applyAA is a cheap FXAA-style edge smoother. level 1 = light, 2 = strong.
func applyAA(level int) {
	if len(aaTmp) != SW*SH*4 {
		aaTmp = make([]byte, SW*SH*4)
	}
	copy(aaTmp, fb)
	luma := func(o int) float64 {
		return 0.299*float64(aaTmp[o]) + 0.587*float64(aaTmp[o+1]) + 0.114*float64(aaTmp[o+2])
	}
	passes := 1
	if level >= 2 {
		passes = 2
	}
	for p := 0; p < passes; p++ {
		if p > 0 {
			copy(aaTmp, fb)
		}
		parallelFor(func(band, bands int) {
			y0 := band * SH / bands
			y1 := (band + 1) * SH / bands
			for y := y0; y < y1; y++ {
				if y == 0 || y == SH-1 {
					continue
				}
				for x := 1; x < SW-1; x++ {
					o := (y*SW + x) * 4
					c := luma(o)
					n := luma(o - SW*4)
					s := luma(o + SW*4)
					w := luma(o - 4)
					e := luma(o + 4)
					mn := math.Min(c, math.Min(math.Min(n, s), math.Min(w, e)))
					mx := math.Max(c, math.Max(math.Max(n, s), math.Max(w, e)))
					contrast := mx - mn
					if contrast < 12 {
						continue // flat area: nothing to smooth
					}
					// which axis has the smaller contrast? that's the edge direction
					hv := math.Abs(n - s) // vertical neighbours differ
					hh := math.Abs(w - e) // horizontal neighbours differ
					var r1, g1, b1, r2, g2, b2 float64
					if hv < hh {
						// horizontal edge: blend up/down
						o1, o2 := o-SW*4, o+SW*4
						r1, g1, b1 = float64(aaTmp[o1]), float64(aaTmp[o1+1]), float64(aaTmp[o1+2])
						r2, g2, b2 = float64(aaTmp[o2]), float64(aaTmp[o2+1]), float64(aaTmp[o2+2])
					} else {
						// vertical edge: blend left/right
						o1, o2 := o-4, o+4
						r1, g1, b1 = float64(aaTmp[o1]), float64(aaTmp[o1+1]), float64(aaTmp[o1+2])
						r2, g2, b2 = float64(aaTmp[o2]), float64(aaTmp[o2+1]), float64(aaTmp[o2+2])
					}
					// blend weight grows with contrast, capped so detail survives
					k := math.Min(contrast/140, 0.3)
					if level >= 2 {
						k = math.Min(k*1.4, 0.45)
					}
					fb[o] = clampByte(float64(aaTmp[o])*(1-k) + (r1+r2)*0.5*k)
					fb[o+1] = clampByte(float64(aaTmp[o+1])*(1-k) + (g1+g2)*0.5*k)
					fb[o+2] = clampByte(float64(aaTmp[o+2])*(1-k) + (b1+b2)*0.5*k)
				}
			}
		})
	}
}

var sharpenTmp []byte

// applySharpen runs a 3x3 unsharp mask over the frame (clarity / crispness).
func applySharpen(amount float64) {
	if len(sharpenTmp) != SW*SH*4 {
		sharpenTmp = make([]byte, SW*SH*4)
	}
	copy(sharpenTmp, fb)
	a := amount * 1.4
	parallelFor(func(band, bands int) {
		y0 := band * SH / bands
		y1 := (band + 1) * SH / bands
		for y := y0; y < y1; y++ {
			ym := y - 1
			if ym < 0 {
				ym = 0
			}
			yp := y + 1
			if yp >= SH {
				yp = SH - 1
			}
			for x := 0; x < SW; x++ {
				xm := x - 1
				if xm < 0 {
					xm = 0
				}
				xp := x + 1
				if xp >= SW {
					xp = SW - 1
				}
				o := (y*SW + x) * 4
				for c := 0; c < 3; c++ {
					// 4-neighbour average
					s := float64(sharpenTmp[(ym*SW+x)*4+c]) +
						float64(sharpenTmp[(yp*SW+x)*4+c]) +
						float64(sharpenTmp[(y*SW+xm)*4+c]) +
						float64(sharpenTmp[(y*SW+xp)*4+c])
					avg := s * 0.25
					v := float64(sharpenTmp[o+c])
					fb[o+c] = clampByte(v + (v-avg)*a)
				}
			}
		}
	})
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
	// 1. bright pass + downsample
	parallelFor(func(band, bands int) {
		y0 := band * bh / bands
		y1 := (band + 1) * bh / bands
		for y := y0; y < y1; y++ {
			for x := 0; x < bw; x++ {
				var mr, mg, mb float64
				for sy := 0; sy < div; sy++ {
					py := y*div + sy
					if py >= SH {
						break
					}
					base := (py*SW + x*div) * 4
					for sx := 0; sx < div; sx++ {
						px := x*div + sx
						if px >= SW {
							break
						}
						o := base + sx*4
						r := float64(fb[o])
						g := float64(fb[o+1])
						b := float64(fb[o+2])
						if 0.2126*r+0.7152*g+0.0722*b > 110 {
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
	})
	// 2. horizontal blur
	parallelFor(func(band, bands int) {
		y0 := band * bh / bands
		y1 := (band + 1) * bh / bands
		for y := y0; y < y1; y++ {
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
	})
	// 3. vertical blur + additive combine
	parallelFor(func(band, bands int) {
		y0 := band * bh / bands
		y1 := (band + 1) * bh / bands
		for y := y0; y < y1; y++ {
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
				if br+bg+bb < 1.0 {
					continue
				}
				for sy := 0; sy < div; sy++ {
					py := y*div + sy
					if py >= SH {
						break
					}
					base := (py*SW + x*div) * 4
					for sx := 0; sx < div; sx++ {
						px := x*div + sx
						if px >= SW {
							break
						}
						o := base + sx*4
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
	})
}
