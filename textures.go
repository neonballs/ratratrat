package main

import "math/rand"

type Texture struct {
	Base   [256 * 3]byte
	Shaded [16][256 * 3]byte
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

func (t *Texture) build() {
	for l := 0; l < 16; l++ {
		f := float64(l) / 15.0
		if l == 0 {
			f = 0.06
		}
		for i := 0; i < 256; i++ {
			r := float64(t.Base[i*3+0]) * f
			g := float64(t.Base[i*3+1]) * f
			b := float64(t.Base[i*3+2]) * f
			qr, qg, qb := snapToPalette(r, g, b)
			t.Shaded[l][i*3+0] = qr
			t.Shaded[l][i*3+1] = qg
			t.Shaded[l][i*3+2] = qb
		}
	}
}

func setPx(t *Texture, x, y int, c [3]byte) {
	i := ((y&15)*16 + (x & 15)) * 3
	t.Base[i] = c[0]
	t.Base[i+1] = c[1]
	t.Base[i+2] = c[2]
}

// ---- procedural texture generators ----

func texBrick(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			row := y / 4
			off := (row % 2) * 4
			mortar := (y%4 == 0) || ((x+off)%8 == 0)
			base := 150.0 + r.Float64()*50
			if mortar {
				base = 70 + r.Float64()*30
			}
			sh := 0.85 + r.Float64()*0.3
			setPx(t, x, y, [3]byte{byte(clamp(base*sh, 0, 255)), byte(clamp(base*sh*0.62, 0, 255)), byte(clamp(base*sh*0.5, 0, 255))})
		}
	}
	t.build()
	return t
}

func texStone(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			v := 90 + r.Float64()*70
			if r.Intn(14) == 0 {
				v = 40 + r.Float64()*30
			}
			setPx(t, x, y, [3]byte{byte(v), byte(v * 0.96), byte(v * 0.92)})
		}
	}
	// crack line
	for x := 0; x < 16; x++ {
		y := 8 + (x%5)/2
		setPx(t, x, y, [3]byte{30, 30, 34})
	}
	t.build()
	return t
}

func texMetal(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			v := 70 + r.Float64()*24
			// panel border
			if x == 0 || x == 15 || y == 0 || y == 15 {
				v = 130 + r.Float64()*20
			}
			// rivets
			if (x == 3 || x == 12) && (y == 3 || y == 12) {
				v = 190
			}
			setPx(t, x, y, [3]byte{byte(v * 0.82), byte(v * 0.9), byte(v)})
		}
	}
	t.build()
	return t
}

func texTech(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			v := 50 + r.Float64()*20
			if y%6 == 0 {
				v = 120
			}
			if x%8 == 0 && y > 4 {
				v = 140
			}
			// green status lights
			if y >= 12 && y <= 13 && (x == 4 || x == 5 || x == 11) {
				setPx(t, x, y, [3]byte{90, 220, 120})
				continue
			}
			setPx(t, x, y, [3]byte{byte(v * 0.7), byte(v * 0.95), byte(v)})
		}
	}
	t.build()
	return t
}

func texConcrete(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			v := 120 + r.Float64()*40
			if r.Intn(20) == 0 {
				v -= 50
			}
			setPx(t, x, y, [3]byte{byte(v), byte(v), byte(v * 0.96)})
		}
	}
	t.build()
	return t
}

func texDirt(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			v := 80 + r.Float64()*50
			setPx(t, x, y, [3]byte{byte(v * 0.95), byte(v * 0.72), byte(v * 0.48)})
		}
	}
	t.build()
	return t
}

func texGrass(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			v := 70 + r.Float64()*60
			setPx(t, x, y, [3]byte{byte(v * 0.5), byte(v), byte(v * 0.42)})
		}
	}
	t.build()
	return t
}

func texHazard(seed int64) *Texture {
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			stripe := ((x + y) / 4) % 2 == 0
			if stripe {
				setPx(t, x, y, [3]byte{230, 190, 40})
			} else {
				setPx(t, x, y, [3]byte{30, 30, 30})
			}
		}
	}
	t.build()
	return t
}

func texFloor(seed int64) *Texture {
	r := rand.New(rand.NewSource(seed))
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			v := 96 + r.Float64()*26
			if x == 0 || y == 0 || x == 8 || y == 8 {
				v = 60 + r.Float64()*16
			}
			setPx(t, x, y, [3]byte{byte(v * 0.8), byte(v * 0.8), byte(v * 0.86)})
		}
	}
	t.build()
	return t
}

func texFlag(seed int64) *Texture {
	t := &Texture{}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			setPx(t, x, y, [3]byte{220, 40, 40})
		}
	}
	// white cross
	for i := 0; i < 16; i++ {
		setPx(t, i, 8, [3]byte{240, 240, 240})
		setPx(t, 8, i, [3]byte{240, 240, 240})
	}
	t.build()
	return t
}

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
	textures = []*Texture{
		texBrick(1), texStone(2), texMetal(3), texTech(4), texConcrete(5),
		texDirt(6), texGrass(7), texHazard(8), texFloor(9), texFlag(10),
	}
}
