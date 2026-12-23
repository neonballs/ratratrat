package main

import (
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// GPU post-processing: the per-pixel effects that used to run on the CPU
// (brightness/contrast, saturation, unsharp mask, anti-aliasing, bloom and
// fisheye) are done by a Kage shader when the framebuffer is blitted to the
// screen. The software lighting passes (orb lights, flashlight) still run on
// the CPU because they need the depth buffer and the lit-colour buffer.

const postShaderSrc = `//kage:unit pixels

package main

var Brightness float
var Contrast float
var Saturation float
var Sharpness float
var AA float
var Bloom float
var Fisheye float

func luma(c vec3) float {
	return 0.299*c.r + 0.587*c.g + 0.114*c.b
}

// bilinear sample of the framebuffer at pixel position p (in src pixels)
func sample(p vec2) vec4 {
	size := imageSrc0Size()
	q := clamp(p, vec2(0, 0), size-vec2(1, 1))
	p0 := floor(q)
	f := q - p0
	o := imageSrc0Origin()
	c00 := imageSrc0UnsafeAt(o + p0)
	c10 := imageSrc0UnsafeAt(o + p0 + vec2(1, 0))
	c01 := imageSrc0UnsafeAt(o + p0 + vec2(0, 1))
	c11 := imageSrc0UnsafeAt(o + p0 + vec2(1, 1))
	return mix(mix(c00, c10, f.x), mix(c01, c11, f.x), f.y)
}

func Fragment(dstPos vec4, src0Pos vec2, color vec4) vec4 {
	size := imageSrc0Size()
	origin := imageSrc0Origin()
	p := src0Pos - origin

	// --- fisheye (barrel distortion) ---
	if Fisheye > 0.001 {
		c := size * 0.5
		u := (p.x - c.x) / c.x
		v := (p.y - c.y) / c.y
		r2 := u*u + v*v
		s := 1.0 / (1.0 + Fisheye*0.55*r2)
		p = vec2(u*s*c.x + c.x, v*s*c.y + c.y)
		if p.x < 0 || p.y < 0 || p.x > size.x-1 || p.y > size.y-1 {
			return vec4(0, 0, 0, 1)
		}
	}

	c0 := sample(p)
	rgb := c0.rgb

	// --- brightness / contrast / saturation ---
	rgb = (rgb-0.5)*Contrast + 0.5
	rgb = rgb * Brightness
	if Saturation != 1.0 {
		l := luma(rgb)
		rgb = mix(vec3(l), rgb, Saturation)
	}

	// --- sharpness (unsharp mask) ---
	if Sharpness > 0.001 {
		avg := (sample(p+vec2(1, 0)).rgb + sample(p-vec2(1, 0)).rgb + sample(p+vec2(0, 1)).rgb + sample(p-vec2(0, 1)).rgb) * 0.25
		rgb = rgb + (rgb-avg)*Sharpness*1.4
	}

	// --- anti-aliasing (edge-aware blend) ---
	if AA > 0.001 {
		cn := sample(p + vec2(0, -1)).rgb
		cs := sample(p + vec2(0, 1)).rgb
		cw := sample(p + vec2(-1, 0)).rgb
		ce := sample(p + vec2(1, 0)).rgb
		ln := luma(cn)
		ls := luma(cs)
		lw := luma(cw)
		le := luma(ce)
		lc := luma(rgb)
		mn := min(lc, min(min(ln, ls), min(lw, le)))
		mx := max(lc, max(max(ln, ls), max(lw, le)))
		contrast := mx - mn
		if contrast > 0.047 {
			var a vec3
			var b vec3
			if abs(ln-ls) < abs(lw-le) {
				a = cn
				b = cs
			} else {
				a = cw
				b = ce
			}
			k := min(contrast/0.5, 0.3) * AA
			rgb = mix(rgb, (a+b)*0.5, k)
		}
	}

	// --- bloom (bright taps on two rings) ---
	if Bloom > 0.001 {
		acc := vec3(0, 0, 0)
		for i := 0; i < 8; i++ {
			ang := float(i) * 0.785398
			d := vec2(cos(ang), sin(ang))
			c1 := sample(p + d*3.0).rgb
			if luma(c1) > 0.43 {
				acc += c1
			}
			c2 := sample(p + d*7.0).rgb
			if luma(c2) > 0.43 {
				acc += c2
			}
		}
		rgb = rgb + acc*(Bloom*0.05)
	}

	return vec4(clamp(rgb, 0, 1), 1)
}
`

var (
	postShader    *ebiten.Shader
	postShaderErr error
	postShaderMu  sync.Mutex
	postShaderTry bool
)

// gpuPostReady compiles the shader lazily; returns nil if unavailable.
func gpuPostReady() *ebiten.Shader {
	postShaderMu.Lock()
	defer postShaderMu.Unlock()
	if !postShaderTry {
		postShaderTry = true
		postShader, postShaderErr = ebiten.NewShader([]byte(postShaderSrc))
	}
	return postShader
}

// gpuPostShader returns the shader when the GPU path should be used, else nil.
func gpuPostShader() *ebiten.Shader {
	if !settings.GPUPost {
		return nil
	}
	return gpuPostReady()
}

// drawPostGPU draws the framebuffer to the screen through the post shader.
func drawPostGPU(screen *ebiten.Image, sh *ebiten.Shader) {
	// The shader rect must match the source image exactly (Ebiten panics
	// otherwise). Draw it at framebuffer size and scale to the layout size.
	op := &ebiten.DrawRectShaderOptions{}
	op.Images[0] = screenImg
	op.GeoM.Scale(float64(SCRW)/float64(SW), float64(SCRH)/float64(SH))
	op.Uniforms = map[string]any{
		"Brightness": settings.Brightness,
		"Contrast":   settings.Contrast,
		"Saturation": settings.Saturation,
		"Sharpness":  settings.Sharpness,
		"AA":         float64(settings.AA) * 0.75,
		"Bloom":      settings.Bloom,
		"Fisheye":    settings.Fisheye,
	}
	screen.DrawRectShader(SW, SH, sh, op)
}
