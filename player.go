package ratratrat

import "math"

const (
	PR      = 0.42 // player radius
	PH      = 1.85 // player height
	EYE     = 1.60 // eye height
	GRAV    = 22.0
	JUMPVEL = 7.2
	MAXSPD  = 7.4
)

type AIState struct {
	Target     int
	Think      float64
	StrafeDir  float64
	StrafeTime float64
	JumpTimer  float64
	Wander     Vec3
	WanderTime float64
	Goal       Vec3
	HasGoal    bool
	FireHold   float64
	Alert      float64 // seconds of memory left after losing sight
	LastPos    Vec3    // last known position of the target
	Sees       bool
	React      float64 // seconds left before the bot may fire after acquiring
}

// Skill is a bot difficulty profile.
type Skill struct {
	SightRange float64 // max distance a bot can spot a target
	FOVCos     float64 // cosine of half the horizontal FOV
	TurnSpeed  float64 // radians/sec
	ThinkMin   float64
	ThinkMax   float64
	AimCone    float64 // radians of aim error tolerated before firing
	AimError   float64 // radians of random aim scatter per shot (0 = perfect)
	Reaction   float64 // seconds of delay before firing after spotting
	DashProb    float64 // per-frame chance to dash when engaged
	JumpProb    float64 // per-jump-timer chance to jump
	OrbProb     float64 // per-frame chance to fire a jump orb when engaged
	GrenadeProb float64 // per-frame chance to lob a frag grenade when engaged
	StrafeMin  float64
	StrafeMax  float64
}

var Skills = [3]Skill{
	// EASY
	{SightRange: 22, FOVCos: 0.42, TurnSpeed: 2.6, ThinkMin: 0.35, ThinkMax: 0.55, AimCone: 0.24, AimError: 0.22, Reaction: 0.70, DashProb: 0.002, JumpProb: 0.30, OrbProb: 0.002, GrenadeProb: 0.0015, StrafeMin: 0.9, StrafeMax: 1.8},
	// NORMAL
	{SightRange: 34, FOVCos: 0.50, TurnSpeed: 4.5, ThinkMin: 0.20, ThinkMax: 0.36, AimCone: 0.32, AimError: 0.12, Reaction: 0.30, DashProb: 0.006, JumpProb: 0.45, OrbProb: 0.006, GrenadeProb: 0.004, StrafeMin: 0.6, StrafeMax: 1.4},
	// HARD
	{SightRange: 48, FOVCos: 0.32, TurnSpeed: 7.0, ThinkMin: 0.12, ThinkMax: 0.22, AimCone: 0.42, AimError: 0.05, Reaction: 0.08, DashProb: 0.015, JumpProb: 0.60, OrbProb: 0.014, GrenadeProb: 0.010, StrafeMin: 0.4, StrafeMax: 1.0},
}

type Actor struct {
	ID         int
	Pos, Vel   Vec3
	Yaw, Pitch float64
	OnGround   bool
	Health     int
	Alive      bool
	Weapon     int
	Cool       [NUMW]float64
	OrbCD      float64
	DashCD     float64
	GrenadeCD  float64
	Respawn    float64
	Frags      int
	Deaths     int
	Team       int
	IsBot      bool
	Name       string
	Color      [3]byte
	Collar     [3]byte // per-player collar colour
	Carrying   int     // 0 none, 1 red flag, 2 blue flag
	AI         AIState
	HurtFlash  float64
	Bob        float64
	NetPrev    Vec3 // previous snapshot position (render interpolation)
	NetTarget  Vec3 // latest snapshot position
	Recoil     float64 // 0..1 viewmodel kick
	Muzzle     float64 // seconds of muzzle flash left
	Flashlight bool    // flashlight mode: own torch on/off
	Class      int     // class index (-1 = standard loadout)
	SpeedMult  float64 // movement speed multiplier (class)
	MaxHealth  int     // max health for this class
	Loadout    []int   // weapon ids by slot
	HoldRespawn bool   // server: don't auto-respawn yet (player is picking a class)
}

func (a *Actor) aabb() (Vec3, Vec3) {
	return V3(a.Pos.X-PR, a.Pos.Y-PR, a.Pos.Z), V3(a.Pos.X+PR, a.Pos.Y+PR, a.Pos.Z+PH)
}

// EyePos returns the eye position of the actor.
func (a *Actor) EyePos() Vec3 { return a.eyePos() }

func (a *Actor) eyePos() Vec3 {
	return V3(a.Pos.X, a.Pos.Y, a.Pos.Z+EYE)
}

func overlapBox(pmin, pmax Vec3, b Box) bool {
	return pmin.X < b.Max.X && pmax.X > b.Min.X &&
		pmin.Y < b.Max.Y && pmax.Y > b.Min.Y &&
		pmin.Z < b.Max.Z && pmax.Z > b.Min.Z
}

// moveBody integrates velocity with axis-separated collision against world boxes.
func (a *Actor) moveBody(w *World, dt float64) {
	const eps = 0.001
	// X
	a.Pos.X += a.Vel.X * dt
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		mn, mx := a.aabb()
		if overlapBox(mn, mx, *b) {
			if a.Vel.X > 0 {
				a.Pos.X = b.Min.X - PR - eps
			} else if a.Vel.X < 0 {
				a.Pos.X = b.Max.X + PR + eps
			}
			a.Vel.X = 0
		}
	}
	// Y
	a.Pos.Y += a.Vel.Y * dt
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		mn, mx := a.aabb()
		if overlapBox(mn, mx, *b) {
			if a.Vel.Y > 0 {
				a.Pos.Y = b.Min.Y - PR - eps
			} else if a.Vel.Y < 0 {
				a.Pos.Y = b.Max.Y + PR + eps
			}
			a.Vel.Y = 0
		}
	}
	// Z
	a.OnGround = false
	a.Pos.Z += a.Vel.Z * dt
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		mn, mx := a.aabb()
		if overlapBox(mn, mx, *b) {
			if a.Vel.Z <= 0 {
				a.Pos.Z = b.Max.Z + eps
				a.OnGround = true
			} else {
				a.Pos.Z = b.Min.Z - PH - eps
			}
			a.Vel.Z = 0
		}
	}
}

func accelerate(v *Vec3, wishDir Vec3, wishSpeed, accel, dt float64) {
	cur := v.X*wishDir.X + v.Y*wishDir.Y
	add := wishSpeed - cur
	if add <= 0 {
		return
	}
	acc := accel * wishSpeed * dt
	if acc > add {
		acc = add
	}
	v.X += wishDir.X * acc
	v.Y += wishDir.Y * acc
}

func friction(v *Vec3, dt float64) {
	sp := math.Hypot(v.X, v.Y)
	if sp < 0.01 {
		v.X, v.Y = 0, 0
		return
	}
	drop := sp * 5.5 * dt
	if drop > sp {
		drop = sp
	}
	ns := sp - drop
	v.X *= ns / sp
	v.Y *= ns / sp
}

// stepActor applies movement input (wishDir in world XY, already normalised or zero).
func StepActor(a *Actor, w *World, wishDir Vec3, jumpHeld bool, dt float64) {
	maxSpd := MAXSPD
	if a.SpeedMult > 0 {
		maxSpd = MAXSPD * a.SpeedMult
	}
	if a.OnGround {
		friction(&a.Vel, dt)
		accelerate(&a.Vel, wishDir, maxSpd, 10, dt)
		if jumpHeld {
			a.Vel.Z = JUMPVEL
			a.OnGround = false
		}
	} else {
		// Quake-style air acceleration: wish speed clamped to 30 for strafe gain.
		ws := maxSpd
		if ws > 30 {
			ws = 30
		}
		accelerate(&a.Vel, wishDir, ws, 1.1, dt)
	}
	a.Vel.Z -= GRAV * dt
	a.moveBody(w, dt)
}

func (a *Actor) addVelocity(d Vec3) {
	a.Vel = a.Vel.Add(d)
}

// Facing returns the horizontal forward vector.
func (a *Actor) Facing() Vec3 { return a.facing() }

// facing returns horizontal forward vector.
func (a *Actor) facing() Vec3 {
	return V3(math.Cos(a.Yaw), math.Sin(a.Yaw), 0)
}

func (a *Actor) aimDir() Vec3 {
	cp, sp := math.Cos(a.Pitch), math.Sin(a.Pitch)
	cy, sy := math.Cos(a.Yaw), math.Sin(a.Yaw)
	return V3(cy*cp, sy*cp, sp).Norm()
}
