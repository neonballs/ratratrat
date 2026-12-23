package ratratrat

import "math"

// MapInfo describes one selectable map.
type MapInfo struct {
	Name string // short id used by the server/console/config
	Mode int    // the game mode the map was designed for
	Make func() *World
}

// Maps is the registry of every selectable map, grouped by mode.
var Maps = []MapInfo{
	{"arena", MODE_DM, mapArena},
	{"pit", MODE_DM, mapPit},
	{"towers", MODE_DM, mapTowers},
	{"crossroads", MODE_DM, mapCrossroads},

	{"ctf", MODE_CTF, mapCTF},
	{"ctf_double", MODE_CTF, mapCTFDouble},
	{"ctf_tunnels", MODE_CTF, mapCTFTunnels},
	{"ctf_bases", MODE_CTF, mapCTFBases},

	{"waves", MODE_WAVES, mapWaves},
	{"waves_court", MODE_WAVES, mapWavesCourt},
	{"waves_pillars", MODE_WAVES, mapWavesPillars},
	{"waves_bunker", MODE_WAVES, mapWavesBunker},

	{"tdm", MODE_TDM, mapTDM},
	{"defuse_street", MODE_DEFUSE, mapDefuseStreet},
	{"defuse_market", MODE_DEFUSE, mapDefuseMarket},
	{"defuse_docks", MODE_DEFUSE, mapDefuseDocks},
	{"defuse_avenue", MODE_DEFUSE, mapDefuseAvenue},
	{"tdm_arena", MODE_TDM, mapTDMArena},
	{"tdm_bridge", MODE_TDM, mapTDMBridge},
	{"tdm_yard", MODE_TDM, mapTDMYard},
}

// MapsForMode returns the map names designed for a mode.
func MapsForMode(mode int) []string {
	var out []string
	for _, m := range Maps {
		if m.Mode == mode {
			out = append(out, m.Name)
		}
	}
	return out
}

// MapByName looks up a map id; returns nil if unknown.
func MapByName(name string) *MapInfo {
	for i := range Maps {
		if Maps[i].Name == name {
			return &Maps[i]
		}
	}
	return nil
}

// DefaultMapName returns the default map for a mode.
func DefaultMapName(mode int) string {
	switch mode {
	case MODE_DEFUSE:
		return "defuse_street"
	case MODE_CTF:
		return "ctf"
	case MODE_WAVES:
		return "waves"
	case MODE_TDM:
		return "tdm"
	}
	return "arena"
}

// BuildMap constructs the named map (or the default for the mode if the
// name is empty/unknown). Maps without red/blue bases get them from their
// first and last spawn points.
func BuildMap(name string, mode int) *World {
	mi := MapByName(name)
	if mi == nil {
		mi = MapByName(DefaultMapName(mode))
	} else if mi.Mode != mode && (mode == MODE_DEFUSE || mi.Mode == MODE_DEFUSE) {
		// defuse maps need bomb sites, and other maps have none
		mi = MapByName(DefaultMapName(mode))
	}
	w := mi.Make()
	w.MinZ = w.lowestFloor()
	if w.RedBase == (Vec3{}) && w.BluBase == (Vec3{}) && len(w.Spawns) >= 2 {
		w.RedBase = w.Spawns[0]
		w.BluBase = w.Spawns[len(w.Spawns)-1]
	}
	return w
}

// lowestFloor returns the bottom of the lowest solid box in the map.
func (w *World) lowestFloor() float64 {
	if len(w.Boxes) == 0 {
		return 0
	}
	lo := w.Boxes[0].Min.Z
	for _, b := range w.Boxes[1:] {
		if b.Min.Z < lo {
			lo = b.Min.Z
		}
	}
	return lo
}

// VoidZ is the height below which an actor has fallen out of the map.
func (w *World) VoidZ() float64 { return w.MinZ - VoidDepth }

// ---- shared helpers for the map builders ----

func (w *World) pillarAt(x, y, r, h float64, tex int) {
	w.add(x-r, y-r, 0, x+r, y+r, h, tex)
}

// coverRing places n crates on a circle of radius r around (cx, cy).
func (w *World) coverRing(cx, cy, r float64, n int, size, h float64, tex int) {
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		x := cx + math.Cos(a)*r
		y := cy + math.Sin(a)*r
		w.add(x-size, y-size, 0, x+size, y+size, h, tex)
	}
}

// ringSpawns places n spawns on a circle.
func (w *World) ringSpawns(cx, cy, r float64, n int) {
	for i := 0; i < n; i++ {
		a := float64(i) / float64(n) * 2 * math.Pi
		w.Spawns = append(w.Spawns, V3(cx+math.Cos(a)*r, cy+math.Sin(a)*r, 0.1))
	}
}

// ---- extra DEATHMATCH maps (all large) ----

// mapPit: 180 x 180, a sunken central pit ringed by cover with four raised
// walkways crossing it.
func mapPit() *World {
	w := &World{Name: "pit"}
	w.room(-90, -90, 90, 90, 14, TEX_DIRT, TEX_STONE)

	// rim walls around the pit
	for _, s := range []float64{-1, 1} {
		w.add(-60, s*40-3, 0, 60, s*40+3, 6, TEX_BRICK)
		w.add(s*60-3, -40, 0, s*60+3, 40, 6, TEX_BRICK)
	}
	// walkways crossing the pit
	w.add(-70, -3, 6, 70, 3, 6.5, TEX_METAL)
	w.add(-3, -70, 6, 3, 70, 6.5, TEX_METAL)
	// stairs up to the walkways
	w.stairs(70, -3, 0, 12, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-70, -3, 0, 12, 0.5, 1, 6, TEX_CONCRETE, 1)
	w.stairsY(-3, 70, 0, 12, 0.5, 1, 6, TEX_CONCRETE, -1)
	w.stairsY(-3, -70, 0, 12, 0.5, 1, 6, TEX_CONCRETE, 1)

	// cover rings
	w.coverRing(0, 0, 26, 10, 2.5, 3, TEX_METAL)
	w.coverRing(0, 0, 50, 8, 3, 4, TEX_TECH)

	// corner towers
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			w.pillarAt(sx*74, sy*74, 5, 9, TEX_STONE)
		}
	}
	w.ringSpawns(0, 0, 82, 12)
	w.dress()
	return w
}

// mapTowers: 170 x 170, four tall towers connected by sky bridges.
func mapTowers() *World {
	w := &World{Name: "towers"}
	w.room(-85, -85, 85, 85, 18, TEX_FLOOR, TEX_CONCRETE)

	tx, ty := 44.0, 44.0
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			x, y := sx*tx, sy*ty
			w.add(x-8, y-8, 0, x+8, y+8, 12, TEX_STONE)
			if sx > 0 {
				w.stairs(x-8-14, y-3, 0, 14, 0.85, 1, 6, TEX_CONCRETE, 1)
			} else {
				w.stairs(x+8+14, y-3, 0, 14, 0.85, 1, 6, TEX_CONCRETE, -1)
			}
		}
	}
	// sky bridges between the towers (z = 12)
	w.add(-tx+8, -2, 12, tx-8, 2, 12.5, TEX_METAL)
	w.add(-2, -ty+8, 12, 2, ty-8, 12.5, TEX_METAL)
	// central spire
	w.add(-5, -5, 0, 5, 5, 8, TEX_TECH)
	w.add(-2, -2, 8, 2, 2, 13, TEX_METAL)
	w.stairs(5+14, -3, 0, 14, 0.57, 1, 6, TEX_CONCRETE, -1)
	w.stairs(-5-14, -3, 0, 14, 0.57, 1, 6, TEX_CONCRETE, 1)

	w.coverRing(0, 0, 28, 8, 2.5, 3, TEX_HAZARD)
	w.ringSpawns(0, 0, 76, 12)
	w.dress()
	return w
}

// mapCrossroads: 190 x 150, two intersecting wide corridors with side rooms.
func mapCrossroads() *World {
	w := &World{Name: "crossroads"}
	w.room(-95, -75, 95, 75, 14, TEX_FLOOR, TEX_BRICK)

	// long walls forming a cross of corridors
	w.add(-95, 22, 0, -30, 26, 10, TEX_BRICK)
	w.add(-22, 22, 0, 22, 26, 10, TEX_BRICK)
	w.add(30, 22, 0, 95, 26, 10, TEX_BRICK)
	w.add(-95, -26, 0, -30, -22, 10, TEX_BRICK)
	w.add(-22, -26, 0, 22, -22, 10, TEX_BRICK)
	w.add(30, -26, 0, 95, -22, 10, TEX_BRICK)

	// doorway gates at the corridor mouths
	w.add(-30, 18, 0, -22, 30, 4, TEX_HAZARD)
	w.add(22, 18, 0, 30, 30, 4, TEX_HAZARD)
	w.add(-30, -30, 0, -22, -18, 4, TEX_HAZARD)
	w.add(22, -30, 0, 30, -18, 4, TEX_HAZARD)

	// central plaza
	w.coverRing(0, 0, 14, 6, 2.5, 3, TEX_METAL)
	w.pillarAt(0, 0, 2.5, 9, TEX_TECH)

	// side rooms: platforms in the four corners
	for _, sx := range []float64{-1, 1} {
		for _, sy := range []float64{-1, 1} {
			x, y := sx*74, sy*58
			w.add(x-9, y-7, 0, x+9, y+7, 5, TEX_STONE)
			w.stairs(x-9-8, y-3, 0, 8, 0.625, 1, 6, TEX_CONCRETE, 1)
		}
	}
	// spawns: along the four corridor arms + the outer corners
	w.Spawns = []Vec3{
		{-88, 0, 0.1}, {88, 0, 0.1}, {0, -68, 0.1}, {0, 68, 0.1},
		{-60, 0, 0.1}, {60, 0, 0.1}, {0, -40, 0.1}, {0, 40, 0.1},
		{-40, -60, 0.1}, {40, 60, 0.1}, {-40, 60, 0.1}, {40, -60, 0.1},
	}
	w.dress()
	return w
}
