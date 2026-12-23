package main

import "math"

// drawSmokeSphere renders a smoke cloud as a real textured sphere (Valorant
// style): a dark grey membrane you can walk through.
//
//   - from outside: the sphere is nearly opaque (fades softly at the rim)
//   - from inside: you see the inner membrane, darker and slightly see-through
//
// Performance notes: when the player is inside the cloud every screen pixel
// is covered, so the loop is split across the worker pool and the per-pixel
// math is kept to one sqrt and no trig at all (the texture is mapped from the
// surface normal directly, not from spherical angles).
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

	shaded := &smokeTex.Shaded
	fogR, fogG, fogB := float64(fogColor[0]), float64(fogColor[1]), float64(fogColor[2])
	invR := 1 / R
	invFocal := 1 / cam.Focal
	halfW := float64(SW) / 2
	halfH := float64(SH) / 2

	// texture drift so the smoke churns
	du := time * 0.02
	dv := time * 0.015

	// ray direction for pixel (x,y) is  d = Fwd + Right*ndcX + Up*ndcY  (not
	// normalised). Because Fwd, Right and Up are orthonormal, d·Fwd == 1, so
	// the quadratic parameter t is exactly the camera-space depth.
	ocDot := oc.Dot(oc) - R*R

	parallelFor(func(band, bands int) {
		by0 := y0 + band*(y1-y0+1)/bands
		by1 := y0 + (band+1)*(y1-y0+1)/bands
		for y := by0; y < by1; y++ {
			ndcY := (halfH - (float64(y) + 0.5)) * invFocal
			// row base at ndcX = 0
			dx0 := cam.Fwd.X + cam.Up.X*ndcY
			dy0 := cam.Fwd.Y + cam.Up.Y*ndcY
			dz0 := cam.Fwd.Z + cam.Up.Z*ndcY
			// per-pixel step along x
			stepX := cam.Right.X * invFocal
			stepY := cam.Right.Y * invFocal
			stepZ := cam.Right.Z * invFocal
			ndcX0 := (float64(x0) + 0.5 - halfW) * invFocal
			dx := dx0 + cam.Right.X*ndcX0
			dy := dy0 + cam.Right.Y*ndcX0
			dz := dz0 + cam.Right.Z*ndcX0

			// a = d·d and b = ocÂ·d, computed incrementally: the camera basis
			// is orthonormal so a = 1 + ndcX² + ndcY²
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
				// --- ray / sphere ---
				a := aRow + aX2
				b := bRow + bX
				disc := b*b - a*ocDot
				if disc > 0 {
					sq := math.Sqrt(disc)
					var t float64
					if inside {
						t = (-b + sq) / a
					} else {
						t = (-b - sq) / a
					}
					// t is the camera-space depth (d·Fwd == 1)
					if t > 0.05 && t < 1e29 {
						idx := y*SW + x
						if t < zbuf[idx] {
							// normal at the hit point: n = (oc + t*d) / R
							nx := (oc.X + t*dx) * invR
							ny := (oc.Y + t*dy) * invR
							nz := (oc.Z + t*dz) * invR

							// shade level from the sun (no trig, 16 levels)
							var nd float64
							if inside {
								nd = 0.35 + 0.45*math.Abs(nx*sunDir.X+ny*sunDir.Y+nz*sunDir.Z)
							} else {
								nd = nx*sunDir.X + ny*sunDir.Y + nz*sunDir.Z
								if nd < 0 {
									nd = 0
								}
								nd = 0.45 + 0.55*nd
							}
							// texture mapping from the normal: 3 repeats, mirrored
							// (no wrap seam) so the smoke has fine grain
							u := (nx*0.5 + ny*0.25 + 0.5 + du) * 3.0
							v := (nz*0.5 + 0.5 + dv) * 3.0
							// mirror-wrap into 0..1 without math.Floor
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

							var r, g, bl float64
							if inside {
								// smooth shading: the inner membrane has no
								// banding, just a soft falloff
								base := smokeTex.Base
								r = float64(base[ti]) * nd
								g = float64(base[ti+1]) * nd
								bl = float64(base[ti+2]) * nd
							} else {
								lvl := int(nd*15 + 0.5)
								if lvl < 1 {
									lvl = 1
								} else if lvl > 15 {
									lvl = 15
								}
								sh := &shaded[lvl]
								r = float64(sh[ti])
								g = float64(sh[ti+1])
								bl = float64(sh[ti+2])
							}

							// alpha: opaque outside with a soft rim, ~60% inside
							var alpha float64
							if inside {
								alpha = 0.80 * inten
							} else {
								ex := float64(x) - sx
								ey := float64(y) - sy
								rr := math.Sqrt(ex*ex+ey*ey) / rp
								alpha = 0.96 * clamp((1-rr)/0.25, 0, 1) * inten
							}
							if alpha <= 0.004 {
								dx += stepX
								dy += stepY
								dz += stepZ
								continue
							}

							// fog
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
