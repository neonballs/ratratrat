package ratratrat

import (
	"container/heap"
	"math"
)

// ---- simple grid navigation for the street maps ----
//
// The defuse maps are streets between solid blocks; a bot that walks straight
// at its objective just grinds into a corner. A 2-unit grid is built once per
// World (cells the actor's body actually fits in), and A* over it gives bots
// a route around the blocks. The path is simplified with a line-of-sight
// check so the bot walks straight wherever it can.

// NavGrid is a walkability grid for one World.
type NavGrid struct {
	cell   float64
	x0, y0 float64
	nx, ny int
	walk   []bool
	z      []float64
}

// navCell returns the grid cell containing p.
func (n *NavGrid) navCell(p Vec3) (int, int) {
	ix := int((p.X - n.x0) / n.cell)
	iy := int((p.Y - n.y0) / n.cell)
	return ix, iy
}

func (n *NavGrid) inBounds(ix, iy int) bool {
	return ix >= 0 && iy >= 0 && ix < n.nx && iy < n.ny
}

func (n *NavGrid) walkAt(ix, iy int) bool {
	return n.inBounds(ix, iy) && n.walk[iy*n.nx+ix]
}

// center returns the world position of a cell at its floor height.
func (n *NavGrid) center(ix, iy int) Vec3 {
	return V3(n.x0+(float64(ix)+0.5)*n.cell, n.y0+(float64(iy)+0.5)*n.cell, n.z[iy*n.nx+ix])
}

// nearestWalk finds the closest walkable cell to (ix, iy), searching outward.
func (n *NavGrid) nearestWalk(ix, iy int) (int, int, bool) {
	if n.walkAt(ix, iy) {
		return ix, iy, true
	}
	for r := 1; r <= 6; r++ {
		bestD := 1e9
		bx, by := ix, iy
		found := false
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if absInt(dx) != r && absInt(dy) != r {
					continue
				}
				x, y := ix+dx, iy+dy
				if !n.walkAt(x, y) {
					continue
				}
				d := float64(dx*dx + dy*dy)
				if d < bestD {
					bestD = d
					bx, by = x, y
					found = true
				}
			}
		}
		if found {
			return bx, by, true
		}
	}
	return ix, iy, false
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// groundAt returns the highest floor below maxZ at (x, y).
func groundAt(w *World, x, y, maxZ float64) (float64, bool) {
	best := -1e9
	found := false
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		if x < b.Min.X || x > b.Max.X || y < b.Min.Y || y > b.Max.Y {
			continue
		}
		if b.Max.Z > maxZ {
			continue
		}
		if b.Max.Z > best {
			best = b.Max.Z
			found = true
		}
	}
	return best, found
}

// buildNavGrid samples the world on a 2-unit grid and marks the cells an
// actor's body fits in on the ground floor.
func buildNavGrid(w *World) *NavGrid {
	const cell = 2.0
	if len(w.Boxes) == 0 {
		return nil
	}
	x0, y0 := math.Inf(1), math.Inf(1)
	x1, y1 := math.Inf(-1), math.Inf(-1)
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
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
	if math.IsInf(x0, 1) || math.IsInf(x1, -1) {
		return nil
	}
	nx := int(math.Ceil((x1-x0)/cell)) + 1
	ny := int(math.Ceil((y1-y0)/cell)) + 1
	n := &NavGrid{cell: cell, x0: x0, y0: y0, nx: nx, ny: ny,
		walk: make([]bool, nx*ny), z: make([]float64, nx*ny)}
	var probe Actor
	// stair footprints are player-only verticality: keep them out of the grid
	// so bots route around a staircase instead of wandering up it.
	noNav := make([]int, 0, 8)
	for i := range w.Boxes {
		if w.Boxes[i].NoNav {
			noNav = append(noNav, i)
		}
	}
	for iy := 0; iy < ny; iy++ {
		for ix := 0; ix < nx; ix++ {
			x := x0 + (float64(ix)+0.5)*cell
			y := y0 + (float64(iy)+0.5)*cell
			skip := false
			for _, bi := range noNav {
				b := &w.Boxes[bi]
				if x >= b.Min.X && x <= b.Max.X && y >= b.Min.Y && y <= b.Max.Y {
					skip = true
					break
				}
			}
			if skip {
				continue
			}
			fz, ok := groundAt(w, x, y, 2.6)
			if !ok {
				continue
			}
			if !probe.canFit(w, x, y, fz+0.05) {
				continue
			}
			n.walk[iy*nx+ix] = true
			n.z[iy*nx+ix] = fz
		}
	}
	return n
}

// navGrid returns (building on first use) the world's navigation grid.
func (g *Game) navGrid() *NavGrid {
	if g.nav != nil && g.navWorld == g.World {
		return g.nav
	}
	g.nav = buildNavGrid(g.World)
	g.navWorld = g.World
	return g.nav
}

// losWalk reports whether a straight walk from a to b stays on walkable cells.
func (n *NavGrid) losWalk(a, b Vec3) bool {
	dx, dy := b.X-a.X, b.Y-a.Y
	d := math.Hypot(dx, dy)
	if d < 1e-6 {
		return true
	}
	steps := int(d/(n.cell*0.5)) + 1
	for i := 1; i < steps; i++ {
		t := float64(i) / float64(steps)
		p := V3(a.X+dx*t, a.Y+dy*t, a.Z)
		ix, iy := n.navCell(p)
		if !n.walkAt(ix, iy) {
			return false
		}
	}
	return true
}

type astarNode struct {
	idx  int
	g    float64
	f    float64
	prev int
}

type astarHeap []astarNode

func (h astarHeap) Len() int            { return len(h) }
func (h astarHeap) Less(i, j int) bool  { return h[i].f < h[j].f }
func (h astarHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *astarHeap) Push(x interface{}) { *h = append(*h, x.(astarNode)) }
func (h *astarHeap) Pop() interface{} {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}

// Path returns a simplified waypoint route from a to b, or nil if no route
// exists (the caller then falls back to walking straight at the goal).
func (n *NavGrid) Path(a, b Vec3) []Vec3 {
	if n == nil {
		return nil
	}
	ax, ay := n.navCell(a)
	bx, by := n.navCell(b)
	ax, ay, ok := n.nearestWalk(ax, ay)
	if !ok {
		return nil
	}
	bx, by, ok = n.nearestWalk(bx, by)
	if !ok {
		return nil
	}
	start := ay*n.nx + ax
	goal := by*n.nx + bx
	if start == goal {
		return []Vec3{b}
	}
	gScore := make([]float64, n.nx*n.ny)
	for i := range gScore {
		gScore[i] = math.Inf(1)
	}
	prev := make([]int, n.nx*n.ny)
	for i := range prev {
		prev[i] = -1
	}
	closed := make([]bool, n.nx*n.ny)
	gScore[start] = 0
	h := &astarHeap{{idx: start, g: 0, f: heur(ax, ay, bx, by)}}
	heap.Init(h)
	dirs := [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	found := false
	for h.Len() > 0 {
		cur := heap.Pop(h).(astarNode)
		if closed[cur.idx] {
			continue
		}
		closed[cur.idx] = true
		if cur.idx == goal {
			found = true
			break
		}
		cx, cy := cur.idx%n.nx, cur.idx/n.nx
		for _, d := range dirs {
			nx2, ny2 := cx+d[0], cy+d[1]
			if !n.walkAt(nx2, ny2) {
				continue
			}
			if d[0] != 0 && d[1] != 0 {
				// no cutting corners diagonally
				if !n.walkAt(cx+d[0], cy) || !n.walkAt(cx, cy+d[1]) {
					continue
				}
			}
			ni := ny2*n.nx + nx2
			if closed[ni] {
				continue
			}
			step := 1.0
			if d[0] != 0 && d[1] != 0 {
				step = math.Sqrt2
			}
			ng := gScore[cur.idx] + step
			if ng < gScore[ni] {
				gScore[ni] = ng
				prev[ni] = cur.idx
				heap.Push(h, astarNode{idx: ni, g: ng, f: ng + heur(nx2, ny2, bx, by)})
			}
		}
	}
	if !found {
		return nil
	}
	// reconstruct
	var cells []int
	for c := goal; c != -1; c = prev[c] {
		cells = append(cells, c)
	}
	for i, j := 0, len(cells)-1; i < j; i, j = i+1, j-1 {
		cells[i], cells[j] = cells[j], cells[i]
	}
	pts := make([]Vec3, 0, len(cells))
	for _, c := range cells {
		pts = append(pts, n.center(c%n.nx, c/n.nx))
	}
	pts[len(pts)-1] = V3(b.X, b.Y, pts[len(pts)-1].Z)
	// string-pull: drop intermediate points while the straight line is clear
	out := []Vec3{}
	i := 0
	for i < len(pts)-1 {
		j := len(pts) - 1
		for j > i+1 && !n.losWalk(pts[i], pts[j]) {
			j--
		}
		out = append(out, pts[j])
		i = j
	}
	if len(out) == 0 {
		return []Vec3{b}
	}
	return out
}

func heur(ax, ay, bx, by int) float64 {
	dx := absInt(ax - bx)
	dy := absInt(ay - by)
	if dx < dy {
		dx, dy = dy, dx
	}
	return float64(dx) + float64(dy)*(math.Sqrt2-1)
}
