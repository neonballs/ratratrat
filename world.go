package ratratrat

import (
	"math"
	"runtime"
	"sync"
)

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

// StairInfo describes one staircase in the world.
type StairInfo struct {
	X, Y  float64 // foot of the stairs
	Dir   int     // 0=+X 1=-X 2=+Y 3=-Y
	Steps int
	Width float64
	Run   float64
	Rise  float64
	Land  float64
	Top   float64 // height of the landing
}

type Box struct {
	Min, Max Vec3
	Tex      int
	NoClip   bool // decorative (flags etc) — not solid
	NoShadow bool // not a light blocker (ceiling cage: keeps the sun)
	Wall     bool // dynamic builder barricade (managed by Game.Walls)
	Stair    bool // a step/landing of a walkable staircase
	NoNav    bool // off-limits to the bot nav grid (stairs: player-only verticality)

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
		t, _, ok := rayBox(o, d, &w.Boxes[i], best)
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
	// boxes are independent: bake them on all cores (the big maps have
	// 100+ boxes and would otherwise stall the match start for ~300 ms)
	workers := runtime.GOMAXPROCS(0)
	if workers < 1 {
		workers = 1
	}
	if workers > 16 {
		workers = 16
	}
	var wg sync.WaitGroup
	next := make(chan int, len(w.Boxes))
	for i := range w.Boxes {
		next <- i
	}
	close(next)
	wg.Add(workers)
	for k := 0; k < workers; k++ {
		go func() {
			defer wg.Done()
			for bi := range next {
				w.bakeBox(bi)
			}
		}()
	}
	wg.Wait()
}

// bakeBox builds the light grid for one box.
func (w *World) bakeBox(bi int) {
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

type World struct {
	Name    string
	Boxes   []Box
	Spawns  []Vec3 // spawn points (feet)
	RedBase Vec3
	BluBase Vec3
	// Bomb defuse sites (A, B, C, ...) and their capture radius.
	BombSites []Vec3

	// Stairs records every staircase built into the map: the foot position,
	// the climb direction (0=+X 1=-X 2=+Y 3=-Y), the step count and the
	// landing height. Used by tests and by the HUD minimap.
	Stairs []StairInfo
	SiteR  float64
	MinZ   float64 // lowest floor in the map (void threshold)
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
func rayBox(o, d Vec3, b *Box, maxT float64) (float64, Vec3, bool) {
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
		t, n, ok := rayBox(o, d, b, best)
		if ok && t < best {
			best = t
			bn = n
			hit = true
		}
	}
	return best, bn, hit
}

// ---- map builders ----

// stairsY builds a staircase going in +Y from (x,y,z).
func (w *World) stairsY(x, y, z float64, n int, stepH, stepD, width float64, tex int, dirY float64) {
	for i := 0; i < n; i++ {
		y0 := y + dirY*float64(i)*stepD
		y1 := y0 + dirY*stepD
		if y0 > y1 {
			y0, y1 = y1, y0
		}
		w.add(x, y0, z, x+width, y1, z+float64(i+1)*stepH, tex)
	}
}

// mapArena is the massive free-for-all arena: 200 x 200 units. A raised
// central platform with stairs on all four sides, four corner towers with
// stairs, pillar clusters and cover blocks spread over the floor.
func mapArena() *World {
	w := &World{Name: "arena"}
	w.room(-100, -100, 100, 100, 16, TEX_FLOOR, TEX_BRICK)

	// ---- central platform (20 x 20, top z = 5) with stairs on 4 sides ----
	w.add(-10, -10, 0, 10, 10, 5, TEX_METAL)
	w.add(-4, -4, 5, 4, 4, 7.5, TEX_TECH)
	w.stairs(20, -3, 0, 10, 0.5, 1, 6, TEX_CONCRETE, -1)  // east stairs
	w.stairs(-20, -3, 0, 10, 0.5, 1, 6, TEX_CONCRETE, 1)  // west stairs
	w.stairsY(-3, 20, 0, 10, 0.5, 1, 6, TEX_CONCRETE, -1) // north stairs
	w.stairsY(-3, -20, 0, 10, 0.5, 1, 6, TEX_CONCRETE, 1) // south stairs

	// ---- four corner towers (12 x 12, top z = 10) with stairs facing in ----
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			x := sx * 70
			y := sy * 70
			w.add(x-6, y-6, 0, x+6, y+6, 10, TEX_STONE)
			if sx > 0 {
				// stairs on the -X face, rising toward +X
				w.stairs(x-6-20, y-4, 0, 20, 0.5, 1, 8, TEX_CONCRETE, 1)
			} else {
				// stairs on the +X face, rising toward -X
				w.stairs(x+6+20, y-4, 0, 20, 0.5, 1, 8, TEX_CONCRETE, -1)
			}
		}
	}

	// ---- pillar clusters around the platform ----
	for _, p := range [][2]float64{
		{-34, -34}, {-34, 34}, {34, -34}, {34, 34},
		{-34, 0}, {34, 0}, {0, -34}, {0, 34},
	} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 12, TEX_STONE)
	}

	// ---- cover blocks / crates ----
	for _, p := range [][2]float64{
		{-58, -20}, {-58, 20}, {58, -20}, {58, 20},
		{-20, -58}, {20, -58}, {-20, 58}, {20, 58},
		{-46, -58}, {46, 58}, {-46, 58}, {46, -58},
	} {
		w.add(p[0]-3, p[1]-3, 0, p[0]+3, p[1]+3, 3, TEX_METAL)
	}

	// ---- hazard walls ----
	w.add(-88, -6, 0, -84, 6, 6, TEX_HAZARD)
	w.add(84, -6, 0, 88, 6, 6, TEX_HAZARD)
	w.add(-6, -88, 0, 6, -84, 6, TEX_HAZARD)
	w.add(-6, 84, 0, 6, 88, 6, TEX_HAZARD)

	// ---- raised side ledges ----
	w.add(-98, 26, 0, -88, 54, 4, TEX_STONE)
	w.add(88, -54, 0, 98, -26, 4, TEX_STONE)

	w.Spawns = []Vec3{
		{-92, -92, 0.1}, {92, 92, 0.1}, {-92, 92, 0.1}, {92, -92, 0.1},
		{0, -92, 0.1}, {0, 92, 0.1}, {-92, 0, 0.1}, {92, 0, 0.1},
		{-92, -70, 0.1}, {92, 70, 0.1}, {-92, 70, 0.1}, {92, -70, 0.1},
	}
	w.dress()
	return w
}

// mapCTF is the massive capture-the-flag arena: 240 x 120 units, red base on
// -X and blue on +X, a central bridge, cover columns and side lanes.
func mapCTF() *World {
	w := &World{Name: "ctf"}
	w.room(-120, -60, 120, 60, 16, TEX_FLOOR, TEX_STONE)

	// ---- base walls (red on -X, blue on +X), doorway in the middle ----
	for _, sx := range []float64{-1, 1} {
		x := sx * 96
		w.add(x-2, -24, 0, x+2, -8, 10, TEX_BRICK)
		w.add(x-2, 8, 0, x+2, 24, 10, TEX_BRICK)
		// corner bunkers
		w.add(x-sx*14-3, -44, 0, x-sx*14+3, -36, 8, TEX_STONE)
		w.add(x-sx*14-3, 36, 0, x-sx*14+3, 44, 8, TEX_STONE)
	}

	// ---- central bridge ----
	w.add(-18, -8, 0, 18, 8, 3, TEX_METAL)
	w.stairs(24, -4, 0, 6, 0.5, 1, 8, TEX_CONCRETE, -1)
	w.stairs(-24, -4, 0, 6, 0.5, 1, 8, TEX_CONCRETE, 1)
	w.add(-6, -6, 3, 6, 6, 4.5, TEX_TECH)

	// ---- cover columns ----
	for _, p := range [][2]float64{{-52, -30}, {-52, 30}, {52, -30}, {52, 30}, {-30, -46}, {30, 46}, {-30, 46}, {30, -46}} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 11, TEX_STONE)
	}
	// ---- side lane barriers ----
	w.add(-70, -44, 0, -64, -38, 3, TEX_HAZARD)
	w.add(64, 38, 0, 70, 44, 3, TEX_HAZARD)
	w.add(-70, 38, 0, -64, 44, 3, TEX_HAZARD)
	w.add(64, -44, 0, 70, -38, 3, TEX_HAZARD)

	// ---- crates ----
	for _, p := range [][2]float64{{-76, -16}, {-76, 16}, {76, -16}, {76, 16}, {-40, 0}, {40, 0}} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 3, TEX_METAL)
	}

	// flag bases
	w.RedBase = V3(-108, 0, 0)
	w.BluBase = V3(108, 0, 0)

	w.Spawns = []Vec3{
		{-108, -10, 0.1}, {-108, 10, 0.1}, {108, -10, 0.1}, {108, 10, 0.1},
		{-108, -26, 0.1}, {-108, 26, 0.1}, {108, -26, 0.1}, {108, 26, 0.1},
		{-58, 0, 0.1}, {58, 0, 0.1}, {0, -44, 0.1}, {0, 44, 0.1},
	}
	w.dress()
	return w
}

// mapWaves is the massive waves arena: 160 x 160 units, a centre tower, four
// quadrant platforms with stairs, cover blocks and outer ledges.
func mapWaves() *World {
	w := &World{Name: "waves"}
	w.room(-80, -80, 80, 80, 14, TEX_DIRT, TEX_BRICK)

	// ---- centre tower (12 x 12, top z = 6) with stairs on 4 sides ----
	w.add(-6, -6, 0, 6, 6, 6, TEX_TECH)
	w.add(-2, -2, 6, 2, 2, 8, TEX_METAL)
	w.stairs(18, -3, 0, 12, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-18, -3, 0, 12, 0.5, 1, 6, TEX_CONCRETE, 1)
	w.stairsY(-3, 18, 0, 12, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairsY(-3, -18, 0, 12, 0.5, 1, 6, TEX_CONCRETE, 1)

	// ---- four quadrant platforms (14 x 14, top z = 4) ----
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			x := sx * 46
			y := sy * 46
			w.add(x-7, y-7, 0, x+7, y+7, 4, TEX_STONE)
			// stairs on the face toward the centre
			if sx > 0 {
				w.stairs(x-7-8, y-3, 0, 8, 0.5, 1, 6, TEX_CONCRETE, 1)
			} else {
				w.stairs(x+7+8, y-3, 0, 8, 0.5, 1, 6, TEX_CONCRETE, -1)
			}
		}
	}

	// ---- cover blocks ----
	for _, p := range [][2]float64{
		{-24, -24}, {-24, 24}, {24, -24}, {24, 24},
		{-24, 0}, {24, 0}, {0, -24}, {0, 24},
		{-68, 0}, {68, 0}, {0, -68}, {0, 68},
	} {
		w.add(p[0]-3, p[1]-3, 0, p[0]+3, p[1]+3, 3, TEX_METAL)
	}

	// ---- outer ledges ----
	w.add(-78, 20, 0, -68, 44, 5, TEX_STONE)
	w.add(68, -44, 0, 78, -20, 5, TEX_STONE)

	w.Spawns = []Vec3{
		{-24, 12, 0.1}, {-70, -70, 0.1}, {70, 70, 0.1}, {-70, 70, 0.1},
		{70, -70, 0.1}, {0, -76, 0.1}, {0, 76, 0.1}, {-76, 0, 0.1}, {76, 0, 0.1},
		{-70, -36, 0.1}, {70, 36, 0.1}, {-64, 36, 0.1}, {60, -36, 0.1},
	}
	w.dress()
	return w
}

// mapTDM is the team-deathmatch arena: 120 x 76 units (smaller than the
// other maps), red on -X and blue on +X, a central tower, side balconies.
func mapTDM() *World {
	w := &World{Name: "tdm"}
	w.room(-60, -38, 60, 38, 12, TEX_FLOOR, TEX_CONCRETE)

	// ---- base fortifications ----
	for _, sx := range []float64{-1, 1} {
		x := sx * 46
		w.add(x-2, -14, 0, x+2, -5, 8, TEX_BRICK)
		w.add(x-2, 5, 0, x+2, 14, 8, TEX_BRICK)
		// corner bunkers
		w.add(x-sx*10-3, -30, 0, x-sx*10+3, -24, 6, TEX_STONE)
		w.add(x-sx*10-3, 24, 0, x-sx*10+3, 30, 6, TEX_STONE)
		// base platform
		w.add(x-9, -10, 0, x+9, 10, 1, TEX_TECH)
	}

	// ---- central tower ----
	w.add(-6, -6, 0, 6, 6, 5, TEX_METAL)
	w.add(-3, -3, 5, 3, 3, 8, TEX_TECH)
	w.stairs(14, -3, 0, 8, 0.625, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-14, -3, 0, 8, 0.625, 1, 6, TEX_CONCRETE, 1)
	// walkways from the tower to the side balconies
	w.add(-24, -3, 5, -6, 3, 5.6, TEX_METAL)
	w.add(6, -3, 5, 24, 3, 5.6, TEX_METAL)

	// ---- side balconies (raised ledges with stairs) ----
	for _, sy := range []float64{-1, 1} {
		y := sy * 30
		w.add(-26, y-5, 0, -10, y+5, 4, TEX_STONE)
		w.add(10, y-5, 0, 26, y+5, 4, TEX_STONE)
		w.stairs(-32, y-3, 0, 8, 0.5, 1, 6, TEX_CONCRETE, 1)
		w.stairs(32, y-3, 0, 8, 0.5, 1, 6, TEX_CONCRETE, -1)
	}

	// ---- pillars / cover ----
	for _, p := range [][2]float64{{-30, -12}, {-30, 12}, {30, -12}, {30, 12}, {-18, 0}, {18, 0}} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 9, TEX_STONE)
	}
	// crates and hazard blocks
	for _, p := range [][2]float64{{-40, -20}, {40, 20}, {-40, 20}, {40, -20}} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 3, TEX_METAL)
	}
	w.add(-40, -8, 0, -36, -2, 4, TEX_HAZARD)
	w.add(36, 2, 0, 40, 8, 4, TEX_HAZARD)

	// ---- team bases (spawn zones, on top of the 1-unit base platforms) ----
	w.RedBase = V3(-52, 0, 1.1)
	w.BluBase = V3(52, 0, 1.1)

	for _, sy := range []float64{-8, 0, 8} {
		w.Spawns = append(w.Spawns,
			V3(-52, sy, 1.1),
			V3(52, sy, 1.1),
		)
	}
	for _, sy := range []float64{-28, 28} {
		w.Spawns = append(w.Spawns,
			V3(-52, sy, 0.1),
			V3(52, sy, 0.1),
		)
	}
	for _, p := range [][2]float64{{-20, -12}, {20, 12}, {-20, 12}, {20, -12}} {
		w.Spawns = append(w.Spawns, V3(p[0], p[1], 0.1))
	}
	w.dress()
	return w
}
