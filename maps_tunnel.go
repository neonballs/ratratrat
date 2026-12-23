package ratratrat

// ---- tunnels and arches ----
//
// Both are built from boxes like everything else in the world. A tunnel is a
// roofed passage with two open mouths; an arch is a walk-through gateway with
// piers either side of a gap and a lintel over the top. They are cover that
// works: inside a tunnel a shooter at the mouth has to come to you, and an
// arch splits a lane in two.

// tunnelX builds a roofed passage running along X, centred on y, from x0 to
// x1. Floor at z0, clear headroom `h`, walls `wall` thick. Both ends are open.
func (w *World) tunnelX(x0, x1, y, halfW, z0, h, wall float64, tex, roofTex int) {
	// side walls
	w.add(x0, y-halfW-wall, z0, x1, y-halfW, z0+h, tex)
	w.add(x0, y+halfW, z0, x1, y+halfW+wall, z0+h, tex)
	// roof slab
	w.add(x0, y-halfW-wall, z0+h, x1, y+halfW+wall, z0+h+wall, roofTex)
}

// tunnelY builds a roofed passage running along Y, centred on x.
func (w *World) tunnelY(y0, y1, x, halfW, z0, h, wall float64, tex, roofTex int) {
	w.add(x-halfW-wall, y0, z0, x-halfW, y1, z0+h, tex)
	w.add(x+halfW, y0, z0, x+halfW+wall, y1, z0+h, tex)
	w.add(x-halfW-wall, y0, z0+h, x+halfW+wall, y1, z0+h+wall, roofTex)
}

// archX builds a gateway spanning a lane that runs along X: the opening is
// `gap` wide centred on y, the piers `pier` thick, the whole thing `depth`
// deep along X and `h` tall with a `thick` lintel across the top.
func (w *World) archX(x, y, gap, depth, h, pier, thick float64, tex int) {
	x0, x1 := x-depth/2, x+depth/2
	w.add(x0, y-gap/2-pier, 0, x1, y-gap/2, h, tex)
	w.add(x0, y+gap/2, 0, x1, y+gap/2+pier, h, tex)
	w.add(x0, y-gap/2-pier, h, x1, y+gap/2+pier, h+thick, tex)
}

// archY builds a gateway spanning a lane that runs along Y (opening centred
// on x).
func (w *World) archY(y, x, gap, depth, h, pier, thick float64, tex int) {
	y0, y1 := y-depth/2, y+depth/2
	w.add(x-gap/2-pier, y0, 0, x-gap/2, y1, h, tex)
	w.add(x+gap/2, y0, 0, x+gap/2+pier, y1, h, tex)
	w.add(x-gap/2-pier, y0, h, x+gap/2+pier, y1, h+thick, tex)
}

// tunnelRow is a row of three arches along a lane — a colonnade you can fight
// through, which reads as arches without needing curves.
func (w *World) archRowX(x0, x1, y, gap, depth, h, pier, thick float64, n int, tex int) {
	if n < 1 {
		n = 1
	}
	for i := 0; i < n; i++ {
		t := 0.0
		if n > 1 {
			t = float64(i) / float64(n-1)
		}
		w.archX(x0+(x1-x0)*t, y, gap, depth, h, pier, thick, tex)
	}
}
