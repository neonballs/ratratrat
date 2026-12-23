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
	Stress     float64 // 0..1 situational pressure (crowd, low health, hurt)
	SawLast    bool    // saw the target on the previous think (re-acquire costs reaction time)
	Retreat    float64 // seconds left of running away
	PrevJump   bool    // jump intent last tick (for fresh-press wall jumps)
	WallTries  float64 // cooldown between deliberate wall-run attempts

	// defuse mode
	Site     int     // assigned bomb site (0 = A, 1 = B, -1 = none)
	Camp     bool    // hold position and watch (defuse site anchors)
	CampYaw  float64 // yaw to watch while camping
	Hold     bool    // fight from here: do not push past the current spot
	Scout    bool    // defender roamer: patrol for the bomb instead of anchoring
	Role     int     // defuse role (DEFROLE_*)
	Flank    float64 // +-1: which side of the target this bot works round to
	Standoff float64 // preferred fighting distance for the current class
	Path     []Vec3  // nav waypoints to Goal
	PathI    int     // next waypoint index
	PathGoal Vec3    // goal the path was computed for
	PathT    float64 // seconds until the path is recomputed

	// cover & intel (all modes)
	Threat    Vec3    // where we believe the shooter is
	HasThreat bool    //
	CoverPos  Vec3    // spot that breaks the shooter's line of sight
	HasCover  bool    //
	CoverT    float64 // seconds left tucked in before peeking
	CoverCD   float64 // seconds before another dive for cover is allowed
}

// Skill is a bot difficulty profile.
type Skill struct {
	SightRange  float64 // max distance a bot can spot a target
	FOVCos      float64 // cosine of half the horizontal FOV
	TurnSpeed   float64 // radians/sec
	ThinkMin    float64
	ThinkMax    float64
	AimCone     float64 // radians of aim error tolerated before firing
	AimError    float64 // radians of random aim scatter per shot (0 = perfect)
	Reaction    float64 // seconds of delay before firing after spotting
	DashProb    float64 // per-frame chance to dash when engaged
	JumpProb    float64 // per-jump-timer chance to jump
	OrbProb     float64 // per-frame chance to fire a jump orb when engaged
	GrenadeProb float64 // per-frame chance to lob a frag grenade when engaged
	StrafeMin   float64
	StrafeMax   float64
}

var Skills = [3]Skill{
	// EASY
	{SightRange: 22, FOVCos: 0.42, TurnSpeed: 2.6, ThinkMin: 0.35, ThinkMax: 0.55, AimCone: 0.24, AimError: 0.22, Reaction: 0.90, DashProb: 0.002, JumpProb: 0.30, OrbProb: 0.002, GrenadeProb: 0.0015, StrafeMin: 0.9, StrafeMax: 1.8},
	// NORMAL
	{SightRange: 34, FOVCos: 0.50, TurnSpeed: 4.5, ThinkMin: 0.20, ThinkMax: 0.36, AimCone: 0.32, AimError: 0.12, Reaction: 0.48, DashProb: 0.006, JumpProb: 0.45, OrbProb: 0.006, GrenadeProb: 0.004, StrafeMin: 0.6, StrafeMax: 1.4},
	// HARD
	{SightRange: 48, FOVCos: 0.32, TurnSpeed: 7.0, ThinkMin: 0.12, ThinkMax: 0.22, AimCone: 0.42, AimError: 0.05, Reaction: 0.26, DashProb: 0.015, JumpProb: 0.60, OrbProb: 0.014, GrenadeProb: 0.010, StrafeMin: 0.4, StrafeMax: 1.0},
}

type Actor struct {
	ID                 int
	Pos, Vel           Vec3
	Yaw, Pitch         float64
	OnGround           bool
	Health             int
	Alive              bool
	Weapon             int
	Cool               [NUMW]float64
	OrbCD              float64
	DashCD             float64
	GrenadeCD          float64
	RailStreak         int     // consecutive instagib hits (0..RAIL_MAX_STREAK)
	RailFree           int     // instagib shots banked free by hits
	GrenadeAmmo        int     // grenade charges left (0..GRENADE_MAX)
	GrenadeRegen       float64 // seconds toward the next charge
	Respawn            float64
	Frags              int
	Deaths             int
	Team               int
	IsBot              bool
	Name               string
	Color              [3]byte
	Collar             [3]byte // per-player collar colour
	Carrying           int     // 0 none, 1 red flag, 2 blue flag
	AI                 AIState
	HurtFlash          float64
	Bob                float64
	NetPrev            Vec3    // previous snapshot position (render interpolation)
	NetTarget          Vec3    // latest snapshot position
	Recoil             float64 // 0..1 viewmodel kick
	Muzzle             float64 // seconds of muzzle flash left
	Flashlight         bool    // flashlight mode: own torch on/off
	Class              int     // class index (-1 = standard loadout)
	SpeedMult          float64 // movement speed multiplier (class)
	MaxHealth          int     // max health for this class
	Loadout            []int   // weapon ids by slot
	HoldRespawn        bool    // server: don't auto-respawn yet (player is picking a class)
	Dead               bool    // wave rats: finished dying, remove from the world
	GrenadeType        int     // which grenade this actor throws (GREN_*)
	C4Weapon           int     // weapon held while a C4 charge is armed
	WallRun            bool    // currently running along a wall (in the air)
	WallNormal         Vec3    // outward normal of the wall being run on
	WallRoll           float64 // model roll angle so the legs touch the wall
	WallJumped         bool    // jumped off a wall; can't re-attach to the SAME wall until landing
	WallLeft           bool    // fell off / lost a wall without jumping: no wall-run until landing
	LastWallNormal     Vec3    // normal of the wall we last jumped off
	WallRunJustStarted bool    // set on the tick a wallrun attaches
	WallJumpedNow      bool    // set on the tick a wall jump happens (for the event)
	PreMoveHSpd        float64 // horizontal speed before the last collision pass
	Use                bool    // USE key held this tick (defuse: plant / defuse)
	SlowT              float64 // (reserved) slow timer
	LivesLeft          int     // respawns remaining in limited-lives modes
	Out                bool    // eliminated: no more respawns this match
	LandSpeed          float64 // downward speed at the moment of the last landing
	Coyote             float64 // seconds of jump grace left after leaving the ground
	JumpBuf            float64 // seconds a jump press stays buffered
	JumpPress          bool    // jump was pressed this tick (fresh press, for wall jump)
	Blind              float64 // seconds of flash-blindness left
	SinceHurt          float64 // seconds since last damage (drives regen)
	RegenAcc           float64 // fractional health accumulator for regen
	MustPick           bool    // class mode: must pick a class before spawning
	LastHit            bool    // has this actor been damaged yet
	LastHitBy          int     // actor ID that last damaged this actor (0 = none)
	LastHitPos         Vec3    // where that damage came from
	LastHitT           float64 // game time of the last damage taken
	BurstLeft          int     // shots left in the current burst

	// slide (crouch-dash): squashes the body to a pancake and cuts friction
	Sliding    bool
	Slamming   bool    // driving down from an air slam
	SlamLanded bool    // set on the frame a slam lands (read by the game)
	SlideT     float64 // (legacy) unused
	SlideCD    float64 // (legacy) unused: there is no slide cooldown
	BodyH      float64 // current body height (PH when standing)
	BodyR      float64 // current body radius (PR when standing)
}

func (a *Actor) aabb() (Vec3, Vec3) {
	h, r := a.BodyH, a.BodyR
	if h <= 0 {
		h = PH
	}
	if r <= 0 {
		r = PR
	}
	return V3(a.Pos.X-r, a.Pos.Y-r, a.Pos.Z), V3(a.Pos.X+r, a.Pos.Y+r, a.Pos.Z+h)
}

// bodyH returns the actor's current height (PH if unset).
func (a *Actor) bodyH() float64 {
	if a.BodyH <= 0 {
		return PH
	}
	return a.BodyH
}

// bodyR returns the actor's current radius (PR if unset).
func (a *Actor) bodyR() float64 {
	if a.BodyR <= 0 {
		return PR
	}
	return a.BodyR
}

// EyePos returns the eye position of the actor.
func (a *Actor) EyePos() Vec3 { return a.eyePos() }

func (a *Actor) eyePos() Vec3 {
	e := EYE
	if a.BodyH > 0 && a.BodyH < PH {
		// eyes drop with the squashed body (a pancake still has eyes)
		e = a.BodyH * 0.72
	}
	return V3(a.Pos.X, a.Pos.Y, a.Pos.Z+e)
}

func overlapBox(pmin, pmax Vec3, b Box) bool {
	return pmin.X < b.Max.X && pmax.X > b.Min.X &&
		pmin.Y < b.Max.Y && pmax.Y > b.Min.Y &&
		pmin.Z < b.Max.Z && pmax.Z > b.Min.Z
}

// moveBody integrates velocity with axis-separated collision against world boxes.
// STEP_UP is the tallest ledge the actor can walk up without jumping.
const STEP_UP = 0.62

// canFit reports whether the actor's box at (x, y, z) is clear of solids.
func (a *Actor) canFit(w *World, x, y, z float64) bool {
	r, h := a.bodyR(), a.bodyH()
	mn := V3(x-r, y-r, z)
	mx := V3(x+r, y+r, z+h)
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		if overlapBox(mn, mx, *b) {
			return false
		}
	}
	return true
}

// tryStepUp lifts the actor onto a small ledge it walked into (stairs), if
// the ledge is within STEP_UP and there is headroom above it.
func (a *Actor) tryStepUp(w *World, nx, ny float64) bool {
	r, h := a.bodyR(), a.bodyH()
	mn := V3(nx-r, ny-r, a.Pos.Z)
	mx := V3(nx+r, ny+r, a.Pos.Z+h)
	best := -1e9
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		if !overlapBox(mn, mx, *b) {
			continue
		}
		if b.Max.Z > a.Pos.Z && b.Max.Z-a.Pos.Z <= STEP_UP && b.Max.Z > best {
			best = b.Max.Z
		}
	}
	if best < -1e8 {
		return false
	}
	if !a.canFit(w, nx, ny, best+0.002) {
		return false
	}
	a.Pos.X, a.Pos.Y, a.Pos.Z = nx, ny, best+0.002
	return true
}

func (a *Actor) moveBody(w *World, dt float64) {
	const eps = 0.001
	r := a.bodyR()
	// Move, then depenetrate each axis by the smallest push. Resolving by
	// minimal penetration (instead of snapping to the far face) means a
	// small brush against a wall never teleports you to the other side of a
	// huge box.
	// X
	wantX := a.Pos.X + a.Vel.X*dt
	a.Pos.X = wantX
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		mn, mx := a.aabb()
		if !overlapBox(mn, mx, *b) {
			continue
		}
		// walk up stairs / small ledges instead of getting blocked
		if a.Vel.X != 0 && a.OnGround && a.tryStepUp(w, wantX, a.Pos.Y) {
			continue
		}
		if a.Vel.X > 0 {
			a.Pos.X = b.Min.X - r - eps
			a.Vel.X = 0
		} else if a.Vel.X < 0 {
			a.Pos.X = b.Max.X + r + eps
			a.Vel.X = 0
		} else {
			// not moving on X: push out the nearest way
			if mx.X-b.Min.X < b.Max.X-mn.X {
				a.Pos.X = b.Min.X - r - eps
			} else {
				a.Pos.X = b.Max.X + r + eps
			}
		}
	}
	// Y
	wantY := a.Pos.Y + a.Vel.Y*dt
	a.Pos.Y = wantY
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		mn, mx := a.aabb()
		if !overlapBox(mn, mx, *b) {
			continue
		}
		if a.Vel.Y != 0 && a.OnGround && a.tryStepUp(w, a.Pos.X, wantY) {
			continue
		}
		if a.Vel.Y > 0 {
			a.Pos.Y = b.Min.Y - r - eps
			a.Vel.Y = 0
		} else if a.Vel.Y < 0 {
			a.Pos.Y = b.Max.Y + r + eps
			a.Vel.Y = 0
		} else {
			if mx.Y-b.Min.Y < b.Max.Y-mn.Y {
				a.Pos.Y = b.Min.Y - r - eps
			} else {
				a.Pos.Y = b.Max.Y + r + eps
			}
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
		if !overlapBox(mn, mx, *b) {
			continue
		}
		if a.Vel.Z <= 0 {
			// falling (or resting): land on top
			if mx.Z-b.Min.Z < 1.5 {
				a.LandSpeed = a.Vel.Z
				a.Pos.Z = b.Max.Z + eps
				a.OnGround = true
				a.Vel.Z = 0
				continue
			}
		}
		// head bump or deeply embedded: push out the nearest way
		down := mx.Z - b.Min.Z // push down to the box's bottom
		up := b.Max.Z - mn.Z   // push up to the box's top
		if up <= down {
			a.Pos.Z = b.Max.Z + eps
			a.OnGround = true
		} else {
			a.Pos.Z = b.Min.Z - a.bodyH() - eps
		}
		a.Vel.Z = 0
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

// clampHSpd scales the horizontal velocity down to at most max without
// changing its direction.
func clampHSpd(v *Vec3, max float64) {
	sp := math.Hypot(v.X, v.Y)
	if sp <= max || sp <= 0 {
		return
	}
	k := max / sp
	v.X *= k
	v.Y *= k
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

// ---- slide (crouch-dash) ----

const (
	SLIDE_TIME     = 0.62 // (legacy) unused now that sliding is hold-to-slide
	SLIDE_COOLDOWN = 0.85 // before you can slide again
	SLIDE_HEIGHT   = 0.58 // squashed body height (pancake with thickness)
	SLIDE_RADIUS   = 0.56 // wider while flattened
	SLIDE_FRICTION = 0.10 // fraction of normal ground friction while sliding
	SLIDE_BOOST    = 1.45 // speed multiplier applied at the start of a slide
	SLIDE_MIN_SPD  = 2.2  // below this, sliding gives no speed kick (still squashes)
	SLIDE_MAX_SPD  = 30.0 // hard ceiling on horizontal speed while sliding
	SLAM_SPEED     = 34.0 // downward speed of an air slam
	COYOTE_TIME    = 0.11 // jump grace after walking off a ledge
	JUMP_BUFFER    = 0.13 // a jump pressed this early before landing still fires
)

// startSlide begins a slide if the actor is on the ground and moving.
// startSlide begins a ground slide if the actor is on the ground and moving.
func (a *Actor) startSlide(dir Vec3) bool {
	if a.Sliding || !a.OnGround || a.Slamming || a.SlideCD > 0 {
		return false
	}
	sp := math.Hypot(a.Vel.X, a.Vel.Y)
	a.Sliding = true
	a.BodyH = SLIDE_HEIGHT
	a.BodyR = SLIDE_RADIUS
	a.SlideCD = SLIDE_COOLDOWN
	// a speed kick only if we are actually moving (pressing slide while
	// standing still just squashes you — no boost from nothing)
	if sp >= SLIDE_MIN_SPD {
		d := dir
		if d.Len() < 0.1 {
			d = V3(a.Vel.X/sp, a.Vel.Y/sp, 0)
		}
		d = d.Norm()
		boost := SLIDE_BOOST - 1
		if w := a.weightOf(); w > 0 {
			boost *= 1 - 0.85*w
		}
		a.Vel.X += d.X * sp * boost
		a.Vel.Y += d.Y * sp * boost
	}
	// hard ceiling: slide boosts never stack past SLIDE_MAX_SPD
	clampHSpd(&a.Vel, SLIDE_MAX_SPD)
	return true
}

// startSlam drives the actor down hard when slide is pressed in the air.
func (a *Actor) startSlam() bool {
	if a.OnGround || a.Slamming {
		return false
	}
	a.Slamming = true
	a.Vel.Z = -SLAM_SPEED
	return true
}

// canStand reports whether the actor fits standing up at its position.
func (a *Actor) canStand(w *World) bool {
	mn := V3(a.Pos.X-PR, a.Pos.Y-PR, a.Pos.Z)
	mx := V3(a.Pos.X+PR, a.Pos.Y+PR, a.Pos.Z+PH)
	for i := range w.Boxes {
		b := &w.Boxes[i]
		if b.NoClip {
			continue
		}
		if overlapBox(mn, mx, *b) {
			return false
		}
	}
	return true
}

// stopSlide restores the standing body (if there is room).
func (a *Actor) stopSlide(w *World) {
	if w != nil && !a.canStand(w) {
		a.SlideT = 0.05
		return
	}
	a.Sliding = false
	a.SlideT = 0
	a.BodyH = PH
	a.BodyR = PR
}

// weightOf is the mass class: 0 for a standard body, positive for a heavy
// class (slower dash / slide / air gain / wall run) and negative for a light
// one. Derived from the class speed multiplier so every mode agrees.
func (a *Actor) weightOf() float64 {
	sm := a.SpeedMult
	if sm <= 0 {
		sm = 1
	}
	w := 1 - sm
	if w > 0.45 {
		w = 0.45
	}
	if w < -0.45 {
		w = -0.45
	}
	return w
}

// stepActor applies movement input (wishDir in world XY, already normalised or zero).
func StepActor(a *Actor, w *World, wishDir Vec3, jumpHeld bool, dt float64) {
	a.WallRunJustStarted = false
	a.WallJumpedNow = false
	maxSpd := MAXSPD
	if a.SpeedMult > 0 {
		maxSpd = MAXSPD * a.SpeedMult
	}
	if a.SlowT > 0 {
		a.SlowT -= dt
		if a.SlowT < 0 {
			a.SlowT = 0
		}
	}
	if a.SlideCD > 0 {
		a.SlideCD -= dt
	}
	// jump buffering + coyote time: a jump pressed just before landing still
	// fires, and a jump pressed just after walking off a ledge still works
	if jumpHeld {
		a.JumpBuf = JUMP_BUFFER
	} else if a.JumpBuf > 0 {
		a.JumpBuf -= dt
	}
	if a.OnGround {
		a.Coyote = COYOTE_TIME
	} else if a.Coyote > 0 {
		a.Coyote -= dt
	}
	if a.OnGround {
		fdt := dt
		if a.Sliding {
			fdt = dt * SLIDE_FRICTION
		}
		friction(&a.Vel, fdt)
		if w := a.weightOf(); w > 0 {
			// a heavy body cannot carry hop speed across the ground: its
			// carried momentum is capped just above its own max speed
			clampHSpd(&a.Vel, maxSpd*(1+0.9*w))
		}
		accelerate(&a.Vel, wishDir, maxSpd, 10, dt)
		if a.Sliding {
			clampHSpd(&a.Vel, SLIDE_MAX_SPD)
		}
		// no jumping out of a slide: let go of slide first
		if a.JumpBuf > 0 && !a.Sliding {
			a.Vel.Z = JUMPVEL
			a.OnGround = false
			a.JumpBuf = 0
			a.Coyote = 0
		}
	} else {
		// Quake-style air acceleration: wish speed clamped to 30 for strafe gain.
		ws := maxSpd
		if ws > 30 {
			ws = 30
		}
		// heavy bodies gain less speed from air strafing, so bhop chains
		// do not erase the class penalty
		accelerate(&a.Vel, wishDir, ws, 1.1*(1-0.75*a.weightOf()), dt)
		// coyote jump: just walked off a ledge and pressed jump
		if a.Coyote > 0 && a.JumpBuf > 0 && a.Vel.Z <= 0.5 && !a.WallRun && !a.Sliding {
			a.Vel.Z = JUMPVEL
			a.Coyote = 0
			a.JumpBuf = 0
		}
	}
	// remember the horizontal speed before collision so a wall run can
	// preserve it (collision with the wall would otherwise eat it)
	a.PreMoveHSpd = math.Hypot(a.Vel.X, a.Vel.Y)
	// ---- wall running ----
	wallrunStep(w, a, wishDir, jumpHeld, maxSpd, dt)
	if a.WallRun {
		a.Vel.Z -= GRAV * WALLRUN_GRAVITY * dt
	} else {
		a.Vel.Z -= GRAV * dt
	}
	a.moveBody(w, dt)
	if a.WallRun {
		wallrunPostMove(w, a)
	}
	if a.OnGround {
		// touching the ground resets wall running
		a.WallJumped = false
		a.WallLeft = false
		a.WallRun = false
		a.WallRoll = 0
		a.WallNormal = Vec3{}
	}
	if a.Slamming && a.OnGround {
		// landed hard
		a.Slamming = false
		a.SlamLanded = true
	}
}

const (
	WALLRUN_REACH   = 1.15 // how far from the body centre we look for a wall
	WALLRUN_MINSPD  = 3.0  // horizontal speed needed to start/keep running
	WALLRUN_GRAVITY = 0.10 // fraction of gravity while wall running
	WALLRUN_ACCEL   = 20.0 // speed gained per second along the wall
	WALLRUN_MAXSPD  = 14.0 // cap along the wall
	WALLRUN_BOOST   = 1.25 // speed multiplier applied when you attach
	WALLRUN_HARDMAX = 26.0 // wall-run speed ceiling (dash speed): the boost never exceeds max(base, this)
	WALLRUN_JUMPUP  = 8.4  // upward velocity of a wall jump
	WALLRUN_JUMPOUT = 6.5  // push away from the wall on a wall jump
	// leaving a wall should feel like a launch: the faster you were running
	// along the wall, the higher the jump carries you
	WALLRUN_JUMPUP_SPD = 0.22 // extra upward velocity per unit of wall-run speed
	WALLRUN_JUMPUP_MAX = 2.2  // cap on that extra upward velocity
	WALLRUN_ROLL       = 1.35 // model roll (radians) so the legs touch the wall
	WALLRUN_GAP        = 0.06 // gap kept between the body and the wall
	WALLRUN_VZ_KEEP    = 0.15 // fraction of vertical speed kept on attach
	WALLRUN_VZ_MAX     = 1.2  // vertical speed cap while wall running
)

// wallProbe looks for a vertical wall around an actor. It probes 8 horizontal
// directions from chest height and returns the closest one.
func wallProbe(w *World, a *Actor) (n Vec3, dist float64, ok bool) {
	o := V3(a.Pos.X, a.Pos.Y, a.Pos.Z+1.05)
	best := 1e9
	for i := 0; i < 8; i++ {
		ang := float64(i) * math.Pi / 4
		d := V3(math.Cos(ang), math.Sin(ang), 0)
		t, hitN, hit := w.rayWorld(o, d, WALLRUN_REACH)
		if !hit || t <= 0.01 {
			continue
		}
		// must be a mostly vertical wall
		if math.Abs(hitN.Z) > 0.5 {
			continue
		}
		// normal must point back toward the actor
		if hitN.Dot(d) > -0.5 {
			hitN = hitN.Mul(-1)
		}
		if t < best {
			best = t
			n = hitN
			ok = true
		}
	}
	return n, best, ok
}

// wallrunStep drives wall running: attach when airborne next to a wall with
// enough speed, stick and accelerate along the wall, jump off with a boost.
func wallrunStep(w *World, a *Actor, wishDir Vec3, jumpHeld bool, maxSpd, dt float64) {
	if a.OnGround || a.Sliding {
		a.WallRun = false
		a.WallRoll = 0
		return
	}
	// ---- already running on a wall ----
	if a.WallRun {
		// the wall must still be there
		t, n, hit := w.rayWorld(V3(a.Pos.X, a.Pos.Y, a.Pos.Z+1.05), a.WallNormal.Mul(-1), WALLRUN_REACH)
		if !hit || t <= 0.01 {
			// ran off the edge of the wall without jumping: no wall-run until
			// we touch the ground again
			a.WallRun = false
			a.WallRoll = 0
			a.WallLeft = true
			return
		}
		a.WallNormal = n
		// wall jump (fresh press): out + along + up, boosted when facing the wall
		if a.JumpPress {
			vn := a.WallNormal
			// tangent in the direction we are moving
			hv := V3(a.Vel.X, a.Vel.Y, 0)
			tg := hv.Sub(vn.Mul(hv.Dot(vn)))
			sp := tg.Len()
			if sp < 0.01 {
				tg = V3(-vn.Y, vn.X, 0)
				sp = 1
			} else {
				tg = tg.Mul(1 / sp)
			}
			sp = clamp(sp, WALLRUN_MINSPD, WALLRUN_MAXSPD)
			out, up := WALLRUN_JUMPOUT, WALLRUN_JUMPUP
			// speed carry: a fast run along the wall launches you higher
			up += math.Min((sp-WALLRUN_MINSPD)*WALLRUN_JUMPUP_SPD, WALLRUN_JUMPUP_MAX)
			// look-at-wall boost (Banana Shooter style wall boost)
			facing := V3(math.Cos(a.Yaw), math.Sin(a.Yaw), 0)
			if facing.Dot(vn) < -0.5 {
				out *= 1.35
				up *= 1.12
				sp *= 1.15
			}
			a.Vel = vn.Mul(out).Add(tg.Mul(sp))
			a.Vel.Z = up
			a.WallRun = false
			a.WallRoll = 0
			a.WallJumped = true
			a.WallLeft = false
			a.LastWallNormal = vn
			a.WallJumpedNow = true
			a.OnGround = false
			return
		}
		// hold to the wall: no velocity into it, accelerate along the tangent
		vn := a.WallNormal
		if c := a.Vel.Dot(vn); c < 0 {
			a.Vel = a.Vel.Sub(vn.Mul(c))
		}
		hv := V3(a.Vel.X, a.Vel.Y, 0)
		sp := hv.Len()
		if sp < 0.05 {
			a.WallRun = false
			a.WallRoll = 0
			a.WallLeft = true
			return
		}
		tg := hv.Mul(1 / sp)
		// accelerate along the wall, but never past the cap and never slow
		// a faster-than-cap entry down. A heavy body tops out lower.
		wcap := WALLRUN_MAXSPD * (1 - 0.5*a.weightOf())
		if sp < wcap {
			ns := sp + WALLRUN_ACCEL*dt
			if ns > wcap {
				ns = wcap
			}
			a.Vel.X = tg.X * ns
			a.Vel.Y = tg.Y * ns
		}
		// being on the wall greatly slows vertical movement: no launching up
		a.Vel.Z = clamp(a.Vel.Z, -WALLRUN_VZ_MAX, WALLRUN_VZ_MAX)
		return
	}

	// ---- try to attach to a wall ----
	hv := V3(a.Vel.X, a.Vel.Y, 0)
	sp := hv.Len()
	if sp < WALLRUN_MINSPD {
		return
	}
	n, _, ok := wallProbe(w, a)
	if !ok {
		return
	}
	// fell off a wall without jumping: no wall-run until we land
	if a.WallLeft {
		return
	}
	// after a wall jump you cannot re-attach to the same wall until you land
	if a.WallJumped && a.LastWallNormal.Dot(n) > 0.5 {
		return
	}
	// direction along the wall: where the player is FACING, projected onto
	// the wall plane (fallbacks: wish direction, velocity, perpendicular)
	facing := V3(math.Cos(a.Yaw), math.Sin(a.Yaw), 0)
	tg := facing.Sub(n.Mul(facing.Dot(n)))
	tsp := tg.Len()
	if tsp < 0.1 && wishDir.Len() > 0.1 {
		tg = wishDir.Sub(n.Mul(wishDir.Dot(n)))
		tsp = tg.Len()
	}
	if tsp < 0.1 {
		tg = hv.Sub(n.Mul(hv.Dot(n)))
		tsp = tg.Len()
	}
	if tsp < 0.1 {
		tg = V3(-n.Y, n.X, 0) // straight at the wall: pick a side
		tsp = tg.Len()
	}
	tg = tg.Mul(1 / tsp)
	// the wall must actually run along the way we are going: if we have a
	// real tangential velocity and the chosen tangent points backwards (e.g.
	// we just ran off the end of a box and found its perpendicular face)
	// don't attach. A head-on approach has no tangential motion to check.
	if hvt := hv.Sub(n.Mul(hv.Dot(n))); hvt.Len() > 1.0 {
		if tg.Dot(hvt.Mul(1/hvt.Len())) < 0.15 {
			return
		}
	}
	// immediately multiply the horizontal speed along that direction
	base := a.PreMoveHSpd
	if hv.Len() > base {
		base = hv.Len()
	}
	// running into a wall has already had its into-wall component eaten by
	// collision, so the measured speed can be lower than a normal run:
	// never start a wall run slower than a full run speed
	if maxSpd > base {
		base = maxSpd
	}
	runSpd := base * WALLRUN_BOOST
	// the boost never pushes past the hard ceiling, and a speed already
	// above the ceiling (a dash) is kept as-is — never clamped down
	if hi := math.Max(base, WALLRUN_HARDMAX); runSpd > hi {
		runSpd = hi
	}
	if runSpd < WALLRUN_MINSPD {
		runSpd = WALLRUN_MINSPD
	}
	a.WallRun = true
	a.WallRunJustStarted = true
	a.WallNormal = n
	a.Vel.X = tg.X * runSpd
	a.Vel.Y = tg.Y * runSpd
	// vertical speed is greatly slowed: a jump at the wall does not launch you
	a.Vel.Z = clamp(a.Vel.Z*WALLRUN_VZ_KEEP, 0.2, WALLRUN_VZ_MAX)
	// roll the model so its legs point at the wall
	// n points from the wall toward us, so n·right > 0 means the wall is on
	// our left: roll negative so the legs point left (at the wall)
	right := V3(math.Sin(a.Yaw), -math.Cos(a.Yaw), 0)
	a.WallRoll = -WALLRUN_ROLL * clamp(n.Dot(right), -1, 1)
}

// wallrunPostMove keeps the actor glued to the wall after moving: it restores
// the gap and removes any velocity that ended up pointing into the wall (so
// collision never kills the along-wall speed).
func wallrunPostMove(w *World, a *Actor) {
	vn := a.WallNormal
	t, _, hit := w.rayWorld(V3(a.Pos.X, a.Pos.Y, a.Pos.Z+1.05), vn.Mul(-1), WALLRUN_REACH)
	if !hit || t <= 0.01 {
		return
	}
	// desired distance from the wall = body radius + gap
	want := a.bodyR() + WALLRUN_GAP
	if t < want {
		// push out of the wall
		a.Pos = a.Pos.Add(vn.Mul(want - t))
	}
	if c := a.Vel.Dot(vn); c < 0 {
		a.Vel = a.Vel.Sub(vn.Mul(c))
	}
}

// ReleaseSlide ends a slide (called when the slide key is released).
func (a *Actor) ReleaseSlide(w *World) {
	if a.Sliding {
		a.stopSlide(w)
	}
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
