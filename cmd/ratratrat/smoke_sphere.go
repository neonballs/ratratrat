package main

import "math"

// drawSmokeSphere renders a smoke cloud as a real textured sphere (Valorant
// style): a dark grey membrane you can walk through.
//
//   - from outside: the sphere is nearly opaque (fades softly at the rim)
//   - from inside: you see the inner membrane, darker and slightly see-through
//
// Each pixel casts a ray against the sphere, samples the smoke texture in
// spherical coordinates and shades it with the sun; the z-buffer is respected.
func drawSmokeSphere(cam *Camera, s *SmokeArea, time float64) {
	if s.Life <= 0 || smokeTex == nil {
		return
	}
	life := s.Life / s.Max
	age := 1 - life
	// quick billow-in, slow fade-out
	inten := clamp(age/0.06, 0, 1) * clamp(life/0.3, 0, 1)
	if inten <= 0.01 {
		return
	}
	R := s.Radius
	C := V3(s.Pos.X, s.Pos.Y, s.Pos.Z+R*0.55) // centre a bit above the ground

	oc := cam.Pos.Sub(C)
	dC := oc.Len()
	inside := dC < R*0.92

	// screen bounding box of the sphere
	cc := cam.ToCam(C)
	var x0, x1, y0, y1 int
	sx, sy, rp := float64(SW)/2, float64(SH)/2, float64(SW)
	if inside {
		x0, y0, x1, y1 = 0, 0, SW-1, SH-1
	} else {
		if cc.Z < 0.2 {
			return
		}
		invz := 1 / cc.Z
		sx = float64(SW)/2 + cc.X*cam.Focal*invz
		sy = float64(SH)/2 - cc.Y*cam.Focal*invz
		// apparent radius of a sphere: focal * R / sqrt(d^2 - R^2)
		dd := math.Sqrt(math.Max(dC*dC-R*R, 0.01))
		rp = cam.Focal * R / dd
		if rp > float64(SW)*2 {
			rp = float64(SW) * 2
		}
		x0, x1 = int(sx-rp), int(sx+rp)
		y0, y1 = int(sy-rp), int(sy+rp)
		if x1 < 0 || y1 < 0 || x0 >= SW || y0 >= SH {
			return
		}
		if x0 < 0 {
			x0 = 0
		}
		if y0 < 0 {
			y0 = 0
		}
		if x1 >= SW {
			x1 = SW - 1
		}
		if y1 >= SH {
			y1 = SH - 1
		}
	}

	sh := &smokeTex.Shaded[12]
	// shading light (sun) and ambient
	sun := SunDir
	fogR, fogG, fogB := float64(fogColor[0]), float64(fogColor[1]), float64(fogColor[2])

	// rim fade for the outside view: alpha drops to 0 at the silhouette
	for y := y0; y <= y1; y++ {
		ndcY := (float64(SH)/2 - (float64(y) + 0.5)) / cam.Focal
		for x := x0; x <= x1; x++ {
			ndcX := ((float64(x) + 0.5) - float64(SW)/2) / cam.Focal
			dir := cam.Fwd.Add(cam.Right.Mul(ndcX)).Add(cam.Up.Mul(ndcY))
			dir = dir.Norm()
			// ray-sphere: |oc + t*dir|^2 = R^2
			b := oc.Dot(dir)
			c := oc.Dot(oc) - R*R
			disc := b*b - c
			if disc <= 0 {
				continue
			}
			sq := math.Sqrt(disc)
			var t float64
			if inside {
				t = -b + sq // exit point: the inner membrane
			} else {
				t = -b - sq // entry point: the outer membrane
			}
			if t <= 0.05 {
				continue
			}
			hit := cam.Pos.Add(dir.Mul(t))
			// depth of the hit point in camera space (matches zbuf)
			cd := hit.Sub(cam.Pos)
			depth := cd.Dot(cam.Fwd)
			idx := y*SW + x
			if depth >= zbuf[idx] || depth <= 0.05 {
				continue
			}
			// surface normal (outward)
			n := hit.Sub(C).Mul(1 / R)
			// spherical UV for the smoke texture
			u := math.Atan2(n.Y, n.X)/(2*math.Pi) + 0.5
			v := math.Acos(clamp(n.Z, -1, 1)) / math.Pi
			// slow drift so the smoke churns
			u += time * 0.02
			v += time * 0.015
			tx := int(u*16) & 15
			ty := int(v*16) & 15
			ti := (ty*16 + tx) * 3
			r, g, b2 := float64(sh[ti]), float64(sh[ti+1]), float64(sh[ti+2])

			// shade: sun diffuse + ambient, darker on the inner face
			var nd float64
			if inside {
				nd = math.Abs(n.Dot(sun)) // inner membrane lit from both sides
				nd = 0.35 + 0.45*nd
			} else {
				nd = math.Max(n.Dot(sun), 0)
				nd = 0.45 + 0.55*nd
			}
			// chunky quantization to keep the pixel-art look
			nd = math.Floor(nd*4+0.5) / 4
			r *= nd
			g *= nd
			b2 *= nd

			// alpha: opaque outside (soft rim), see-through from inside
			var a float64
			if inside {
				a = 0.60 // inner membrane: dark, slightly see-through
			} else {
				// soft rim: fade out over the outer 25% of the projected disc
				rr := math.Hypot(float64(x)-sx, float64(y)-sy) / rp
				a = 0.96 * clamp((1-rr)/0.25, 0, 1)
			}
			a *= inten
			// quantize alpha too
			a = math.Floor(a*6+0.5) / 6

			// fog
			f := fogAt(depth)
			if f > 0 {
				r = r*(1-f) + fogR*f
				g = g*(1-f) + fogG*f
				b2 = b2*(1-f) + fogB*f
			}
			o := idx * 4
			fb[o] = clampByte(float64(fb[o])*(1-a) + r*a)
			fb[o+1] = clampByte(float64(fb[o+1])*(1-a) + g*a)
			fb[o+2] = clampByte(float64(fb[o+2])*(1-a) + b2*a)
		}
	}
}
