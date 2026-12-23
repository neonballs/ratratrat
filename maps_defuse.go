package ratratrat

import "math"

// ---- BOMB DEFUSE maps (streets, corners to hold, three sites) ----
//
// Every map is built as streets between solid building blocks: the blocks
// are the corners you camp, the lanes are the rotations. Attackers spawn at
// RedBase (usually -X), defenders at BluBase (usually +X), and three bomb
// sites (A, B, C) sit in pockets between the blocks so the defence has to
// split up and the attack has to pick one.

// bombSitePad marks a bomb site in the world: a hazard-striped floor pad
// inside the capture radius plus four corner posts so the zone reads from
// across the map. The pad is 0.04 high so it never blocks walking.
// ---- staircases ----
//
// A staircase is a run of solid steps, each `rise` taller and `run` deeper
// than the last, capped by a flat landing at the top. `rise` must stay under
// STEP_UP so an actor simply walks up it (tryStepUp does the lifting).
// The landing is a real platform: you can stand on it, shoot from it and
// drop off it. `dir` is the direction you climb: 0=+X 1=-X 2=+Y 3=-Y.

// stairBox adds one step/landing box in stair-local coordinates.
func (w *World) stairBox(tex int, x, y, ux, uy, px, py, a0, a1, width, top float64) {
	x0, y0 := math.Inf(1), math.Inf(1)
	x1, y1 := math.Inf(-1), math.Inf(-1)
	for _, al := range []float64{a0, a1} {
		for _, ac := range []float64{-width / 2, width / 2} {
			cx := x + ux*al + px*ac
			cy := y + uy*al + py*ac
			x0, x1 = math.Min(x0, cx), math.Max(x1, cx)
			y0, y1 = math.Min(y0, cy), math.Max(y1, cy)
		}
	}
	w.add(x0, y0, 0, x1, y1, top, tex)
	b := &w.Boxes[len(w.Boxes)-1]
	b.Stair = true
	b.NoNav = true // bots stay on the ground floor and route around stairs
}

// staircase builds `steps` steps climbing away from (x,y) in `dir`, `width`
// wide, each `run` deep and `rise` high, with a `land`-deep landing at the
// top. It returns the height of the landing.
func (w *World) staircase(tex int, x, y float64, dir int, steps int, width, run, rise, land float64) float64 {
	ux, uy := 0.0, 1.0
	switch dir {
	case 0:
		ux, uy = 1, 0
	case 1:
		ux, uy = -1, 0
	case 2:
		ux, uy = 0, 1
	case 3:
		ux, uy = 0, -1
	}
	px, py := -uy, ux
	for i := 0; i < steps; i++ {
		w.stairBox(tex, x, y, ux, uy, px, py, float64(i)*run, float64(i+1)*run, width, float64(i+1)*rise)
	}
	top := float64(steps) * rise
	w.stairBox(tex, x, y, ux, uy, px, py, float64(steps)*run, float64(steps)*run+land, width, top)
	w.Stairs = append(w.Stairs, StairInfo{X: x, Y: y, Dir: dir, Steps: steps, Width: width, Run: run, Rise: rise, Land: land, Top: top})
	return top
}

// roofStair builds a full-height staircase from (x,y) climbing `dir` up to
// `top`, i.e. from the street onto a building roof. The step rise is derived
// from the height so the landing finishes exactly at roof level, and every
// box is flagged NoNav so bots keep routing around it at ground level.
func (w *World) roofStair(tex int, x, y float64, dir int, top, width, run, land float64) {
	steps := int(math.Ceil(top / 0.55))
	rise := top / float64(steps)
	w.staircase(tex, x, y, dir, steps, width, run, rise, land)
}

func (w *World) bombSitePad(c Vec3, r float64) {
	w.add(c.X-r, c.Y-r, 0, c.X+r, c.Y+r, 0.04, TEX_HAZARD)
	const post = 0.35
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			px, py := c.X+sx*(r-post), c.Y+sy*(r-post)
			w.add(px-post, py-post, 0, px+post, py+post, 2.2, TEX_METAL)
		}
	}
}

// streetBlocks adds a list of {x0,y0,x1,y1} building blocks of height h.
func (w *World) streetBlocks(h float64, tex int, blocks [][4]float64) {
	for _, b := range blocks {
		w.add(b[0], b[1], 0, b[2], b[3], h, tex)
	}
}

// lowWall adds a waist-high wall segment from (x0,y0) to (x1,y1), thick 0.7.
// It stops movement and bullets at body height while leaving sightlines over
// the top, which is what makes a lane feel tactical.
func (w *World) lowWall(tex int, x0, y0, x1, y1, h float64) {
	const t = 0.35
	w.add(x0-t, y0-t, 0, x1+t, y1+t, h, tex)
}

// pillars adds square columns {x, y, half, height} that break sightlines
// and force routes around them.
func (w *World) pillars(tex int, ps [][4]float64) {
	for _, p := range ps {
		w.add(p[0]-p[2], p[1]-p[2], 0, p[0]+p[2], p[1]+p[2], p[3], tex)
	}
}

// streetCover adds low cover boxes {x, y, half-size, height}.
func (w *World) streetCover(tex int, crates [][4]float64) {
	for _, c := range crates {
		w.add(c[0]-c[2], c[1]-c[2], 0, c[0]+c[2], c[1]+c[2], c[3], tex)
	}
}

// defuseSetSites records the bomb sites for the map and paints their pads.
func (w *World) defuseSetSites(sites ...Vec3) {
	w.BombSites = sites
	for _, s := range sites {
		w.bombSitePad(s, DefuseSiteR)
	}
}

// mapDefuseStreet: 280 x 170. One long main street the whole length of the
// map, three plaza pockets off it (A and C north, B south), and an alley
// behind the blocks on both sides for flank rotations.
func mapDefuseStreet() *World {
	w := &World{Name: "defuse_street"}
	w.room(-140, -85, 140, 85, 16, TEX_FLOOR, TEX_BRICK)

	const H = 9.0
	// north row (y 14..70), gaps at x -112..-68 (A), -12..32, 78..122 (C)
	w.streetBlocks(H, TEX_BRICK, [][4]float64{
		{-140, 14, -112, 70},
		{-68, 14, -12, 70},
		{32, 14, 78, 70},
		{122, 14, 140, 70},
	})
	// south row (y -70..-14), gaps at x -102..-58, -2..42 (B), 88..132
	w.streetBlocks(H, TEX_BRICK, [][4]float64{
		{-140, -70, -102, -14},
		{-58, -70, -2, -14},
		{42, -70, 88, -14},
		{132, -70, 140, -14},
	})

	// ---- obstacles ----
	// columns down the main street, staggered so they break the long sightline
	w.pillars(TEX_BRICK, [][4]float64{
		{-112, 9, 1.4, 5.0}, {-72, -9, 1.4, 5.0}, {-32, 9, 1.4, 5.0},
		{8, -9, 1.4, 5.0}, {50, 9, 1.4, 5.0}, {92, -9, 1.4, 5.0}, {124, 9, 1.4, 5.0},
	})
	// low walls across the street (leave a gap to walk through)
	w.lowWall(TEX_CONCRETE, -96, -12, -96, -3, 1.35)
	w.lowWall(TEX_CONCRETE, 60, 3, 60, 12, 1.35)
	w.lowWall(TEX_CONCRETE, -40, -4, -40, 4, 1.35)
	w.lowWall(TEX_CONCRETE, 100, -4, 100, 4, 1.35)
	// plaza mouths: a wall on each side of every pocket
	w.lowWall(TEX_CONCRETE, -104, 20, -104, 32, 1.35)
	w.lowWall(TEX_CONCRETE, -76, 56, -76, 68, 1.35)
	w.lowWall(TEX_CONCRETE, -6, 20, -6, 32, 1.35)
	w.lowWall(TEX_CONCRETE, 26, 56, 26, 68, 1.35)
	w.lowWall(TEX_CONCRETE, 86, 20, 86, 32, 1.35)
	w.lowWall(TEX_CONCRETE, 114, 56, 114, 68, 1.35)
	w.lowWall(TEX_CONCRETE, -94, -32, -94, -20, 1.35)
	w.lowWall(TEX_CONCRETE, -66, -68, -66, -56, 1.35)
	w.lowWall(TEX_CONCRETE, 6, -32, 6, -20, 1.35)
	w.lowWall(TEX_CONCRETE, 34, -68, 34, -56, 1.35)
	// alley cover (behind the blocks)
	w.pillars(TEX_BRICK, [][4]float64{
		{-120, 77, 1.2, 4.0}, {-40, 77, 1.2, 4.0}, {40, 77, 1.2, 4.0}, {110, 77, 1.2, 4.0},
		{-120, -77, 1.2, 4.0}, {-40, -77, 1.2, 4.0}, {40, -77, 1.2, 4.0}, {110, -77, 1.2, 4.0},
	})
	// crates in the street and in each site pocket
	w.streetCover(TEX_METAL, [][4]float64{
		{-126, 4, 1.2, 1.4}, {-84, -5, 1.2, 1.4}, {-60, 6, 1.1, 1.3}, {-20, 3, 1.2, 1.4},
		{20, -6, 1.1, 1.3}, {44, 5, 1.2, 1.4}, {72, -6, 1.2, 1.4}, {112, 5, 1.1, 1.3}, {128, -4, 1.2, 1.4},
		// site A pocket
		{-98, 52, 1.4, 1.6}, {-84, 30, 1.4, 1.6}, {-102, 34, 1.2, 1.3}, {-78, 62, 1.2, 1.3},
		// site B pocket
		{12, -52, 1.4, 1.6}, {30, -30, 1.4, 1.6}, {6, -30, 1.2, 1.3}, {34, -60, 1.2, 1.3},
		// site C pocket
		{92, 52, 1.4, 1.6}, {108, 30, 1.4, 1.6}, {84, 32, 1.2, 1.3}, {116, 60, 1.2, 1.3},
	})

	w.defuseSetSites(V3(-90, 42, 0.1), V3(20, -42, 0.1), V3(100, 42, 0.1))
	// full-height stairs from the street up onto the block roofs
	// staggered across the street: a north-side stair and a south-side stair
	// never share an x, so the main street is never walled off.
	w.roofStair(TEX_BRICK, -45, 0.96, 2, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_BRICK, 34, 0.96, 2, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_BRICK, -30, -0.96, 3, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_BRICK, 61, -0.96, 3, H, 3.4, 0.62, 2.5)
	// a stair up to a watch deck beside each site (TEX_BRICK steps)
	w.staircase(TEX_BRICK, -78, 36, 2, 5, 4, 1.0, 0.5, 4)
	w.staircase(TEX_BRICK, 8, -36, 3, 5, 4, 1.0, 0.5, 4)
	w.staircase(TEX_BRICK, 88, 48, 3, 5, 4, 1.0, 0.5, 4)
	w.RedBase = V3(-132, 0, 0.1)
	w.BluBase = V3(132, 0, 0.1)
	w.Spawns = []Vec3{
		{-132, 0, 0.1}, {-132, 6, 0.1}, {-132, -6, 0.1}, {-124, 6, 0.1}, {-124, -6, 0.1}, {-137, 0, 0.1},
		{132, 0, 0.1}, {132, 6, 0.1}, {132, -6, 0.1}, {124, 6, 0.1}, {124, -6, 0.1}, {137, 0, 0.1},
	}
	w.dress()
	return w
}

// mapDefuseMarket: 280 x 180. A market grid: stall blocks with wide lanes
// between them, the two spawn plazas at the ends and three sites at street
// intersections.
func mapDefuseMarket() *World {
	w := &World{Name: "defuse_market"}
	w.room(-140, -90, 140, 90, 16, TEX_DIRT, TEX_STONE)

	const H = 7.0
	// stalls: four x-columns and three y-rows, with the middle-left and
	// middle-right cells left open as the spawn plazas
	w.streetBlocks(H, TEX_STONE, [][4]float64{
		// north row (y 46..90)
		{-140, 46, -72, 90}, {-56, 46, 8, 90}, {24, 46, 88, 90}, {104, 46, 140, 90},
		// middle row (y -30..30), only the two centre blocks
		{-56, -30, 8, 30}, {24, -30, 88, 30},
		// south row (y -90..-46)
		{-140, -90, -72, -46}, {-56, -90, 8, -46}, {24, -90, 88, -46}, {104, -90, 140, -46},
	})

	// ---- obstacles ----
	// columns standing in the lanes at the intersections
	w.pillars(TEX_STONE, [][4]float64{
		{-72, -46, 1.4, 4.2}, {-56, 46, 1.4, 4.2}, {8, -46, 1.4, 4.2},
		{24, 46, 1.4, 4.2}, {88, -46, 1.4, 4.2}, {104, 46, 1.4, 4.2},
	})
	// low walls (market counters) in the lanes and the spawn plazas
	w.lowWall(TEX_STONE, -100, -6, -100, 12, 1.35)
	w.lowWall(TEX_STONE, 100, -12, 100, 6, 1.35)
	w.lowWall(TEX_STONE, -68, 0, -60, 0, 1.35)
	w.lowWall(TEX_STONE, 12, 10, 20, 10, 1.35)
	w.lowWall(TEX_STONE, -30, -42, -30, -34, 1.35)
	w.lowWall(TEX_STONE, 40, 34, 40, 42, 1.35)
	w.lowWall(TEX_STONE, 60, -42, 60, -34, 1.35)
	w.lowWall(TEX_STONE, -120, 38, -104, 38, 1.35)
	w.lowWall(TEX_STONE, 108, -38, 124, -38, 1.35)
	// crates around each site and along the lanes
	w.streetCover(TEX_METAL, [][4]float64{
		// site A (NW intersection)
		{-72, 44, 1.3, 1.5}, {-56, 30, 1.3, 1.5}, {-70, 30, 1.1, 1.3}, {-58, 44, 1.1, 1.3},
		// site B (south-centre intersection)
		{8, -44, 1.3, 1.5}, {24, -30, 1.3, 1.5}, {8, -30, 1.1, 1.3}, {24, -44, 1.1, 1.3},
		// site C (NE intersection)
		{88, 44, 1.3, 1.5}, {104, 30, 1.3, 1.5}, {88, 30, 1.1, 1.3}, {104, 44, 1.1, 1.3},
		// lanes
		{-64, 70, 1.2, 1.4}, {-64, -70, 1.2, 1.4}, {16, 70, 1.2, 1.4}, {16, -70, 1.2, 1.4},
		{96, 70, 1.2, 1.4}, {96, -70, 1.2, 1.4}, {-110, 38, 1.2, 1.4}, {118, -38, 1.2, 1.4},
	})

	w.defuseSetSites(V3(-64, 38, 0.1), V3(16, -38, 0.1), V3(96, 38, 0.1))
	// stairs up onto the stall roofs
	w.roofStair(TEX_STONE, -100, 35.44, 2, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_STONE, -42, 35.44, 2, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_STONE, -48, -35.44, 3, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_STONE, 44, -35.44, 3, H, 3.4, 0.62, 2.5)
	// watch decks over each stall plaza
	w.staircase(TEX_STONE, -76, 32, 2, 5, 4, 1.0, 0.5, 4)
	w.staircase(TEX_STONE, 30, -38, 1, 5, 4, 1.0, 0.5, 4)
	w.staircase(TEX_STONE, 108, 32, 0, 5, 4, 1.0, 0.5, 4)
	w.RedBase = V3(-128, 0, 0.1)
	w.BluBase = V3(128, 0, 0.1)
	w.Spawns = []Vec3{
		{-128, 0, 0.1}, {-128, 8, 0.1}, {-128, -8, 0.1}, {-118, 6, 0.1}, {-118, -6, 0.1}, {-134, 0, 0.1},
		{128, 0, 0.1}, {128, 8, 0.1}, {128, -8, 0.1}, {118, 6, 0.1}, {118, -6, 0.1}, {134, 0, 0.1},
	}
	w.dress()
	return w
}

// mapDefuseDocks: 300 x 180. A container yard: six long rows of shipping
// containers with lanes between them, three sites sitting in the lanes.
func mapDefuseDocks() *World {
	w := &World{Name: "defuse_docks"}
	w.room(-150, -90, 150, 90, 18, TEX_CONCRETE, TEX_METAL)

	const CH = 4.2 // container height
	rowY := []float64{62.5, 38.5, 14.5, -9.5, -33.5, -57.5}
	colX := []float64{-128, -96, -64, -32, 0, 32, 64, 96, 128}
	var cont [][4]float64
	for _, y := range rowY {
		for _, x := range colX {
			cont = append(cont, [4]float64{x - 7, y - 2.5, x + 7, y + 2.5})
		}
	}
	w.streetBlocks(CH, TEX_METAL, cont)

	// second tier on a few stacks for sightline breaks
	w.streetBlocks(CH, TEX_TECH, [][4]float64{
		{-128, 60, -114, 65}, {-64, 60, -50, 65}, {32, 60, 46, 65}, {96, 60, 110, 65},
		{-128, -65, -114, -60}, {-64, -65, -50, -60}, {32, -65, 46, -60}, {96, -65, 110, -60},
		{-128, 36, -114, 41}, {0, 12, 14, 17}, {96, -36, 110, -31},
	})

	// ---- obstacles ----
	// columns standing in the lanes
	w.pillars(TEX_METAL, [][4]float64{
		{-110, 50.5, 1.3, 5.0}, {-40, 50.5, 1.3, 5.0}, {60, 50.5, 1.3, 5.0},
		{-110, -45.5, 1.3, 5.0}, {-30, -45.5, 1.3, 5.0}, {70, -45.5, 1.3, 5.0},
		{-60, 2.5, 1.3, 5.0}, {60, 2.5, 1.3, 5.0}, {130, 2.5, 1.3, 5.0}, {-140, 2.5, 1.3, 5.0},
	})
	// low walls (loading barriers) crossing the lanes
	w.lowWall(TEX_METAL, -80, 26, -80, 40, 1.35)
	w.lowWall(TEX_METAL, 20, 8, 20, 20, 1.35)
	w.lowWall(TEX_METAL, 60, -22, 60, -10, 1.35)
	w.lowWall(TEX_METAL, -40, -22, -40, -10, 1.35)
	w.lowWall(TEX_METAL, 100, 26, 100, 40, 1.35)
	w.lowWall(TEX_METAL, -120, -70, -120, -58, 1.35)
	w.lowWall(TEX_METAL, 120, 58, 120, 70, 1.35)
	w.lowWall(TEX_METAL, -16, 50, -16, 62, 1.35)
	w.lowWall(TEX_METAL, 16, -62, 16, -50, 1.35)
	// crates in the lanes around the sites
	w.streetCover(TEX_METAL, [][4]float64{
		{-96, 58, 1.4, 1.5}, {-84, 44, 1.4, 1.5}, {-108, 44, 1.2, 1.3}, {-90, 50, 1.1, 1.3},
		{0, 8, 1.4, 1.5}, {12, -4, 1.4, 1.5}, {-12, -2, 1.2, 1.3}, {-6, 9, 1.1, 1.3},
		{96, -50, 1.4, 1.5}, {84, -38, 1.4, 1.5}, {108, -38, 1.2, 1.3}, {100, -58, 1.1, 1.3},
		{-70, 26, 1.2, 1.4}, {40, 26, 1.2, 1.4}, {70, -22, 1.2, 1.4}, {-70, -22, 1.2, 1.4},
	})

	w.defuseSetSites(V3(-96, 50.5, 0.1), V3(0, 2.5, 0.1), V3(96, -45.5, 0.1))
	// stairs up onto the container roofs
	w.roofStair(TEX_METAL, -96, 28.54, 2, CH, 3.0, 0.62, 2.2)
	w.roofStair(TEX_METAL, 64, 28.54, 2, CH, 3.0, 0.62, 2.2)
	w.roofStair(TEX_METAL, -64, -23.54, 3, CH, 3.0, 0.62, 2.2)
	w.roofStair(TEX_METAL, 32, -23.54, 3, CH, 3.0, 0.62, 2.2)
	// stairs up to the dock decks
	w.staircase(TEX_METAL, -84, 56, 2, 5, 4, 1.0, 0.5, 4)
	w.staircase(TEX_METAL, -12, 8, 2, 5, 4, 1.0, 0.5, 4)
	w.staircase(TEX_METAL, 106, -54, 0, 5, 4, 1.0, 0.5, 4)
	w.RedBase = V3(-140, 0, 0.1)
	w.BluBase = V3(140, 0, 0.1)
	w.Spawns = []Vec3{
		{-140, 0, 0.1}, {-140, 6, 0.1}, {-140, -6, 0.1}, {-146, 3, 0.1}, {-146, -3, 0.1}, {-140, 9, 0.1},
		{140, 0, 0.1}, {140, 6, 0.1}, {140, -6, 0.1}, {146, 3, 0.1}, {146, -3, 0.1}, {140, 9, 0.1},
	}
	w.dress()
	return w
}

// mapDefuseAvenue: 280 x 180. A boulevard crossing a north-south avenue, a
// walled park with one entrance in the south-east, a plaza pocket in the
// north-west and the roundabout at the crossing.
func mapDefuseAvenue() *World {
	w := &World{Name: "defuse_avenue"}
	w.room(-140, -90, 140, 90, 18, TEX_FLOOR, TEX_CONCRETE)

	const H = 10.0
	w.streetBlocks(H, TEX_CONCRETE, [][4]float64{
		// north-west quadrant, split around the plaza (site C)
		{-140, 16, -60, 90},
		{-60, 16, -20, 40},
		{-60, 60, -20, 90},
		// north-east
		{20, 16, 140, 90},
		// south-west
		{-140, -90, -20, -16},
		// south-east, split around the park (site B)
		{20, -90, 58, -16},
		{112, -90, 140, -16},
		{58, -40, 80, -16},
		{94, -40, 112, -16},
		{58, -90, 80, -82},
		{94, -90, 112, -82},
	})
	// park walls are low so you can shoot over them from outside
	w.streetBlocks(2.4, TEX_STONE, [][4]float64{
		{58, -82, 80, -80}, {94, -82, 112, -80},
	})

	// ---- obstacles ----
	// the roundabout: planters round the crossing (site A)
	w.streetCover(TEX_STONE, [][4]float64{
		{-12, 12, 1.6, 1.3}, {12, 12, 1.6, 1.3},
		{-12, -12, 1.6, 1.3}, {12, -12, 1.6, 1.3},
	})
	// columns on the avenue and the boulevard
	w.pillars(TEX_CONCRETE, [][4]float64{
		{-70, 9, 1.4, 5.0}, {-100, -9, 1.4, 5.0}, {70, 9, 1.4, 5.0}, {100, -9, 1.4, 5.0},
		{-9, 34, 1.4, 5.0}, {9, -34, 1.4, 5.0}, {-9, 60, 1.4, 5.0}, {9, -62, 1.4, 5.0},
	})
	// low walls: planters and park edges
	w.lowWall(TEX_CONCRETE, -60, -10, -44, -10, 1.35)
	w.lowWall(TEX_CONCRETE, 44, 10, 60, 10, 1.35)
	w.lowWall(TEX_CONCRETE, -30, 22, -30, 36, 1.35)
	w.lowWall(TEX_CONCRETE, 30, -36, 30, -22, 1.35)
	w.lowWall(TEX_CONCRETE, -120, -10, -106, -10, 1.35)
	w.lowWall(TEX_CONCRETE, 106, 10, 120, 10, 1.35)
	w.lowWall(TEX_CONCRETE, 70, -70, 70, -56, 1.35)
	w.lowWall(TEX_CONCRETE, 100, -70, 100, -56, 1.35)
	w.lowWall(TEX_CONCRETE, -46, 46, -46, 56, 1.35)
	w.lowWall(TEX_CONCRETE, 40, 30, 56, 30, 1.35)
	// crates
	w.streetCover(TEX_METAL, [][4]float64{
		{-86, 4, 1.3, 1.4}, {86, -4, 1.3, 1.4}, {-30, 8, 1.2, 1.3}, {30, -8, 1.2, 1.3},
		{-6, 26, 1.2, 1.3}, {6, -26, 1.2, 1.3}, {-6, 52, 1.2, 1.3}, {6, -54, 1.2, 1.3},
		// park (site B)
		{70, -48, 1.3, 1.4}, {88, -48, 1.3, 1.4}, {78, -74, 1.2, 1.3}, {98, -74, 1.2, 1.3},
		// plaza (site C)
		{-52, 48, 1.3, 1.4}, {-28, 52, 1.3, 1.4}, {-52, 54, 1.1, 1.3},
	})

	w.defuseSetSites(V3(0, 0, 0.1), V3(85, -62, 0.1), V3(-40, 50, 0.1))
	// stairs up onto the avenue roofs
	w.roofStair(TEX_CONCRETE, -51, 1.72, 2, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_CONCRETE, 33, 1.72, 2, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_CONCRETE, -92, -1.72, 3, H, 3.4, 0.62, 2.5)
	w.roofStair(TEX_CONCRETE, 36, -1.72, 3, H, 3.4, 0.62, 2.5)
	// stairs up to the avenue decks
	w.staircase(TEX_BRICK, 12, 6, 0, 5, 4, 1.0, 0.5, 4)
	w.staircase(TEX_BRICK, 90, -74, 3, 5, 4, 1.0, 0.5, 4)
	w.staircase(TEX_BRICK, -28, 44, 0, 5, 4, 1.0, 0.5, 4)
	w.RedBase = V3(-132, 0, 0.1)
	w.BluBase = V3(132, 0, 0.1)
	w.Spawns = []Vec3{
		{-132, 0, 0.1}, {-132, 6, 0.1}, {-132, -6, 0.1}, {-124, 6, 0.1}, {-124, -6, 0.1}, {-137, 0, 0.1},
		{132, 0, 0.1}, {132, 6, 0.1}, {132, -6, 0.1}, {124, 6, 0.1}, {124, -6, 0.1}, {137, 0, 0.1},
	}
	w.dress()
	return w
}
