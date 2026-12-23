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
	WK_FLASH
	WK_SMOKE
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
	Name       string
	CD         float64 // cooldown after the last shot of a burst
	Damage     int
	Pellets    int
	Spread     float64
	Kind       int
	Speed      float64 // projectile speed (m/s)
	Radius     float64 // explosion / fire radius
	Short      string  // short label for the HUD
	Burst      int     // shots per trigger pull (0 or 1 = single)
	BurstDelay float64 // delay between burst shots
}

var Weapons = [NUMW]WeaponDef{
	W_KNIFE:     {Name: "KNIFE", CD: 0.42, Damage: 101, Pellets: 1, Kind: WK_MELEE, Short: "KNIFE"},
	W_RAIL:      {Name: "INSTAGIB", CD: 2.0, Damage: 1000, Pellets: 1, Kind: WK_HITSCAN, Short: "RAIL"},
	W_SHOTGUN:   {Name: "SHOTGUN", CD: 0.85, Damage: 9, Pellets: 8, Spread: 0.09, Kind: WK_SHOTGUN, Short: "SHOT"},
	W_MGUN:      {Name: "MACHINEGUN", CD: 0.085, Damage: 9, Pellets: 1, Spread: 0.035, Kind: WK_HITSCAN, Short: "MGUN"},
	W_DBLBARREL: {Name: "DOUBLE BARREL", CD: 1.85, Damage: 11, Pellets: 10, Spread: 0.10, Kind: WK_SHOTGUN, Short: "DBAR", Burst: 2, BurstDelay: 0.16},
	W_ROCKET:    {Name: "ROCKET LAUNCHER", CD: 0.90, Damage: 90, Pellets: 1, Kind: WK_ROCKET, Speed: 26, Radius: 6.0, Short: "RCKT"},
	W_BOW:       {Name: "BOW", CD: 1.00, Damage: 85, Pellets: 1, Kind: WK_ARROW, Speed: 55, Short: "BOW"},
	W_AR:        {Name: "ASSAULT RIFLE", CD: 0.11, Damage: 8, Pellets: 1, Spread: 0.03, Kind: WK_HITSCAN, Short: "AR"},
	W_KNIVES:    {Name: "THROWING KNIVES", CD: 0.22, Damage: 35, Pellets: 1, Spread: 0.01, Kind: WK_THROW, Speed: 45, Short: "KNVS"},
	W_STICKY:    {Name: "STICKY GRENADE", CD: 0.80, Damage: 100, Pellets: 1, Kind: WK_STICKY, Speed: 22, Radius: 6.0, Short: "STKY"},
	W_MOLOTOV:   {Name: "MOLOTOV", CD: 0.90, Damage: 18, Pellets: 1, Kind: WK_MOLOTOV, Speed: 18, Radius: 3.5, Short: "MOLO"},
}

// Standard loadout (no class modifier): knife + instagib, shotgun, machinegun.
var StandardLoadout = []int{W_KNIFE, W_RAIL, W_SHOTGUN, W_MGUN}

// ClassDef is one class in class mode: a main weapon plus stat modifiers.
type ClassDef struct {
	Name   string
	Weapon int
	Health float64 // max health multiplier
	Speed  float64 // movement speed multiplier
	Desc   string
	// PreferredRange is the distance a bot of this class likes to fight at.
	PreferredRange float64
	// Team restricts the class to a side in team modes (-1 = any).
	Team int
	// Ability is a special action this class can use (see ABIL_*).
	Ability int
}

// Class abilities.
const (
	ABIL_NONE   = iota
	ABIL_WALL   // retired: kept so old saves stay readable
	ABIL_SPOT   // sniper: long-range eyes, calls out what it sees
	ABIL_PLANT  // attacker support: plant faster, heal nearby teammates
	ABIL_DEFUSE // defender support: defuse faster, heal nearby teammates
	ABIL_ARMOR  // defuse tank: takes a third less damage from everything
)

// ArmorScale is the damage multiplier applied to an ABIL_ARMOR actor.
const ArmorScale = 0.80

var Classes = []ClassDef{
	{Name: "RUNNER", Weapon: W_SHOTGUN, Health: 0.75, Speed: 1.25, Desc: "FAST, FRAGILE SHOTGUNNER", PreferredRange: 9, Team: -1},
	{Name: "HEAVY", Weapon: W_MGUN, Health: 1.80, Speed: 0.75, Desc: "TANKY, SLOW MACHINE GUNNER", PreferredRange: 18, Team: -1},
	{Name: "SNIPER", Weapon: W_RAIL, Health: 0.90, Speed: 1.00, Desc: "ONE-SHOT RAIL, FRAGILE", PreferredRange: 30, Team: -1},
	{Name: "ROCKETEER", Weapon: W_ROCKET, Health: 1.00, Speed: 1.00, Desc: "SPLASH DAMAGE, SELF-RISK", PreferredRange: 18, Team: -1},
	{Name: "ARCHER", Weapon: W_BOW, Health: 0.85, Speed: 1.15, Desc: "FAST, SILENT ARROWS", PreferredRange: 22, Team: -1},
	{Name: "ASSAULT", Weapon: W_AR, Health: 1.25, Speed: 1.00, Desc: "ALL-ROUND RIFLEMAN", PreferredRange: 16, Team: -1},
	{Name: "KNIFER", Weapon: W_KNIVES, Health: 0.80, Speed: 1.30, Desc: "VERY FAST, THROWS KNIVES", PreferredRange: 12, Team: -1},
	{Name: "DEMO", Weapon: W_STICKY, Health: 1.10, Speed: 1.00, Desc: "STICKY BOMBS", PreferredRange: 15, Team: -1},
	{Name: "PYRO", Weapon: W_MOLOTOV, Health: 1.10, Speed: 1.10, Desc: "BURNING MOLOTOVS", PreferredRange: 14, Team: -1},
	{Name: "GUNNER", Weapon: W_DBLBARREL, Health: 0.95, Speed: 1.10, Desc: "CLOSE-RANGE DOUBLE BARREL", PreferredRange: 8, Team: -1},
}

// DefuseClasses are the forced classes for BOMB DEFUSE. The first four are
// the attackers' picks, the last four the defenders'. Same four roles each
// side, but each side gets its own loadout and ability.
//
// The roles are deliberately far apart: a SCOUT has 70 health and moves 35%
// faster than normal, a BREACHER/SENTINEL has 145 health, moves 20% slower
// and shrugs off a third of all incoming damage. Nobody is "average".
var DefuseClasses = []ClassDef{
	// --- attackers ---
	{Name: "SCOUT", Weapon: W_AR, Health: 0.70, Speed: 1.35,
		Desc: "GLASS RUSHER — FAST LIGHT RIFLE", PreferredRange: 14, Team: 0, Ability: ABIL_NONE},
	{Name: "SNIPER", Weapon: W_RAIL, Health: 0.80, Speed: 0.92,
		Desc: "ONE-SHOT RAIL — WATCHES THE LANE", PreferredRange: 30, Team: 0, Ability: ABIL_SPOT},
	{Name: "SUPPORT", Weapon: W_MGUN, Health: 1.05, Speed: 0.95,
		Desc: "PLANTS FAST, HEALS TEAMMATES", PreferredRange: 16, Team: 0, Ability: ABIL_PLANT},
	{Name: "BREACHER", Weapon: W_SHOTGUN, Health: 1.45, Speed: 0.80,
		Desc: "TANK — ARMOURED, POINT-BLANK SHOTGUN", PreferredRange: 7, Team: 0, Ability: ABIL_ARMOR},
	// --- defenders ---
	{Name: "SCOUT", Weapon: W_AR, Health: 0.70, Speed: 1.35,
		Desc: "ROTATES BETWEEN SITES FAST", PreferredRange: 14, Team: 1, Ability: ABIL_NONE},
	{Name: "SNIPER", Weapon: W_RAIL, Health: 0.80, Speed: 0.92,
		Desc: "ONE-SHOT RAIL — HOLDS THE LONG LANE", PreferredRange: 30, Team: 1, Ability: ABIL_SPOT},
	{Name: "SUPPORT", Weapon: W_MGUN, Health: 1.05, Speed: 0.95,
		Desc: "DEFUSES FAST, HEALS TEAMMATES", PreferredRange: 16, Team: 1, Ability: ABIL_DEFUSE},
	{Name: "SENTINEL", Weapon: W_DBLBARREL, Health: 1.45, Speed: 0.80,
		Desc: "TANK — ARMOURED, HOLDS A CORNER", PreferredRange: 8, Team: 1, Ability: ABIL_ARMOR},
}

// DefuseClassSlots is how many classes each side picks from.
const DefuseClassSlots = 4

// DefuseClassFor returns the DefuseClasses index for a team and a slot
// (0 = scout, 1 = sniper, 2 = support).
func DefuseClassFor(team, slot int) int {
	if slot < 0 || slot >= DefuseClassSlots {
		return 0
	}
	return team*DefuseClassSlots + slot
}

// Health regeneration: after RegenDelay seconds without damage, health
// climbs at RegenRate HP/s back to the actor's max health.
const (
	RegenDelay = 3.0  // seconds without taking damage before regen starts
	RegenRate  = 22.0 // HP per second once it starts
)

// Grenade types a player can carry (thrown with the grenade key).
const (
	GREN_FRAG = iota
	GREN_STICKY
	GREN_MOLOTOV
	GREN_C4
	GREN_FLASH
	GREN_SMOKE
	NUM_GREN
)

var GrenadeNames = [NUM_GREN]string{"FRAG", "STICKY", "MOLOTOV", "C4", "FLASH", "SMOKE"}

// Grenade blast tuning.
const (
	GREN_RADIUS         = 10.0 // frag blast radius
	GREN_DAMAGE         = 175.0
	GREN_STICKY_RADIUS  = 8.5
	GREN_STICKY_DAMAGE  = 150.0
	GREN_C4_RADIUS      = 12.0
	GREN_C4_DAMAGE      = 230.0
	GREN_MOLOTOV_RADIUS = 4.0
	GREN_MOLOTOV_DAMAGE = 18.0
	GREN_FLASH_RADIUS   = 24.0
	GREN_FLASH_BLIND    = 3.2 // seconds of blindness for a clear view of the flash
	GREN_SMOKE_RADIUS   = 6.5
	GREN_SMOKE_LIFE     = 9.0

	// Instagib streak: consecutive hits bank free shots (1, 2, 3, then 4 max).
	RAIL_MAX_STREAK = 4
	RAIL_FREE_CD    = 0.10 // tiny delay between banked free shots

	// Grenades are limited ammo: you carry up to GRENADE_MAX charges of your
	// chosen type. One charge regenerates every GRENADE_REGEN seconds, and
	// dying refills you to full.
	GRENADE_MAX      = 3
	GRENADE_REGEN    = 7.0
	GRENADE_THROW_CD = 0.35 // short anti-spam delay between throws
)

// SmokeArea is a smoke cloud: it blocks line of sight (bots can't see
// through it) and is drawn as a billowing grey blob.
type SmokeArea struct {
	Pos    Vec3
	Radius float64
	Life   float64
	Max    float64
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
		if IsTeamMode(g.Mode) && shooter != nil && a.Team == shooter.Team {
			continue
		}
		if g.Mode == MODE_WAVES && shooter != nil && shooter.IsBot && a.IsBot {
			continue
		}
		mn, mx := a.aabb()
		mn = mn.Sub(V3(0.12, 0.12, 0))
		mx = mx.Add(V3(0.12, 0.12, 0))
		t, _, ok := rayBox(o, dir, &Box{Min: mn, Max: mx}, best)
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
	case WK_SMOKE:
		g.smokeAt(gr.Pos, gr.Radius)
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

// SpawnAtForTest places an actor at a position (used by tests).
func (g *Game) SpawnAtForTest(a *Actor, p Vec3) {
	g.spawnAt(a, p)
}

// flashAt blinds every actor inside the blast radius. It is a pure area
// effect: walls do not shield anyone from the flash.
func (g *Game) flashAt(p Vec3, owner *Actor, radius float64) {
	ownerID := 0
	if owner != nil {
		ownerID = owner.ID
	}
	g.emit("flash", p, ownerID)
	g.addLight(p.Add(V3(0, 0, 0.4)), 26, 3.2, 0.5, [3]byte{255, 255, 255})
	blinded := 0
	for _, a := range g.Actors {
		if !a.Alive {
			continue
		}
		d := a.Pos.Dist(p)
		if d > radius {
			continue
		}
		f := 1 - d/radius
		a.Blind = GREN_FLASH_BLIND * (0.35 + 0.65*f)
		if a == g.Player {
			g.setMsg("FLASHED!")
			continue
		}
		// count enemies this flash caught (for the thrower's HUD counter)
		if owner != nil && owner != a && (!IsTeamMode(g.Mode) || owner.Team != a.Team) {
			blinded++
		}
	}
	if owner != nil && blinded > 0 {
		g.emitCount("flashed", p, ownerID, blinded)
	}
}

// smokeAt spawns a smoke cloud that blocks line of sight. The cloud is drawn
// by the client as soft billowing puffs (no square particles).
func (g *Game) smokeAt(p Vec3, radius float64) {
	g.Smokes = append(g.Smokes, &SmokeArea{Pos: p, Radius: radius, Life: GREN_SMOKE_LIFE, Max: GREN_SMOKE_LIFE})
	g.emit("smoke", p, 0)
}

// smokeBlocks reports whether smoke stops a from seeing b.
//
// Smoke is one-way: if the viewer is inside a cloud they can see out of it
// (slightly), but someone outside cannot see a target inside the smoke.
func (g *Game) smokeBlocks(a, b Vec3) bool {
	for _, s := range g.Smokes {
		if s.Life <= 0 {
			continue
		}
		// the viewer standing in the cloud: they can see out
		if a.Dist(s.Pos) < s.Radius*0.8 {
			continue
		}
		ab := b.Sub(a)
		l2 := ab.Dot(ab)
		if l2 < 1e-6 {
			continue
		}
		t := clamp(s.Pos.Sub(a).Dot(ab)/l2, 0, 1)
		cp := a.Add(ab.Mul(t))
		if cp.Dist(s.Pos) < s.Radius*0.8 {
			return true
		}
	}
	return false
}

// InSmoke reports whether a point is inside any smoke cloud.
func (g *Game) InSmoke(p Vec3) bool {
	for _, s := range g.Smokes {
		if s.Life > 0 && p.Dist(s.Pos) < s.Radius*0.8 {
			return true
		}
	}
	return false
}

func (g *Game) updateSmokes(dt float64) {
	n := g.Smokes[:0]
	for _, s := range g.Smokes {
		s.Life -= dt
		if s.Life > 0 {
			n = append(n, s)
		}
	}
	g.Smokes = n
}

// AddActorForTest adds a non-bot, non-player actor for tests.
func (g *Game) AddActorForTest(id int, name string) *Actor {
	a := &Actor{ID: id, Name: name, Team: -1, Alive: true, Health: 100, MaxHealth: 100, Color: [3]byte{200, 200, 200}}
	g.Actors = append(g.Actors, a)
	return a
}

// SmokeAtForTest spawns a smoke cloud (tests).
func (g *Game) SmokeAtForTest(p Vec3, r float64) { g.smokeAt(p, r) }
