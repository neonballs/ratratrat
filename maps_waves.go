package ratratrat

// ---- extra WAVES maps ----

// mapWavesCourt: 150 x 150, a walled courtyard with a central raised dais
// and four corner bastions.
func mapWavesCourt() *World {
	w := &World{Name: "waves_court"}
	w.room(-75, -75, 75, 75, 13, TEX_DIRT, TEX_BRICK)

	// dais
	w.add(-10, -10, 0, 10, 10, 3, TEX_STONE)
	w.stairs(18, -4, 0, 8, 0.375, 1, 8, TEX_CONCRETE, -1)
	w.stairs(-18, -4, 0, 8, 0.375, 1, 8, TEX_CONCRETE, 1)
	w.stairsY(-4, 18, 0, 8, 0.375, 1, 8, TEX_CONCRETE, -1)
	w.stairsY(-4, -18, 0, 8, 0.375, 1, 8, TEX_CONCRETE, 1)
	w.pillarAt(0, 0, 2.5, 7, TEX_TECH)

	// corner bastions
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			x, y := sx*56, sy*56
			w.add(x-7, y-7, 0, x+7, y+7, 5, TEX_STONE)
		}
	}
	// cover ring
	w.coverRing(0, 0, 30, 12, 2.2, 2.5, TEX_METAL)
	w.ringSpawns(0, 0, 66, 12)
	w.dress()
	return w
}

// mapWavesPillars: 140 x 140, a forest of pillars with a raised centre.
func mapWavesPillars() *World {
	w := &World{Name: "waves_pillars"}
	w.room(-70, -70, 70, 70, 14, TEX_FLOOR, TEX_STONE)

	// central platform
	w.add(-8, -8, 0, 8, 8, 5, TEX_METAL)
	w.stairs(16, -3, 0, 10, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-16, -3, 0, 10, 0.5, 1, 6, TEX_CONCRETE, 1)

	// pillar forest (grid)
	for _, x := range []float64{-48, -24, 24, 48} {
		for _, y := range []float64{-48, -24, 24, 48} {
			w.pillarAt(x, y, 2.5, 10, TEX_STONE)
		}
	}
	// low blocks between the pillars
	for _, p := range [][2]float64{{-36, 0}, {36, 0}, {0, -36}, {0, 36}, {-36, -36}, {36, 36}, {-36, 36}, {36, -36}} {
		w.add(p[0]-2, p[1]-2, 0, p[0]+2, p[1]+2, 2.5, TEX_HAZARD)
	}
	w.ringSpawns(0, 0, 62, 12)
	w.dress()
	return w
}

// mapWavesBunker: 130 x 130, a bunker complex with ramps up to the roof.
func mapWavesBunker() *World {
	w := &World{Name: "waves_bunker"}
	w.room(-65, -65, 65, 65, 12, TEX_CONCRETE, TEX_METAL)

	// central bunker with doorways on each side
	w.add(-12, -12, 0, -6, 12, 6, TEX_TECH)
	w.add(6, -12, 0, 12, 12, 6, TEX_TECH)
	w.add(-6, -12, 0, 6, -8, 6, TEX_TECH)
	w.add(-6, 8, 0, 6, 12, 6, TEX_TECH)
	// bunker roof (walkable)
	w.add(-12, -12, 6, 12, 12, 6.5, TEX_CONCRETE)
	// ramps to the roof
	w.stairs(12+16, -3, 0, 12, 0.54, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-12-16, -3, 0, 12, 0.54, 1, 6, TEX_CONCRETE, 1)

	// low cover walls in a square
	w.add(-36, -36, 0, 36, -33, 3, TEX_BRICK)
	w.add(-36, 33, 0, 36, 36, 3, TEX_BRICK)
	w.add(-36, -36, 0, -33, 36, 3, TEX_BRICK)
	w.add(33, -36, 0, 36, 36, 3, TEX_BRICK)
	// outer cover ring
	w.coverRing(0, 0, 46, 8, 2.5, 3, TEX_METAL)

	w.ringSpawns(0, 0, 56, 12)
	w.dress()
	return w
}

// ---- extra TEAM DEATHMATCH maps (compact, red -X / blue +X) ----

// mapTDMArena: 110 x 70, a tight ring around a central pillar cluster.
func mapTDMArena() *World {
	w := &World{Name: "tdm_arena"}
	w.room(-55, -35, 55, 35, 11, TEX_FLOOR, TEX_BRICK)

	// central cluster
	w.pillarAt(0, 0, 4, 8, TEX_TECH)
	for _, p := range [][2]float64{{-12, -10}, {12, 10}, {-12, 10}, {12, -10}} {
		w.pillarAt(p[0], p[1], 2, 6, TEX_STONE)
	}
	// base cover walls
	for _, sx := range []float64{-1, 1} {
		x := sx * 34
		w.add(x-1.5, -10, 0, x+1.5, -4, 5, TEX_BRICK)
		w.add(x-1.5, 4, 0, x+1.5, 10, 5, TEX_BRICK)
	}
	// low crates along the sides
	for _, y := range []float64{-26, 26} {
		for _, x := range []float64{-24, 0, 24} {
			w.add(x-2, y-2, 0, x+2, y+2, 2.5, TEX_METAL)
		}
	}
	w.RedBase = V3(-47, 0, 0)
	w.BluBase = V3(47, 0, 0)
	w.Spawns = []Vec3{
		{-47, -8, 0.1}, {-47, 8, 0.1}, {47, -8, 0.1}, {47, 8, 0.1},
		{-47, -22, 0.1}, {-47, 22, 0.1}, {47, -22, 0.1}, {47, 22, 0.1},
		{0, -20, 0.1}, {0, 20, 0.1},
	}
	w.dress()
	return w
}

// mapTDMBridge: 130 x 60, two bases either side of a raised bridge.
func mapTDMBridge() *World {
	w := &World{Name: "tdm_bridge"}
	w.room(-65, -30, 65, 30, 11, TEX_FLOOR, TEX_CONCRETE)

	// central bridge (z = 3)
	w.add(-18, -5, 0, 18, 5, 3, TEX_METAL)
	w.stairs(24, -3, 0, 6, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-24, -3, 0, 6, 0.5, 1, 6, TEX_CONCRETE, 1)

	// side ledges with stairs
	for _, sy := range []float64{-1, 1} {
		y := sy * 22
		w.add(-10, y-4, 0, 10, y+4, 4, TEX_STONE)
		w.stairs(16, y-3, 0, 8, 0.5, 1, 6, TEX_CONCRETE, -1)
		w.stairs(-16, y-3, 0, 8, 0.5, 1, 6, TEX_CONCRETE, 1)
	}
	// base walls
	for _, sx := range []float64{-1, 1} {
		x := sx * 42
		w.add(x-1.5, -14, 0, x+1.5, -5, 6, TEX_BRICK)
		w.add(x-1.5, 5, 0, x+1.5, 14, 6, TEX_BRICK)
	}
	w.RedBase = V3(-56, 0, 0)
	w.BluBase = V3(56, 0, 0)
	w.Spawns = []Vec3{
		{-56, -8, 0.1}, {-56, 8, 0.1}, {56, -8, 0.1}, {56, 8, 0.1},
		{-56, -20, 0.1}, {-56, 20, 0.1}, {56, -20, 0.1}, {56, 20, 0.1},
		{-30, 0, 0.1}, {30, 0, 0.1},
	}
	w.dress()
	return w
}

// mapTDMYard: 100 x 80, a small yard with a central tower and crates.
func mapTDMYard() *World {
	w := &World{Name: "tdm_yard"}
	w.room(-50, -40, 50, 40, 12, TEX_DIRT, TEX_STONE)

	// central tower
	w.add(-5, -5, 0, 5, 5, 6, TEX_TECH)
	w.stairs(13, -3, 0, 8, 0.75, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-13, -3, 0, 8, 0.75, 1, 6, TEX_CONCRETE, 1)

	// yard crates
	for _, p := range [][2]float64{
		{-22, -18}, {-22, 18}, {22, -18}, {22, 18},
		{-30, 0}, {30, 0}, {0, -26}, {0, 26},
	} {
		w.add(p[0]-2.5, p[1]-2.5, 0, p[0]+2.5, p[1]+2.5, 3, TEX_METAL)
	}
	// base walls
	for _, sx := range []float64{-1, 1} {
		x := sx * 34
		w.add(x-1.5, -10, 0, x+1.5, -4, 5, TEX_BRICK)
		w.add(x-1.5, 4, 0, x+1.5, 10, 5, TEX_BRICK)
	}
	w.RedBase = V3(-42, 0, 0)
	w.BluBase = V3(42, 0, 0)
	w.Spawns = []Vec3{
		{-42, -8, 0.1}, {-42, 8, 0.1}, {42, -8, 0.1}, {42, 8, 0.1},
		{-42, -24, 0.1}, {-42, 24, 0.1}, {42, -24, 0.1}, {42, 24, 0.1},
		{0, -32, 0.1}, {0, 32, 0.1},
	}
	w.dress()
	return w
}
