package main

import (
	"math"
	"math/rand"
)

// TS is the texture size in texels (power of two; the rasterizer masks with TS-1).
const TS = 32

type Texture struct {
	Base   [TS * TS * 3]byte
	Shaded [16][TS * TS * 3]byte

	// Mips is the pre-shaded mip chain: Mips[0] is the full TS x TS texture,
	// Mips[1] is TS/2, etc. down to 1x1. Used to stop distant textures
	// aliasing into moire line patterns.
	Mips []*MipLevel
}

// MipLevel holds the 16 shade levels of one mipmap level.
type MipLevel struct {
	N     int // texels per side
	Shade [16][]byte
}

// buildMips generates the mip chain from Shaded (call after build/buildRaw).
func (t *Texture) buildMips() {
	// level 0: copy of Shaded
	base := &MipLevel{N: TS}
	for l := 0; l < 16; l++ {
		base.Shade[l] = make([]byte, TS*TS*3)
		copy(base.Shade[l], t.Shaded[l][:])
	}
	t.Mips = []*MipLevel{base}
	n := TS
	for n > 1 {
		prev := t.Mips[len(t.Mips)-1]
		n /= 2
		cur := &MipLevel{N: n}
		for l := 0; l < 16; l++ {
			dst := make([]byte, n*n*3)
			src := prev.Shade[l]
			pn := prev.N
			for y := 0; y < n; y++ {
				for x := 0; x < n; x++ {
					// average the 2x2 block
					var r, g, b int
					for dy := 0; dy < 2; dy++ {
						for dx := 0; dx < 2; dx++ {
							i := ((y*2+dy)*pn + (x*2 + dx)) * 3
							r += int(src[i])
							g += int(src[i+1])
							b += int(src[i+2])
						}
					}
					o := (y*n + x) * 3
					dst[o] = byte((r + 2) / 4)
					dst[o+1] = byte((g + 2) / 4)
					dst[o+2] = byte((b + 2) / 4)
				}
			}
			cur.Shade[l] = dst
		}
		t.Mips = append(t.Mips, cur)
	}
}

// 32-colour retro palette (Quake-ish grime + a few accents).
var pal = [][3]byte{
	{0, 0, 0}, {14, 14, 22}, {28, 28, 42}, {44, 44, 62}, {62, 62, 84}, {86, 86, 110}, {114, 114, 138}, {146, 146, 166},
	{180, 180, 194}, {212, 212, 220}, {240, 240, 244}, {255, 255, 255},
	{58, 30, 28}, {92, 46, 38}, {124, 62, 46}, {158, 82, 52}, {192, 106, 60}, {224, 140, 78}, {242, 178, 104}, {250, 210, 136},
	{36, 60, 36}, {56, 86, 54}, {80, 112, 72}, {108, 140, 92}, {140, 164, 108},
	{38, 46, 70}, {56, 72, 104}, {80, 98, 140}, {108, 132, 176}, {140, 164, 208},
	{96, 80, 62}, {132, 112, 88},
}

func snapToPalette(r, g, b float64) (byte, byte, byte) {
	best := 0
	bd := 1e18
	for i, p := range pal {
		dr := r - float64(p[0])
		dg := g - float64(p[1])
		db := b - float64(p[2])
		d := dr*dr + dg*dg + db*db
		if d < bd {
			bd = d
			best = i
		}
	}
	p := pal[best]
	return p[0], p[1], p[2]
}

// build fills the 16 pre-shaded, palette-quantized copies of the texture.
// Low light levels are tinted slightly cool (blue) so shadows read as mood
// rather than just dimmed colour.
func (t *Texture) build() {
	for l := 0; l < 16; l++ {
		f := float64(l) / 15.0
		if l == 0 {
			f = 0.06
		}
		// cool tint fades out as the light level rises
		cool := 1 - f
		tr := 1 - 0.16*cool
		tg := 1 - 0.05*cool
		tb := 1 + 0.14*cool
		for i := 0; i < TS*TS; i++ {
			r := float64(t.Base[i*3+0]) * f * tr
			g := float64(t.Base[i*3+1]) * f * tg
			b := float64(t.Base[i*3+2]) * f * tb
			qr, qg, qb := snapToPalette(r, g, b)
			t.Shaded[l][i*3+0] = qr
			t.Shaded[l][i*3+1] = qg
			t.Shaded[l][i*3+2] = qb
		}
	}
	t.buildMips()
}

// buildRaw fills the 16 shaded copies WITHOUT palette snapping, so a
// specific colour (a player's collar) stays exactly that colour.
func (t *Texture) buildRaw() {
	for l := 0; l < 16; l++ {
		f := float64(l) / 15.0
		if l == 0 {
			f = 0.06
		}
		cool := 1 - f
		tr := 1 - 0.16*cool
		tg := 1 - 0.05*cool
		tb := 1 + 0.14*cool
		for i := 0; i < TS*TS; i++ {
			t.Shaded[l][i*3+0] = clampByte(float64(t.Base[i*3+0]) * f * tr)
			t.Shaded[l][i*3+1] = clampByte(float64(t.Base[i*3+1]) * f * tg)
			t.Shaded[l][i*3+2] = clampByte(float64(t.Base[i*3+2]) * f * tb)
		}
	}
	t.buildMips()
}

func setPx(t *Texture, x, y int, c [3]byte) {
	i := ((y&(TS-1))*TS + (x & (TS - 1))) * 3
	t.Base[i] = c[0]
	t.Base[i+1] = c[1]
	t.Base[i+2] = c[2]
}

func clampByte(v float64) byte {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return byte(v)
}

// mul scales a colour by a factor.
func mul(c [3]byte, f float64) [3]byte {
	return [3]byte{clampByte(float64(c[0]) * f), clampByte(float64(c[1]) * f), clampByte(float64(c[2]) * f)}
}

// ---- procedural texture generators (all TS x TS) ----

func texBrick(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	const bh = 8  // brick height
	const bw = 16 // brick width
	mortarC := [3]byte{74, 68, 70}
	// per-brick colour cache
	type tint struct{ f float64 }
	rowTints := make([][]tint, TS/bh)
	for ry := range rowTints {
		n := (TS / bw) + 1
		rowTints[ry] = make([]tint, n)
		for i := range rowTints[ry] {
			rowTints[ry][i] = tint{0.82 + r.Float64()*0.36}
		}
	}
	for y := 0; y < TS; y++ {
		ry := y / bh
		off := (ry % 2) * (bw / 2)
		for x := 0; x < TS; x++ {
			lx := (x + off) % bw
			ly := y % bh
			if ly == 0 || lx == 0 {
				// mortar with a little grain
				g := 0.85 + r.Float64()*0.3
				setPx(t, x, y, mul(mortarC, g))
				continue
			}
			bi := ((x + off) / bw) % len(rowTints[ry])
			f := rowTints[ry][bi].f
			// subtle top highlight and bottom shadow inside the brick
			if ly == 1 {
				f *= 1.14
			} else if ly == bh-1 {
				f *= 0.84
			}
			f *= 0.94 + r.Float64()*0.12
			base := [3]byte{158, 92, 66}
			setPx(t, x, y, mul(base, f))
		}
	}
	t.build()
	return t
}

func texStone(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	// two courses of large blocks with staggered seams
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			course := y / 16
			off := course * 8
			seam := (y%16 == 0) || ((x+off)%16 == 0)
			if seam {
				g := 0.7 + r.Float64()*0.25
				setPx(t, x, y, mul([3]byte{88, 88, 96}, g))
				continue
			}
			v := 118 + r.Float64()*22
			if (x+off)%16 == 1 || y%16 == 1 {
				v *= 1.1 // top/left edge catches light
			}
			if (x+off)%16 == 15 || y%16 == 15 {
				v *= 0.86
			}
			// faint mottling
			if r.Intn(9) == 0 {
				v *= 0.9
			}
			setPx(t, x, y, [3]byte{clampByte(v * 0.96), clampByte(v * 0.97), clampByte(v * 1.02)})
		}
	}
	t.build()
	return t
}

func texMetal(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			v := 76 + r.Float64()*10
			// panel frame
			if x == 0 || x == TS-1 || y == 0 || y == TS-1 {
				v = 120 + r.Float64()*16
			}
			// bevel: light top/left, dark bottom/right
			if y == 1 || x == 1 {
				v *= 1.18
			}
			if y == TS-2 || x == TS-2 {
				v *= 0.72
			}
			// horizontal rib across the middle
			if y == 15 || y == 16 {
				v = 104
			}
			// rivets
			if (x == 4 || x == TS-5) && (y == 4 || y == TS-5) {
				v = 176
			} else if (x == 5 || x == TS-4) && (y == 5 || y == TS-4) {
				v = 132
			}
			setPx(t, x, y, [3]byte{clampByte(v * 0.84), clampByte(v * 0.92), clampByte(v * 1.02)})
		}
	}
	t.build()
	return t
}

func texTech(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			v := 46 + r.Float64()*8
			// panel border
			if x == 0 || y == 0 || x == TS-1 || y == TS-1 {
				v = 96
			}
			// vent slots on the left half
			if x >= 4 && x <= 13 && y >= 6 && y <= 25 && y%3 != 0 {
				v = 18
			}
			// indicator strip on the right
			if x >= 18 && x <= 27 && y >= 8 && y <= 10 {
				setPx(t, x, y, [3]byte{96, 226, 150})
				continue
			}
			if x >= 18 && x <= 27 && y >= 14 && y <= 16 {
				setPx(t, x, y, [3]byte{86, 170, 226})
				continue
			}
			if x >= 18 && x <= 27 && y >= 20 && y <= 22 {
				setPx(t, x, y, [3]byte{70, 96, 120})
				continue
			}
			setPx(t, x, y, [3]byte{clampByte(v * 0.66), clampByte(v * 0.92), clampByte(v * 1.08)})
		}
	}
	t.build()
	return t
}

func texConcrete(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			v := 126 + r.Float64()*14
			if r.Intn(17) == 0 {
				v -= 22
			}
			// formwork seam
			if y == 0 || y == 16 {
				v *= 0.82
			}
			setPx(t, x, y, [3]byte{clampByte(v), clampByte(v), clampByte(v * 0.97)})
		}
	}
	// a hairline crack
	for i := 0; i < 14; i++ {
		x := 6 + i
		y := 10 + (i*3)/5
		setPx(t, x, y, [3]byte{64, 64, 68})
	}
	t.build()
	return t
}

func texDirt(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			v := 96 + r.Float64()*22
			if r.Intn(23) == 0 {
				// pebble
				v = 150 + r.Float64()*30
			}
			setPx(t, x, y, [3]byte{clampByte(v * 1.02), clampByte(v * 0.76), clampByte(v * 0.50)})
		}
	}
	t.build()
	return t
}

func texGrass(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			v := 78 + r.Float64()*30
			// blades: vertical streaks
			if (x*7+y*3)%5 == 0 {
				v *= 1.22
			}
			if (x*3+y*11)%7 == 0 {
				v *= 0.82
			}
			setPx(t, x, y, [3]byte{clampByte(v * 0.48), clampByte(v), clampByte(v * 0.44)})
		}
	}
	t.build()
	return t
}

func texHazard(seed int64) *Texture {
	t := &Texture{}
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			stripe := ((x+y)/8)%2 == 0
			if stripe {
				setPx(t, x, y, [3]byte{228, 186, 44})
			} else {
				setPx(t, x, y, [3]byte{34, 34, 38})
			}
			// worn edges
			if y == 0 || y == TS-1 {
				setPx(t, x, y, [3]byte{60, 56, 52})
			}
		}
	}
	t.build()
	return t
}

func texFloor(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			// 2x2 tiles of 16x16 with grout
			lx, ly := x%16, y%16
			if lx == 0 || ly == 0 {
				v := 52 + r.Float64()*10
				setPx(t, x, y, [3]byte{clampByte(v), clampByte(v), clampByte(v * 1.08)})
				continue
			}
			v := 88 + r.Float64()*12
			if lx == 1 || ly == 1 {
				v *= 1.12
			}
			if lx == 15 || ly == 15 {
				v *= 0.84
			}
			if r.Intn(21) == 0 {
				v *= 0.86 // wear
			}
			setPx(t, x, y, [3]byte{clampByte(v * 0.80), clampByte(v * 0.84), clampByte(v * 0.96)})
		}
	}
	t.build()
	return t
}

func texFlag(seed int64) *Texture {
	t := &Texture{}
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			setPx(t, x, y, [3]byte{214, 46, 46})
		}
	}
	for i := 0; i < TS; i++ {
		for k := -1; k <= 1; k++ {
			setPx(t, i, 16+k, [3]byte{242, 242, 242})
			setPx(t, 16+k, i, [3]byte{242, 242, 242})
		}
	}
	t.build()
	return t
}

// texSmoke is a chunky dark-grey smoke texture for the smoke sphere membrane.
func texSmoke(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	// blotchy greys with a few darker wisps
	for y := 0; y < TS; y++ {
		for x := 0; x < TS; x++ {
			v := 92 + r.Float64()*38
			// large soft blobs
			blob := math.Sin(float64(x)/TS*2*math.Pi*2+float64(r.Intn(3))) * math.Cos(float64(y)/TS*2*math.Pi*2)
			v += blob * 14
			if r.Intn(11) == 0 {
				v -= 26
			}
			if v < 40 {
				v = 40
			}
			if v > 170 {
				v = 170
			}
			setPx(t, x, y, [3]byte{byte(v), byte(v), byte(v * 1.04)})
		}
	}
	t.build()
	return t
}

var smokeTex *Texture

var textures []*Texture

const (
	TEX_BRICK = iota
	TEX_STONE
	TEX_METAL
	TEX_TECH
	TEX_CONCRETE
	TEX_DIRT
	TEX_GRASS
	TEX_HAZARD
	TEX_FLOOR
	TEX_FLAG
)

func buildTextures() {
	smokeTex = texSmoke(77)
	textures = []*Texture{
		texBrick(1), texStone(2), texMetal(3), texTech(4), texConcrete(5),
		texDirt(6), texGrass(7), texHazard(8), texFloor(9), texFlag(10),
	}
}
