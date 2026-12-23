package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Every defuse map has staircases; none of their boxes overlap other
// geometry, and an actor can actually walk from the foot up onto the landing.
func TestDefuseStairs(t *testing.T) {
	for _, name := range MapsForMode(MODE_DEFUSE) {
		w := MapByName(name).Make()
		if len(w.Stairs) == 0 {
			t.Errorf("%s: no stairs", name)
			continue
		}
		// 1. no stair box overlaps a non-stair box
		var stairs []Box
		for _, b := range w.Boxes {
			if b.Stair {
				stairs = append(stairs, b)
			}
		}
		const e = 0.05
		for _, sb := range stairs {
			for _, o := range w.Boxes {
				if o.Stair || o.NoClip || o.Max.Z <= 0.05 {
					continue
				}
				if sb.Min.X < o.Max.X-e && sb.Max.X > o.Min.X+e &&
					sb.Min.Y < o.Max.Y-e && sb.Max.Y > o.Min.Y+e &&
					sb.Min.Z < o.Max.Z-e && sb.Max.Z > o.Min.Z+e {
					t.Errorf("%s: stair box at (%.0f,%.0f)-(%.0f,%.0f) overlaps geometry at (%.0f,%.0f)-(%.0f,%.0f)",
						name, sb.Min.X, sb.Min.Y, sb.Max.X, sb.Max.Y, o.Min.X, o.Min.Y, o.Max.X, o.Max.Y)
				}
			}
		}

		// 2. an actor walks up each staircase and ends on the landing
		for si, st := range w.Stairs {
			if st.Rise >= STEP_UP {
				t.Errorf("%s stair %d: rise %.2f >= STEP_UP %.2f", name, si, st.Rise, STEP_UP)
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
			// stand a little behind the foot, facing the climb
			start := V3(st.X-ux*1.5, st.Y-uy*1.5, 0.1)
			g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
			g.World = w
			p := g.AddPlayerID(1, "P", -1)
			p.Pos = start
			p.OnGround = true
			p.Yaw = math.Atan2(uy, ux)
			p.Pitch = 0
			wish := V3(ux, uy, 0)
			dt := 1.0 / 60.0
			// walk forward: the actor climbs the steps and ends up on the
			// landing (it may then walk off the far edge, so track the peak)
			peak := 0.0
			for i := 0; i < 120; i++ {
				StepActor(p, w, wish, false, dt)
				if p.Pos.Z > peak {
					peak = p.Pos.Z
				}
			}
			if peak < st.Top-0.05 {
				t.Errorf("%s stair %d at (%.0f,%.0f) dir %d: peak z=%.2f, want %.2f (pos %.1f,%.1f)",
					name, si, st.X, st.Y, st.Dir, peak, st.Top, p.Pos.X, p.Pos.Y)
			}
			if !p.OnGround && peak < st.Top-0.05 {
				t.Errorf("%s stair %d: actor never stood on the landing", name, si)
			}
		}
	}
}
