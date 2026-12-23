package ratratrat

// ---- extra CAPTURE THE FLAG maps (large, red -X / blue +X) ----

// mapCTFDouble: 200 x 110, a double bridge across a central trench.
func mapCTFDouble() *World {
	w := &World{Name: "ctf_double"}
	w.room(-100, -55, 100, 55, 14, TEX_FLOOR, TEX_STONE)

	// base walls with a doorway
	for _, sx := range []float64{-1, 1} {
		x := sx * 78
		w.add(x-2, -20, 0, x+2, -6, 9, TEX_BRICK)
		w.add(x-2, 6, 0, x+2, 20, 9, TEX_BRICK)
		w.pillarAt(x-sx*12, -40, 3, 8, TEX_STONE)
		w.pillarAt(x-sx*12, 40, 3, 8, TEX_STONE)
	}

	// central trench walls (two long walls with gaps for the bridges)
	w.add(-12, -30, 0, -8, -14, 5, TEX_BRICK)
	w.add(-12, -6, 0, -8, 6, 5, TEX_BRICK)
	w.add(-12, 14, 0, -8, 30, 5, TEX_BRICK)
	w.add(8, -30, 0, 12, -14, 5, TEX_BRICK)
	w.add(8, -6, 0, 12, 6, 5, TEX_BRICK)
	w.add(8, 14, 0, 12, 30, 5, TEX_BRICK)

	// two bridges
	w.add(-14, -13, 0, 14, -7, 3, TEX_METAL)
	w.add(-14, 7, 0, 14, 13, 3, TEX_METAL)
	w.stairs(20, -10, 0, 6, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-20, -10, 0, 6, 0.5, 1, 6, TEX_CONCRETE, 1)
	w.stairs(20, 10, 0, 6, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-20, 10, 0, 6, 0.5, 1, 6, TEX_CONCRETE, 1)

	// mid cover
	w.coverRing(0, 0, 22, 6, 2, 3, TEX_TECH)
	w.pillarAt(0, -30, 3, 8, TEX_STONE)
	w.pillarAt(0, 30, 3, 8, TEX_STONE)

	w.RedBase = V3(-90, 0, 0)
	w.BluBase = V3(90, 0, 0)
	w.Spawns = []Vec3{
		{-90, -8, 0.1}, {-90, 8, 0.1}, {90, -8, 0.1}, {90, 8, 0.1},
		{-90, -24, 0.1}, {-90, 24, 0.1}, {90, -24, 0.1}, {90, 24, 0.1},
		{-40, -30, 0.1}, {40, 30, 0.1}, {0, -44, 0.1}, {0, 44, 0.1},
	}
	w.dress()
	return w
}

// mapCTFTunnels: 180 x 100, two side tunnels plus a low central hall.
func mapCTFTunnels() *World {
	w := &World{Name: "ctf_tunnels"}
	w.room(-90, -50, 90, 50, 13, TEX_FLOOR, TEX_CONCRETE)

	// long tunnel walls forming a central hall and two side lanes
	w.add(-50, -18, 0, -40, 18, 9, TEX_BRICK)
	w.add(40, -18, 0, 50, 18, 9, TEX_BRICK)
	// doorways in the tunnel walls (lowered to 4 high)
	w.add(-50, -6, 4, -40, 6, 9, TEX_BRICK)

	// central hall cover
	w.coverRing(0, 0, 16, 6, 2.5, 3, TEX_METAL)
	w.pillarAt(0, 0, 3, 10, TEX_TECH)

	// side lane pillars
	for _, sy := range []float64{-32, 32} {
		for _, x := range []float64{-30, 0, 30} {
			w.pillarAt(x, sy, 3, 9, TEX_STONE)
		}
	}
	// raised ledges at the back of each base
	w.add(-86, -34, 0, -76, -14, 4, TEX_STONE)
	w.add(-86, 14, 0, -76, 34, 4, TEX_STONE)
	w.add(76, -34, 0, 86, -14, 4, TEX_STONE)
	w.add(76, 14, 0, 86, 34, 4, TEX_STONE)
	w.stairs(-76, -24, 0, 6, 0.66, 1, 8, TEX_CONCRETE, 1)
	w.stairs(-76, 24, 0, 6, 0.66, 1, 8, TEX_CONCRETE, 1)
	w.stairs(70, -24, 0, 6, 0.66, 1, 8, TEX_CONCRETE, -1)
	w.stairs(70, 24, 0, 6, 0.66, 1, 8, TEX_CONCRETE, -1)

	w.RedBase = V3(-82, 0, 0)
	w.BluBase = V3(82, 0, 0)
	w.Spawns = []Vec3{
		{-82, -8, 0.1}, {-82, 8, 0.1}, {82, -8, 0.1}, {82, 8, 0.1},
		{-82, -40, 0.1}, {-82, 40, 0.1}, {82, -40, 0.1}, {82, 40, 0.1},
		{0, -40, 0.1}, {0, 40, 0.1}, {-30, 0, 0.1}, {30, 0, 0.1},
	}
	w.dress()
	return w
}

// mapCTFBases: 220 x 120, two fortified bases at the ends, wide midfield.
func mapCTFBases() *World {
	w := &World{Name: "ctf_bases"}
	w.room(-110, -60, 110, 60, 15, TEX_FLOOR, TEX_BRICK)

	for _, sx := range []float64{-1, 1} {
		x := sx * 84
		w.add(x-2, -26, 0, x+2, -10, 11, TEX_STONE)
		w.add(x-2, 10, 0, x+2, 26, 11, TEX_STONE)
		// back wall behind the flag
		w.add(x+sx*20-2, -20, 0, x+sx*20+2, 20, 11, TEX_STONE)
		// roofed rampart over the doorway
		w.add(x-2, -10, 6, x+2, 10, 7, TEX_STONE)
		// corner turrets
		w.pillarAt(x-sx*20, -44, 4, 10, TEX_TECH)
		w.pillarAt(x-sx*20, 44, 4, 10, TEX_TECH)
	}

	// midfield: cover ring + central pillar
	w.coverRing(0, 0, 24, 10, 2.5, 3, TEX_METAL)
	w.pillarAt(0, 0, 4, 11, TEX_TECH)
	// side lane walls with a doorway in the middle
	w.add(-44, 34, 0, -6, 38, 5, TEX_BRICK)
	w.add(6, 34, 0, 44, 38, 5, TEX_BRICK)
	w.add(-44, -38, 0, 44, -34, 5, TEX_BRICK)

	w.RedBase = V3(-98, 0, 0)
	w.BluBase = V3(98, 0, 0)
	w.Spawns = []Vec3{
		{-98, -8, 0.1}, {-98, 8, 0.1}, {98, -8, 0.1}, {98, 8, 0.1},
		{-98, -30, 0.1}, {-98, 30, 0.1}, {98, -30, 0.1}, {98, 30, 0.1},
		{-40, 0, 0.1}, {40, 0, 0.1}, {0, -48, 0.1}, {0, 48, 0.1},
	}
	w.dress()
	return w
}
