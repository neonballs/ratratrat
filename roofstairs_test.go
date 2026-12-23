package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Roof stairs: every staircase must be clear of other geometry, inside the
// map, and actually walkable from the street up onto the rooftop.
func TestDefuseRoofStairs(t *testing.T) {
	for _, name := range MapsForMode(MODE_DEFUSE) {
		w := MapByName(name).Make()
		// the tall roof staircases are the ones recorded with >= 5 steps
		var roofs []StairInfo
		for _, st := range w.Stairs {
			if st.Top >= 4.0 {
				roofs = append(roofs, st)
			}
		}
		if len(roofs) < 4 {
			t.Errorf("%s: only %d roof staircases", name, len(roofs))
			continue
		}

		// 1. stair boxes never overlap solid geometry
		const e = 0.05
		for _, sb := range w.Boxes {
			if !sb.Stair {
				continue
			}
			for _, o := range w.Boxes {
				if o.Stair || o.NoClip || o.Max.Z <= 0.05 {
					continue
				}
				if sb.Min.X < o.Max.X-e && sb.Max.X > o.Min.X+e &&
					sb.Min.Y < o.Max.Y-e && sb.Max.Y > o.Min.Y+e &&
					sb.Min.Z < o.Max.Z-e && sb.Max.Z > o.Min.Z+e {
					t.Errorf("%s: stair box (%.1f,%.1f)-(%.1f,%.1f) z<=%.2f overlaps geometry (%.1f,%.1f)-(%.1f,%.1f) z<=%.2f",
						name, sb.Min.X, sb.Min.Y, sb.Max.X, sb.Max.Y, sb.Max.Z,
						o.Min.X, o.Min.Y, o.Max.X, o.Max.Y, o.Max.Z)
				}
			}
		}

		// 2. each roof staircase climbs to a real roof and is walkable
		for si, st := range roofs {
			if st.Rise >= STEP_UP {
				t.Errorf("%s stair %d: rise %.3f >= STEP_UP %.2f", name, si, st.Rise, STEP_UP)
			}
			ux, uy := 0.0, 1.0
			switch st.Dir {
			case 0:
				ux, uy = 1, 0
			case 1:
				ux, uy = -1, 0
			case 2:
				ux, uy = 0, 1
			case 3:
				ux, uy = 0, -1
			}
			// the far edge of the landing must abut a solid roof at st.Top
			total := float64(st.Steps)*st.Run + st.Land
			ex, ey := st.X+ux*total, st.Y+uy*total
			roof := false
			for _, b := range w.Boxes {
				if b.Stair || b.NoClip || math.Abs(b.Max.Z-st.Top) > 0.06 {
					continue
				}
				// landing end sits on the box's near face, within its width
				if ex >= b.Min.X-0.3 && ex <= b.Max.X+0.3 && ey >= b.Min.Y-0.3 && ey <= b.Max.Y+0.3 {
					roof = true
				}
			}
			if !roof {
				t.Errorf("%s stair %d at (%.0f,%.0f) dir %d: landing ends at (%.1f,%.1f), no roof at z=%.2f there",
					name, si, st.X, st.Y, st.Dir, ex, ey, st.Top)
			}

			// 3. walk it: start behind the foot, run forward, get onto the roof
			g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
			g.World = w
			p := g.AddPlayerID(1, "P", -1)
			p.Pos = V3(st.X-ux*1.5, st.Y-uy*1.5, 0.1)
			p.OnGround = true
			p.Yaw = math.Atan2(uy, ux)
			peak, onRoof := 0.0, false
			wish := V3(ux, uy, 0)
			for i := 0; i < 260; i++ {
				StepActor(p, w, wish, false, 1.0/60.0)
				if p.Pos.Z > peak {
					peak = p.Pos.Z
				}
				if p.OnGround && p.Pos.Z >= st.Top-0.06 {
					for _, b := range w.Boxes {
						if b.Stair || b.NoClip || math.Abs(b.Max.Z-st.Top) > 0.1 {
							continue
						}
						if p.Pos.X >= b.Min.X && p.Pos.X <= b.Max.X && p.Pos.Y >= b.Min.Y && p.Pos.Y <= b.Max.Y {
							onRoof = true
						}
					}
				}
			}
			if peak < st.Top-0.06 {
				t.Errorf("%s stair %d at (%.0f,%.0f) dir %d: peak z=%.2f, want %.2f (ended %.1f,%.1f)",
					name, si, st.X, st.Y, st.Dir, peak, st.Top, p.Pos.X, p.Pos.Y)
			} else if !onRoof {
				t.Errorf("%s stair %d at (%.0f,%.0f): reached z=%.2f but never stood on the roof",
					name, si, st.X, st.Y, peak)
			}
		}
	}
}

// Stairs must not wall off the map: the bot nav grid still has to connect
// both bases to each other and to every bomb site.
func TestDefuseStairsKeepNavConnected(t *testing.T) {
	for _, name := range MapsForMode(MODE_DEFUSE) {
		w := MapByName(name).Make()
		n := buildNavGrid(w)
		if n == nil {
			t.Fatalf("%s: no nav grid", name)
		}
		targets := []Vec3{w.RedBase, w.BluBase}
		targets = append(targets, w.BombSites...)
		for _, a := range targets {
			for _, b := range targets {
				if len(n.Path(a, b)) == 0 {
					t.Errorf("%s: nav path (%.0f,%.0f) -> (%.0f,%.0f) is blocked", name, a.X, a.Y, b.X, b.Y)
				}
			}
		}
	}
}
