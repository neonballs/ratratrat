package ratratrat

import "math"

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

type Box struct {
	Min, Max Vec3
	Tex      int
	NoClip   bool // decorative (flags etc) — not solid
	NoShadow bool // not a light blocker (ceiling cage: keeps the sun)

	// Baked light grids, one per face: (LNX+1) x (LNY+1) samples of the
	// light level (0..1), combining ambient, sun shadowing and hemisphere
	// occlusion. Face order matches FaceCorners: -X, +X, -Y, +Y, -Z, +Z.
	LNX [6]int
	LNY [6]int
	L   [6][]float64
}

// lightCell is the tessellation size (world units) for baked lighting.
const lightCell = 4.0

// SunDir is the direction the light comes from.
var SunDir = Vec3{0.35, 0.45, 0.82}.Norm()

var faceNormals = [6]Vec3{
	{-1, 0, 0}, {1, 0, 0}, {0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1},
}

// FaceCorners returns the 4 corners of face i in a fixed winding.
func (b Box) FaceCorners(i int) [4]Vec3 {
	x0, y0, z0 := b.Min.X, b.Min.Y, b.Min.Z
	x1, y1, z1 := b.Max.X, b.Max.Y, b.Max.Z
	switch i {
	case 0:
		return [4]Vec3{{x0, y0, z0}, {x0, y1, z0}, {x0, y1, z1}, {x0, y0, z1}}
	case 1:
		return [4]Vec3{{x1, y0, z0}, {x1, y0, z1}, {x1, y1, z1}, {x1, y1, z0}}
	case 2:
		return [4]Vec3{{x0, y0, z0}, {x0, y0, z1}, {x1, y0, z1}, {x1, y0, z0}}
	case 3:
		return [4]Vec3{{x0, y1, z0}, {x1, y1, z0}, {x1, y1, z1}, {x0, y1, z1}}
	case 4:
		return [4]Vec3{{x0, y0, z0}, {x1, y0, z0}, {x1, y1, z0}, {x0, y1, z0}}
	default:
		return [4]Vec3{{x0, y0, z1}, {x0, y1, z1}, {x1, y1, z1}, {x1, y0, z1}}
	}
}

// rayWorldExcept casts against all solid boxes except one index.
func (w *World) rayWorldExcept(o, d Vec3, maxT float64, skip int) (float64, bool) {
	best := maxT
	hit := false
	for i := range w.Boxes {
		if i == skip || w.Boxes[i].NoClip || w.Boxes[i].NoShadow {
			continue
		}
		t, _, ok := rayBox(o, d, w.Boxes[i], best)
		if ok && t < best {
			best = t
			hit = true
		}
	}
	return best, hit
}

// hemisphere sample directions in tangent space (z = up = normal)
var aoDirs = [][3]float64{
	{0, 0, 1},
	{0.72, 0, 0.69}, {-0.72, 0, 0.69}, {0, 0.72, 0.69}, {0, -0.72, 0.69},
	{0.5, 0.5, 0.71}, {-0.5, 0.5, 0.71}, {0.5, -0.5, 0.71}, {-0.5, -0.5, 0.71},
}

const (
	lightAmbient = 0.58 // light level with no sun at all
	lightRange   = 0.42 // added by full sun
	lightMin     = 0.34 // floor so nothing goes pitch black
	aoRadius     = 2.4
	aoStrength   = 0.50
)

// lightAt evaluates ambient + sun shadow + hemisphere occlusion at a point
// on a surface with the given normal (skipping the box that owns the face).
func (w *World) lightAt(p, n Vec3, skip int, diffuse float64) float64 {
	var t1 Vec3
	if math.Abs(n.Z) > 0.9 {
		t1 = Vec3{1, 0, 0}
	} else {
		t1 = Vec3{0, 0, 1}.Cross(n).Norm()
	}
	t2 := n.Cross(t1).Norm()
	occ := 0
	for _, d := range aoDirs {
		dir := t1.Mul(d[0]).Add(t2.Mul(d[1])).Add(n.Mul(d[2])).Norm()
		if _, hit := w.rayWorldExcept(p, dir, aoRadius, skip); hit {
			occ++
		}
	}
	ao := 1 - aoStrength*float64(occ)/float64(len(aoDirs))
	if ao < 0.62 {
		ao = 0.62
	}
	shadow := 1.0
	if diffuse > 0 {
		if _, hit := w.rayWorldExcept(p, SunDir, 80, skip); hit {
			shadow = 0.6
		}
	}
	l := (lightAmbient + lightRange*diffuse*shadow) * ao
	if l < lightMin {
		l = lightMin
	}
	if l > 1 {
		l = 1
	}
	return l
}

// BakeLights builds a light grid for every face of every box: ambient, sun
// shadowing and hemisphere occlusion, sampled on a coarse grid so that big
// surfaces (floors, walls) get gradients and contact shadows in corners.
func (w *World) BakeLights() {
	for bi := range w.Boxes {
		b := &w.Boxes[bi]
		for f := 0; f < 6; f++ {
			n := faceNormals[f]
			corners := b.FaceCorners(f)
			p0 := corners[0]
			e1 := corners[1].Sub(p0)
			e2 := corners[3].Sub(p0)
			nx := int(math.Ceil(e1.Len() / lightCell))
			ny := int(math.Ceil(e2.Len() / lightCell))
			if nx < 1 {
				nx = 1
			}
			if ny < 1 {
				ny = 1
			}
			if nx > 24 {
				nx = 24
			}
			if ny > 24 {
				ny = 24
			}
			b.LNX[f] = nx
			b.LNY[f] = ny
			grid := make([]float64, (nx+1)*(ny+1))
			diffuse := n.Dot(SunDir)
			if diffuse < 0 {
				diffuse = 0
			}
			for j := 0; j <= ny; j++ {
				v := float64(j) / float64(ny)
				for i := 0; i <= nx; i++ {
					u := float64(i) / float64(nx)
					p := p0.Add(e1.Mul(u)).Add(e2.Mul(v)).Add(n.Mul(0.04))
					grid[j*(nx+1)+i] = w.lightAt(p, n, bi, diffuse)
				}
			}
			b.L[f] = grid
		}
	}
}

type World struct {
	Name    string
	Boxes   []Box
	Spawns  []Vec3 // spawn points (feet)
	RedBase Vec3
	BluBase Vec3
	MinZ    float64
}

func bx(x0, y0, z0, x1, y1, z1 float64, tex int) Box {
	return Box{Min: V3(x0, y0, z0), Max: V3(x1, y1, z1), Tex: tex}
}

func (w *World) add(x0, y0, z0, x1, y1, z1 float64, tex int) {
	w.Boxes = append(w.Boxes, bx(x0, y0, z0, x1, y1, z1, tex))
}

// room adds floor, ceiling-less walls around a rectangle.
func (w *World) room(x0, y0, x1, y1, h float64, floorTex, wallTex int) {
	w.add(x0, y0, -1, x1, y1, 0, floorTex)
	w.add(x0, y0, 0, x0+1, y1, h, wallTex)
	w.add(x1-1, y0, 0, x1, y1, h, wallTex)
	w.add(x0, y0, 0, x1, y0+1, h, wallTex)
	w.add(x0, y1-1, 0, x1, y1, h, wallTex)
	// ceiling cage: keeps you inside the arena (no flying out the top).
	// NoShadow so the baked sun lighting on the floor below is unchanged.
	w.add(x0, y0, h, x1, y1, h+1, wallTex)
	w.Boxes[len(w.Boxes)-1].NoShadow = true
}

// stairs builds a staircase going in +X from (x,y,z).
func (w *World) stairs(x, y, z float64, n int, stepH, stepD, width float64, tex int, dirX float64) {
	for i := 0; i < n; i++ {
		x0 := x + dirX*float64(i)*stepD
		x1 := x0 + dirX*stepD
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		w.add(x0, y, z, x1, y+width, z+float64(i+1)*stepH, tex)
	}
}

// rayBox returns nearest t in [0,maxT], hit point and normal.
func rayBox(o, d Vec3, b Box, maxT float64) (float64, Vec3, bool) {
	tmin := 0.0
	tmax := maxT
	nrm := Vec3{}
	axes := [3][2]float64{
		{b.Min.X, b.Max.X}, {b.Min.Y, b.Max.Y}, {b.Min.Z, b.Max.Z},
	}
	oo := [3]float64{o.X, o.Y, o.Z}
	dd := [3]float64{d.X, d.Y, d.Z}
	for i := 0; i < 3; i++ {
		if math.Abs(dd[i]) < 1e-9 {
			if oo[i] < axes[i][0] || oo[i] > axes[i][1] {
				return 0, Vec3{}, false
			}
			continue
		}
		inv := 1 / dd[i]
		t1 := (axes[i][0] - oo[i]) * inv
		t2 := (axes[i][1] - oo[i]) * inv
		sign := -1.0
		if t1 > t2 {
			t1, t2 = t2, t1
			sign = 1.0
		}
		if t1 > tmin {
			tmin = t1
			switch i {
			case 0:
				nrm = Vec3{sign, 0, 0}
			case 1:
				nrm = Vec3{0, sign, 0}
			case 2:
				nrm = Vec3{0, 0, sign}
			}
		}
		if t2 < tmax {
			tmax = t2
		}
		if tmin > tmax {
			return 0, Vec3{}, false
		}
	}
	if tmin < 0 {
		return 0, Vec3{}, false
	}
	return tmin, nrm, true
}

// RayWorld is the exported ray cast against all solid boxes.
func (w *World) RayWorld(o, d Vec3, maxT float64) (float64, Vec3, bool) {
	return w.rayWorld(o, d, maxT)
}

// rayWorld casts against all solid boxes.
func (w *World) rayWorld(o, d Vec3, maxT float64) (float64, Vec3, bool) {
	best := maxT
	hit := false
	var bn Vec3
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		t, n, ok := rayBox(o, d, *b, best)
		if ok && t < best {
			best = t
			bn = n
			hit = true
		}
	}
	return best, bn, hit
}

// ---- map builders ----

func mapArena() *World {
	w := &World{Name: "arena"}
	w.room(-40, -40, 40, 40, 12, TEX_FLOOR, TEX_BRICK)

	// corner pillars
	for _, p := range [][2]float64{{-26, -26}, {-26, 26}, {26, -26}, {26, 26}} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 10, TEX_STONE)
	}
	// central raised platform
	w.add(-7, -7, 0, 7, 7, 4, TEX_METAL)
	w.stairs(15, -3, 0, 8, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-15, -3, 0, 8, 0.5, 1, 6, TEX_CONCRETE, 1)
	// platform top decor
	w.add(-3, -3, 4, 3, 3, 4.4, TEX_TECH)

	// cover crates
	w.add(-20, -8, 0, -16, -4, 2.5, TEX_METAL)
	w.add(16, 4, 0, 20, 8, 2.5, TEX_METAL)
	w.add(-8, 18, 0, -4, 22, 3, TEX_TECH)
	w.add(4, -22, 0, 8, -18, 3, TEX_TECH)
	w.add(-30, 0, 0, -28, 12, 5, TEX_HAZARD)
	w.add(28, -12, 0, 30, 0, 5, TEX_HAZARD)

	// elevated side ledges
	w.add(-38, 14, 0, -30, 30, 6, TEX_STONE)
	w.add(30, -30, 0, 38, -14, 6, TEX_STONE)

	w.Spawns = []Vec3{
		{-34, -34, 0.1}, {34, 34, 0.1}, {-34, 34, 0.1}, {34, -34, 0.1},
		{0, -34, 0.1}, {0, 34, 0.1}, {-34, 0, 0.1}, {34, 0, 0.1},
	}
	return w
}

func mapCTF() *World {
	w := &World{Name: "ctf"}
	w.room(-60, -34, 60, 34, 12, TEX_FLOOR, TEX_STONE)

	// base walls (red on -X, blue on +X)
	w.add(-52, -14, 0, -50, 14, 8, TEX_BRICK)
	w.add(50, -14, 0, 52, 14, 8, TEX_BRICK)

	// central bridge over a pit
	w.add(-14, -6, 0, 14, 6, 3, TEX_METAL)
	w.stairs(20, -3, 0, 6, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-20, -3, 0, 6, 0.5, 1, 6, TEX_CONCRETE, 1)
	w.add(-5, -5, 3, 5, 5, 4, TEX_TECH)

	// cover columns
	for _, p := range [][2]float64{{-30, -18}, {-30, 18}, {30, -18}, {30, 18}} {
		w.add(p[0]-1.5, p[1]-1.5, 0, p[0]+1.5, p[1]+1.5, 9, TEX_STONE)
	}
	// side lanes barriers
	w.add(-40, -26, 0, -36, -22, 3, TEX_HAZARD)
	w.add(36, 22, 0, 40, 26, 3, TEX_HAZARD)
	w.add(-40, 22, 0, -36, 26, 3, TEX_HAZARD)
	w.add(36, -26, 0, 40, -22, 3, TEX_HAZARD)

	// flag bases
	w.RedBase = V3(-44, 0, 0)
	w.BluBase = V3(44, 0, 0)

	w.Spawns = []Vec3{
		{-44, -8, 0.1}, {-44, 8, 0.1}, {44, -8, 0.1}, {44, 8, 0.1},
		{-30, 0, 0.1}, {30, 0, 0.1}, {0, -20, 0.1}, {0, 20, 0.1},
	}
	return w
}

func mapWaves() *World {
	w := &World{Name: "waves"}
	w.room(-34, -34, 34, 34, 12, TEX_DIRT, TEX_BRICK)

	// cover ring
	w.add(-18, -18, 0, -14, -14, 3, TEX_METAL)
	w.add(14, 14, 0, 18, 18, 3, TEX_METAL)
	w.add(-18, 14, 0, -14, 18, 3, TEX_METAL)
	w.add(14, -18, 0, 18, -14, 3, TEX_METAL)

	// centre tower
	w.add(-3, -3, 0, 3, 3, 6, TEX_TECH)
	w.stairs(11, -2, 0, 8, 0.75, 1, 4, TEX_CONCRETE, -1)

	// outer ledges
	w.add(-32, 8, 0, -26, 26, 5, TEX_STONE)
	w.add(26, -26, 0, 32, -8, 5, TEX_STONE)
	w.add(-26, -32, 0, 8, -26, 5, TEX_STONE)

	w.Spawns = []Vec3{
		{0, 0, 0.1}, {-28, -28, 0.1}, {28, 28, 0.1}, {-28, 28, 0.1},
		{28, -28, 0.1}, {0, -28, 0.1}, {0, 28, 0.1}, {-28, 0, 0.1}, {28, 0, 0.1},
	}
	return w
}

// mapTDM is the big team-deathmatch arena: 180 x 110 units, mirrored
// left/right with red on -X and blue on +X, three lanes, raised side
// balconies, a central tower and a sunken mid pit crossed by bridges.
func mapTDM() *World {
	w := &World{Name: "tdm"}
	w.room(-90, -55, 90, 55, 16, TEX_FLOOR, TEX_CONCRETE)

	// ---- outer lane walls (long low barriers) ----
	for _, sy := range []float64{-1, 1} {
		y0 := sy * 30
		// long cover walls along the outer lanes
		w.add(-46, y0-2, 0, -20, y0+2, 4, TEX_BRICK)
		w.add(20, y0-2, 0, 46, y0+2, 4, TEX_BRICK)
	}

	// ---- base fortifications ----
	for _, sx := range []float64{-1, 1} {
		x := sx * 70
		// back wall with a doorway gap in the middle
		w.add(x-2, -20, 0, x+2, -6, 9, TEX_BRICK)
		w.add(x-2, 6, 0, x+2, 20, 9, TEX_BRICK)
		// corner bunkers
		w.add(x-sx*10-3, -40, 0, x-sx*10+3, -32, 7, TEX_STONE)
		w.add(x-sx*10-3, 32, 0, x-sx*10+3, 40, 7, TEX_STONE)
		// base platform (slightly raised)
		w.add(x-12, -14, 0, x+12, 14, 1, TEX_TECH)
	}

	// ---- central tower ----
	w.add(-9, -9, 0, 9, 9, 6, TEX_METAL)
	w.add(-4, -4, 6, 4, 4, 10, TEX_TECH)
	// ramps up to the tower on the 4 sides
	w.stairs(17, -4, 0, 8, 0.75, 1, 8, TEX_CONCRETE, -1)
	w.stairs(-17, -4, 0, 8, 0.75, 1, 8, TEX_CONCRETE, 1)
	// walkways from the tower to the side balconies
	w.add(-30, -4, 6, -9, 4, 6.6, TEX_METAL)
	w.add(9, -4, 6, 30, 4, 6.6, TEX_METAL)

	// ---- side balconies (raised ledges with ramps) ----
	for _, sy := range []float64{-1, 1} {
		y := sy * 46
		w.add(-34, y-6, 0, -14, y+6, 5, TEX_STONE)
		w.add(14, y-6, 0, 34, y+6, 5, TEX_STONE)
		// stairs up to each balcony
		w.stairs(-44, y-3, 0, 10, 0.5, 1, 6, TEX_CONCRETE, 1)
		w.stairs(44, y-3, 0, 10, 0.5, 1, 6, TEX_CONCRETE, -1)
	}

	// ---- pillars / cover in the mid field ----
	for _, p := range [][2]float64{
		{-40, -14}, {-40, 14}, {40, -14}, {40, 14},
		{-24, -22}, {-24, 22}, {24, -22}, {24, 22},
	} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 11, TEX_STONE)
	}

	// ---- mid field crates and hazard blocks ----
	for _, p := range [][2]float64{
		{-30, 0}, {30, 0}, {-52, -26}, {52, 26}, {-52, 26}, {52, -26},
		{-14, -30}, {14, 30}, {-14, 30}, {14, -30},
	} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 3, TEX_METAL)
	}
	w.add(-56, -6, 0, -52, 6, 5, TEX_HAZARD)
	w.add(52, -6, 0, 56, 6, 5, TEX_HAZARD)

	// ---- corner blocks ----
	for _, cx := range []float64{-80, 80} {
		for _, cy := range []float64{-46, 46} {
			w.add(cx-6, cy-6, 0, cx+6, cy+6, 6, TEX_TECH)
		}
	}

	// ---- team bases (spawn zones) ----
	w.RedBase = V3(-78, 0, 0)
	w.BluBase = V3(78, 0, 0)

	// ---- spawn points: red on -X, blue on +X ----
	for _, sy := range []float64{-40, -22, 0, 22, 40} {
		w.Spawns = append(w.Spawns,
			V3(-80, sy, 0.1), // red side
			V3(80, sy, 0.1),  // blue side
		)
	}
	// mid spawns (auto-balanced)
	for _, p := range [][2]float64{{-30, -14}, {30, 14}, {-30, 14}, {30, -14}} {
		w.Spawns = append(w.Spawns, V3(p[0], p[1], 0.1))
	}
	return w
}
