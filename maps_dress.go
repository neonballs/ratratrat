package ratratrat

// ---- automatic tunnel / arch dressing ----
//
// Every map gets a few roofed passages and gateways laid into whatever free
// floor it has. Placement is deterministic (seeded from the map name) and
// collision-checked, so a map that is already full simply gets fewer of them
// rather than a wall through the middle of a spawn.

// lcg is a tiny deterministic generator so dressing is stable across runs
// without touching the game RNG.
type lcg struct{ s uint32 }

func (l *lcg) next() float64 {
	l.s = l.s*1664525 + 1013904223
	return float64(l.s>>8) / float64(1<<24)
}

func (l *lcg) intn(n int) int {
	if n <= 0 {
		return 0
	}
	return int(l.next() * float64(n))
}

func seedFor(name string) uint32 {
	s := uint32(2166136261)
	for i := 0; i < len(name); i++ {
		s = (s ^ uint32(name[i])) * 16777619
	}
	return s
}

// boundsOf returns the XY extent of a map's boxes.
func (w *World) boundsOf() (x0, y0, x1, y1 float64) {
	first := true
	for _, b := range w.Boxes {
		if first {
			x0, y0, x1, y1 = b.Min.X, b.Min.Y, b.Max.X, b.Max.Y
			first = false
			continue
		}
		if b.Min.X < x0 {
			x0 = b.Min.X
		}
		if b.Min.Y < y0 {
			y0 = b.Min.Y
		}
		if b.Max.X > x1 {
			x1 = b.Max.X
		}
		if b.Max.Y > y1 {
			y1 = b.Max.Y
		}
	}
	return
}

// free reports whether the volume is clear of existing geometry (and clear of
// the floor slab it stands on).
func (w *World) free(x0, y0, z0, x1, y1, z1 float64) bool {
	for _, b := range w.Boxes {
		if x0 < b.Max.X && x1 > b.Min.X && y0 < b.Max.Y && y1 > b.Min.Y && z0 < b.Max.Z && z1 > b.Min.Z {
			return false
		}
	}
	return true
}

// flatFloor reports whether the ground under a footprint is level with z=0,
// so nothing gets built hanging over a pit or on a ledge.
func (w *World) flatFloor(x0, y0, x1, y1 float64) bool {
	for _, fx := range []float64{0, 0.25, 0.5, 0.75, 1} {
		for _, fy := range []float64{0, 0.25, 0.5, 0.75, 1} {
			x := x0 + (x1-x0)*fx
			y := y0 + (y1-y0)*fy
			z, ok := groundAt(w, x, y, 2.0)
			if !ok || z > 0.35 || z < -0.35 {
				return false
			}
		}
	}
	return true
}

// clearOfSpawns reports whether a circle around (x, y) keeps clear of every
// spawn point and base.
func (w *World) clearOfSpawns(x, y, r float64) bool {
	pts := append([]Vec3{}, w.Spawns...)
	pts = append(pts, w.RedBase, w.BluBase)
	pts = append(pts, w.BombSites...)
	for _, p := range pts {
		dx, dy := p.X-x, p.Y-y
		if dx*dx+dy*dy < (r+3)*(r+3) {
			return false
		}
	}
	return true
}

// dress adds tunnels and arches to a map's spare floor. Called at the end of
// every map builder.
func (w *World) dress() {
	if len(w.Boxes) == 0 {
		return
	}
	rng := &lcg{s: seedFor(w.Name)}
	x0, y0, x1, y1 := w.boundsOf()
	cx, cy := (x0+x1)/2, (y0+y1)/2
	// keep everything inside the outer walls
	margin := 8.0

	// --- tunnels: roofed passages, one along each axis where it fits ---
	placed := 0
	for try := 0; try < 60 && placed < 3; try++ {
		alongX := rng.intn(2) == 0
		halfLen := 8.0 + rng.next()*6 // 8..14
		halfW := 2.2 + rng.next()*1.2
		h := 4.6 + rng.next()*1.6
		px := x0 + margin + rng.next()*(x1-x0-2*margin)
		py := y0 + margin + rng.next()*(y1-y0-2*margin)
		// pull the candidate toward the outer half so it does not sit on the
		// map's centrepiece
		if rng.intn(2) == 0 {
			px = cx + (px-cx)*0.75
			py = cy + (py-cy)*0.75
		}
		var bx0, by0, bx1, by1 float64
		if alongX {
			bx0, bx1 = px-halfLen-1, px+halfLen+1
			by0, by1 = py-halfW-1, py+halfW+1
		} else {
			bx0, bx1 = px-halfW-1, px+halfW+1
			by0, by1 = py-halfLen-1, py+halfLen+1
		}
		if bx0 < x0+2 || by0 < y0+2 || bx1 > x1-2 || by1 > y1-2 {
			continue
		}
		if !w.free(bx0, by0, 0.05, bx1, by1, h+1.2) || !w.flatFloor(bx0, by0, bx1, by1) {
			continue
		}
		// the mouths must be open: nothing solid just outside either end
		if alongX {
			if !w.free(bx0-3, by0+1, 0.05, bx0, by1-1, h+0.6) ||
				!w.free(bx1, by0+1, 0.05, bx1+3, by1-1, h+0.6) {
				continue
			}
		} else {
			if !w.free(bx0+1, by0-3, 0.05, bx1-1, by0, h+0.6) ||
				!w.free(bx0+1, by1, 0.05, bx1-1, by1+3, h+0.6) {
				continue
			}
		}
		if !w.clearOfSpawns(px, py, halfLen+3) {
			continue
		}
		tex := TEX_BRICK
		roof := TEX_CONCRETE
		switch rng.intn(3) {
		case 1:
			tex, roof = TEX_STONE, TEX_METAL
		case 2:
			tex, roof = TEX_CONCRETE, TEX_BRICK
		}
		if alongX {
			w.tunnelX(px-halfLen, px+halfLen, py, halfW, 0, h, 1.0, tex, roof)
		} else {
			w.tunnelY(py-halfLen, py+halfLen, px, halfW, 0, h, 1.0, tex, roof)
		}
		placed++
	}

	// --- arches: walk-through gateways ---
	placed = 0
	for try := 0; try < 80 && placed < 4; try++ {
		alongX := rng.intn(2) == 0
		gap := 4.0 + rng.next()*2.5
		pier := 1.6
		h := 4.4 + rng.next()*1.4
		thick := 1.0
		px := x0 + margin + rng.next()*(x1-x0-2*margin)
		py := y0 + margin + rng.next()*(y1-y0-2*margin)
		var bx0, by0, bx1, by1 float64
		if alongX {
			bx0, bx1 = px-1.5, px+1.5
			by0, by1 = py-gap/2-pier-1, py+gap/2+pier+1
		} else {
			bx0, bx1 = px-gap/2-pier-1, px+gap/2+pier+1
			by0, by1 = py-1.5, py+1.5
		}
		if bx0 < x0+2 || by0 < y0+2 || bx1 > x1-2 || by1 > y1-2 {
			continue
		}
		if !w.free(bx0, by0, 0.05, bx1, by1, h+thick+0.5) || !w.flatFloor(bx0, by0, bx1, by1) {
			continue
		}
		if !w.clearOfSpawns(px, py, gap+2) {
			continue
		}
		tex := TEX_STONE
		switch rng.intn(3) {
		case 1:
			tex = TEX_BRICK
		case 2:
			tex = TEX_CONCRETE
		}
		if alongX {
			w.archX(px, py, gap, 3.0, h, pier, thick, tex)
		} else {
			w.archY(py, px, gap, 3.0, h, pier, thick, tex)
		}
		placed++
	}
}
