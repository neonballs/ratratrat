package ratratrat

import "math"

// Weapon kinds drive how a weapon fires.
const (
	WK_MELEE = iota
	WK_HITSCAN
	WK_SHOTGUN
	WK_ROCKET
	WK_ARROW
	WK_THROW
	WK_STICKY
	WK_MOLOTOV
	WK_FRAG
)

const (
	W_KNIFE = iota
	W_RAIL
	W_SHOTGUN
	W_MGUN
	W_DBLBARREL
	W_ROCKET
	W_BOW
	W_AR
	W_KNIVES
	W_STICKY
	W_MOLOTOV
	NUMW
)

// WeaponDef describes one weapon.
type WeaponDef struct {
	Name    string
	CD      float64
	Damage  int
	Pellets int
	Spread  float64
	Kind    int
	Speed   float64 // projectile speed (m/s)
	Radius  float64 // explosion / fire radius
	Short   string  // short label for the HUD
}

var Weapons = [NUMW]WeaponDef{
	W_KNIFE:     {"KNIFE", 0.42, 101, 1, 0.0, WK_MELEE, 0, 0, "KNIFE"},
	W_RAIL:      {"INSTAGIB", 2.0, 1000, 1, 0.0, WK_HITSCAN, 0, 0, "RAIL"},
	W_SHOTGUN:   {"SHOTGUN", 0.85, 9, 8, 0.09, WK_SHOTGUN, 0, 0, "SHOT"},
	W_MGUN:      {"MACHINEGUN", 0.085, 9, 1, 0.035, WK_HITSCAN, 0, 0, "MGUN"},
	W_DBLBARREL: {"DOUBLE BARREL", 0.70, 11, 16, 0.12, WK_SHOTGUN, 0, 0, "DBAR"},
	W_ROCKET:    {"ROCKET LAUNCHER", 0.90, 90, 1, 0.0, WK_ROCKET, 26, 6.0, "RCKT"},
	W_BOW:       {"BOW", 1.00, 85, 1, 0.0, WK_ARROW, 55, 0, "BOW"},
	W_AR:        {"ASSAULT RIFLE", 0.11, 8, 1, 0.03, WK_HITSCAN, 0, 0, "AR"},
	W_KNIVES:    {"THROWING KNIVES", 0.22, 35, 1, 0.01, WK_THROW, 45, 0, "KNVS"},
	W_STICKY:    {"STICKY GRENADE", 0.80, 100, 1, 0.0, WK_STICKY, 22, 6.0, "STKY"},
	W_MOLOTOV:   {"MOLOTOV", 0.90, 18, 1, 0.0, WK_MOLOTOV, 18, 3.5, "MOLO"},
}

// Standard loadout (no class modifier): knife + instagib, shotgun, machinegun.
var StandardLoadout = []int{W_KNIFE, W_RAIL, W_SHOTGUN, W_MGUN}

// ClassDef is one class in class mode: a main weapon plus stat modifiers.
type ClassDef struct {
	Name    string
	Weapon  int
	Health  float64 // max health multiplier
	Speed   float64 // movement speed multiplier
	Desc    string
	// PreferredRange is the distance a bot of this class likes to fight at.
	PreferredRange float64
}

var Classes = []ClassDef{
	{"RUNNER", W_SHOTGUN, 0.75, 1.25, "FAST, FRAGILE SHOTGUNNER", 9},
	{"HEAVY", W_MGUN, 1.80, 0.75, "TANKY, SLOW MACHINE GUNNER", 18},
	{"SNIPER", W_RAIL, 0.90, 1.00, "ONE-SHOT RAIL, FRAGILE", 30},
	{"ROCKETEER", W_ROCKET, 1.00, 1.00, "SPLASH DAMAGE, SELF-RISK", 18},
	{"ARCHER", W_BOW, 0.85, 1.15, "FAST, SILENT ARROWS", 22},
	{"ASSAULT", W_AR, 1.25, 1.00, "ALL-ROUND RIFLEMAN", 16},
	{"KNIFER", W_KNIVES, 0.80, 1.30, "VERY FAST, THROWS KNIVES", 12},
	{"DEMO", W_STICKY, 1.10, 1.00, "STICKY BOMBS", 15},
	{"PYRO", W_MOLOTOV, 1.10, 1.10, "BURNING MOLOTOVS", 14},
	{"GUNNER", W_DBLBARREL, 0.95, 1.10, "CLOSE-RANGE DOUBLE BARREL", 8},
}

// FireArea is a lingering burning patch (molotov).
type FireArea struct {
	Pos    Vec3
	Radius float64
	Life   float64
	Max    float64
	Owner  *Actor
	Tick   float64
}

// rayActor returns the first actor (not the shooter) hit by a ray.
func (g *Game) rayActor(shooter *Actor, o, dir Vec3, maxT float64) *Actor {
	best := maxT
	var victim *Actor
	for _, a := range g.Actors {
		if a == shooter || !a.Alive {
			continue
		}
		if g.Mode == MODE_CTF && shooter != nil && a.Team == shooter.Team {
			continue
		}
		if g.Mode == MODE_WAVES && shooter != nil && shooter.IsBot && a.IsBot {
			continue
		}
		mn, mx := a.aabb()
		mn = mn.Sub(V3(0.12, 0.12, 0))
		mx = mx.Add(V3(0.12, 0.12, 0))
		t, _, ok := rayBox(o, dir, Box{Min: mn, Max: mx}, best)
		if ok && t < best {
			best = t
			victim = a
		}
	}
	return victim
}

func (g *Game) projectileHitActor(gr *Grenade, v *Actor) {
	switch gr.Kind {
	case WK_ROCKET:
		g.explodeAt(gr.Pos, gr.Owner, gr.Radius, float64(gr.Damage))
	case WK_STICKY:
		// stick to the victim, explode soon
		gr.Stuck = true
		gr.Vel = Vec3{}
		gr.Fuse = 1.2
		g.Grenades = append(g.Grenades, gr)
		g.damage(v, gr.Damage/2, gr.Owner)
	case WK_MOLOTOV:
		g.spawnFire(gr.Pos, gr.Owner, gr.Radius)
	default:
		// arrow / knife: direct damage
		by := gr.Owner
		if g.Mode == MODE_WAVES && v.IsBot && gr.Owner != nil && gr.Owner.IsBot {
			by = nil
		}
		g.damage(v, gr.Damage, by)
		g.impact(gr.Pos, 5, [3]byte{255, 220, 150})
	}
}

// projectileExpire handles a projectile that ran out of fuse mid-flight.
func (g *Game) projectileExpire(gr *Grenade) {
	switch gr.Kind {
	case WK_ROCKET, WK_STICKY:
		g.explodeAt(gr.Pos, gr.Owner, gr.Radius, float64(gr.Damage))
	case WK_MOLOTOV:
		g.spawnFire(gr.Pos, gr.Owner, gr.Radius)
	case WK_ARROW, WK_THROW:
		// fizzle
	default:
		g.explodeGrenade(gr.Pos, gr.Owner)
	}
}

// spawnFire starts a burning patch (molotov).
func (g *Game) spawnFire(p Vec3, owner *Actor, radius float64) {
	g.Fires = append(g.Fires, &FireArea{
		Pos: p, Radius: radius, Life: 4.0, Max: 4.0, Owner: owner, Tick: 0,
	})
	g.addLight(p.Add(V3(0, 0, 0.6)), 14, 2.4, 2.0, [3]byte{255, 140, 60})
	for i := 0; i < 30; i++ {
		ang := g.Rng.Float64() * 2 * math.Pi
		r := g.Rng.Float64() * radius
		pp := V3(p.X+math.Cos(ang)*r, p.Y+math.Sin(ang)*r, p.Z+0.2)
		v := V3((g.Rng.Float64()-0.5)*2, (g.Rng.Float64()-0.5)*2, 2+g.Rng.Float64()*3)
		g.Parts = append(g.Parts, &Particle{
			Pos: pp, Vel: v, Life: 0.5 + g.Rng.Float64()*0.6, Max: 1.1,
			Color: [3]byte{255, 140, 40}, Size: 0.25 + g.Rng.Float64()*0.2,
		})
	}
}

// AddLight spawns a short-lived flash light (exported for the client).
func (g *Game) AddLight(p Vec3, radius, strength, life float64, col [3]byte) {
	g.addLight(p, radius, strength, life, col)
}

// Burst spawns a quick outward particle burst in a colour.
func (g *Game) Burst(p Vec3, col [3]byte, n int) {
	for i := 0; i < n; i++ {
		v := V3(g.Rng.Float64()*2-1, g.Rng.Float64()*2-1, g.Rng.Float64()*2-1).Norm().Mul(3 + g.Rng.Float64()*9)
		g.Parts = append(g.Parts, &Particle{
			Pos: p, Vel: v, Life: 0.4 + g.Rng.Float64()*0.4, Max: 0.8,
			Color: col, Size: 0.16 + g.Rng.Float64()*0.12,
		})
	}
}

// DamageForTest applies damage directly (used by tests).
func (g *Game) DamageForTest(target *Actor, dmg int, by *Actor) {
	g.damage(target, dmg, by)
}
