package main

import "math"

// drawSmokeSphere renders a smoke cloud as a real textured sphere (Valorant
// style): a dark grey membrane you can walk through.
//
//   - from outside: the sphere is nearly opaque (fades softly at the rim)
//   - from inside: the whole view is tinted dark grey — a dense haze with a
//     fine chunky grain and a soft gradient (looking straight at the wall of
//     the sphere is thicker/darker than glancing along it)
//
// The outside path is ray-cast per pixel, split across the worker pool, with
// incremental ray-sphere terms and no trig (the texture is mapped from the
// surface normal). The inside path is a full-screen pass (the membrane wraps
// around the camera, so it is not depth-tested).
func drawSmokeSphere(cam *Camera, s *SmokeArea, time float64) {
	if s.Life <= 0 || smokeTex == nil {
		return
	}
	life := s.Life / s.Max
	age := 1 - life
	inten := clamp(age/0.06, 0, 1) * clamp(life/0.3, 0, 1)
	if inten <= 0.01 {
		return
	}
	R := s.Radius
	C := V3(s.Pos.X, s.Pos.Y, s.Pos.Z+R*0.55) // centre a bit above the ground

	oc := cam.Pos.Sub(C)
	dC := oc.Len()
	if dC < R {
		drawSmokeInside(cam, oc, R, time, inten)
		return
	}

	// ---------- outside: textured sphere ----------
	cc := cam.ToCam(C)
	if cc.Z < 0.2 {
		return
	}
	invz := 1 / cc.Z
	sx := float64(SW)/2 + cc.X*cam.Focal*invz
	sy := float64(SH)/2 - cc.Y*cam.Focal*invz
	dd := math.Sqrt(math.Max(dC*dC-R*R, 0.01))
	rp := cam.Focal * R / dd
	if rp > float64(SW)*2 {
		rp = float64(SW) * 2
	}
	x0, x1 := int(sx-rp), int(sx+rp)
	y0, y1 := int(sy-rp), int(sy+rp)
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

	shaded := &smokeTex.Shaded
	fogR, fogG, fogB := float64(fogColor[0]), float64(fogColor[1]), float64(fogColor[2])
	invR := 1 / R
	invFocal := 1 / cam.Focal
	halfW := float64(SW) / 2
	halfH := float64(SH) / 2
	du := time * 0.02
	dv := time * 0.015
	ocDot := oc.Dot(oc) - R*R

	parallelFor(func(band, bands int) {
		by0 := y0 + band*(y1-y0+1)/bands
		by1 := y0 + (band+1)*(y1-y0+1)/bands
		for y := by0; y < by1; y++ {
			ndcY := (halfH - (float64(y) + 0.5)) * invFocal
			dx := cam.Fwd.X + cam.Up.X*ndcY + cam.Right.X*((float64(x0)+0.5-halfW)*invFocal)
			dy := cam.Fwd.Y + cam.Up.Y*ndcY + cam.Right.Y*((float64(x0)+0.5-halfW)*invFocal)
			dz := cam.Fwd.Z + cam.Up.Z*ndcY + cam.Right.Z*((float64(x0)+0.5-halfW)*invFocal)
			stepX := cam.Right.X * invFocal
			stepY := cam.Right.Y * invFocal
			stepZ := cam.Right.Z * invFocal

			// a = d·d and b = oc·d are stepped along the row (camera basis is
			// orthonormal, so a = 1 + ndcX² + ndcY²)
			aRow := 1 + ndcY*ndcY
			bRow := oc.X*cam.Fwd.X + oc.Y*cam.Fwd.Y + oc.Z*cam.Fwd.Z +
				(oc.X*cam.Up.X+oc.Y*cam.Up.Y+oc.Z*cam.Up.Z)*ndcY
			ocRight := oc.X*cam.Right.X + oc.Y*cam.Right.Y + oc.Z*cam.Right.Z
			aX := (float64(x0) + 0.5 - halfW) * invFocal
			aX2 := aX * aX
			aStep := 2 * aX * invFocal
			aStep2 := invFocal * invFocal
			bX := ocRight * aX
			bStep := ocRight * invFocal

			for x := x0; x <= x1; x++ {
				a := aRow + aX2
				b := bRow + bX
				disc := b*b - a*ocDot
				if disc > 0 {
					sq := math.Sqrt(disc)
					t := (-b - sq) / a // entry point; t == camera-space depth
					if t > 0.05 {
						idx := y*SW + x
						if t < zbuf[idx] {
							nx := (oc.X + t*dx) * invR
							ny := (oc.Y + t*dy) * invR
							nz := (oc.Z + t*dz) * invR

							nd := nx*sunDir.X + ny*sunDir.Y + nz*sunDir.Z
							if nd < 0 {
								nd = 0
							}
							nd = 0.45 + 0.55*nd
							lvl := int(nd*15 + 0.5)
							if lvl < 1 {
								lvl = 1
							} else if lvl > 15 {
								lvl = 15
							}
							sh := &shaded[lvl]

							// fine grain: 6 repeats, mirrored wrap (no seam)
							u := (nx*0.5 + ny*0.25 + 0.5 + du) * 6.0
							v := (nz*0.5 + 0.5 + dv) * 6.0
							iu := int(u)
							if u < 0 {
								iu--
							}
							u -= float64(iu)
							if u > 0.5 {
								u = 1 - u
							}
							iv := int(v)
							if v < 0 {
								iv--
							}
							v -= float64(iv)
							if v > 0.5 {
								v = 1 - v
							}
							tx := int(u * float64(TS))
							ty := int(v * float64(TS))
							if tx >= TS {
								tx = TS - 1
							}
							if ty >= TS {
								ty = TS - 1
							}
							ti := (ty*TS + tx) * 3
							r := float64(sh[ti])
							g := float64(sh[ti+1])
							bl := float64(sh[ti+2])

							// soft rim: fade over the outer 25% of the disc
							ex := float64(x) - sx
							ey := float64(y) - sy
							rr := math.Sqrt(ex*ex+ey*ey) / rp
							alpha := 0.96 * clamp((1-rr)/0.25, 0, 1) * inten
							if alpha > 0.004 {
								if t > fogStart {
									f := fogAt(t)
									if f > 0 {
										r = r*(1-f) + fogR*f
										g = g*(1-f) + fogG*f
										bl = bl*(1-f) + fogB*f
									}
								}
								o := idx * 4
								ia := 1 - alpha
								fb[o] = clampByte(float64(fb[o])*ia + r*alpha)
								fb[o+1] = clampByte(float64(fb[o+1])*ia + g*alpha)
								fb[o+2] = clampByte(float64(fb[o+2])*ia + bl*alpha)
							}
						}
					}
				}
				dx += stepX
				dy += stepY
				dz += stepZ
				aX2 += aStep
				aStep += aStep2
				bX += bStep
			}
		}
	})
}

// drawSmokeInside renders the view from inside a smoke cloud: a full-screen
// dark grey haze. Looking straight at the membrane (perpendicular) shows more
// thickness -> darker; glancing along it is lighter. A fine chunky grain
// (the smoke texture tiled in screen space, slowly drifting) keeps the
// pixel-art feel, and the room stays faintly visible underneath.
func drawSmokeInside(cam *Camera, oc Vec3, R, time, inten float64) {
	base := smokeTex.Base
	fogR, fogG, fogB := float64(fogColor[0]), float64(fogColor[1]), float64(fogColor[2])
	invR := 1 / R
	halfW := float64(SW) / 2
	halfH := float64(SH) / 2
	invFocal := 1 / cam.Focal

	// drift of the screen-space grain (in texels)
	driftX := int(time * 6)
	driftY := int(time * 3)

	parallelFor(func(band, bands int) {
		y0 := band * SH / bands
		y1 := (band + 1) * SH / bands
		for y := y0; y < y1; y++ {
			ndcY := (halfH - (float64(y) + 0.5)) * invFocal
			ty := (y + driftY) & (TS - 1)
			for x := 0; x < SW; x++ {
				ndcX := ((float64(x) + 0.5) - halfW) * invFocal
				// view direction (not normalised; fine for a dot product)
				dx := cam.Fwd.X + cam.Right.X*ndcX + cam.Up.X*ndcY
				dy := cam.Fwd.Y + cam.Right.Y*ndcX + cam.Up.Y*ndcY
				dz := cam.Fwd.Z + cam.Right.Z*ndcX + cam.Up.Z*ndcY
				dl := math.Sqrt(dx*dx + dy*dy + dz*dz)
				if dl < 1e-6 {
					continue
				}
				// normal of the membrane where the ray leaves the sphere
				nx := (oc.X + dx*(1/dl)*R) * invR
				ny := (oc.Y + dy*(1/dl)*R) * invR
				nz := (oc.Z + dz*(1/dl)*R) * invR
				// |n . dir|: 1 = looking straight at the wall (thickest),
				// 0 = glancing along the membrane
				facing := math.Abs((nx*dx + ny*dy + nz*dz) / dl)

				// thickness -> alpha: dense in the middle of the view, thinner
				// at the edges (where you look along the membrane)
				alpha := (0.40 + 0.22*facing) * inten

				tx := (x + driftX) & (TS - 1)
				ti := (ty*TS + tx) * 3
				// shade the grain with a soft gradient (brighter when glancing)
				g := 0.55 + 0.5*facing
				r := float64(base[ti]) * g
				gg := float64(base[ti+1]) * g
				b := float64(base[ti+2]) * g

				// slight fog tint near the far side of the sphere
				if fogR > 0 {
					ff := 0.12
					r = r*(1-ff) + fogR*ff
					gg = gg*(1-ff) + fogG*ff
					b = b*(1-ff) + fogB*ff
				}

				o := (y*SW + x) * 4
				ia := 1 - alpha
				fb[o] = clampByte(float64(fb[o])*ia + r*alpha)
				fb[o+1] = clampByte(float64(fb[o+1])*ia + gg*alpha)
				fb[o+2] = clampByte(float64(fb[o+2])*ia + b*alpha)
			}
		}
	})
}
