# RATRATRAT — FIELD MANUAL

**A technical and tactical guide to the arena shooter.**

*Scope:* this document explains what the game is, what its systems actually do
(numerically, where numbers exist), and how to win in each mode. It is written
to be read twice: once end to end, once as a reference while playing.

---

## Part I — The Basics

### 1. What the game is

RATRATRAT is a low-poly, high-mobility arena first-person shooter. It descends
in spirit from the Quake lineage: fast base movement, air control that rewards
jumping, a small projectile/beam weapon set, and a small number of tight maps
where positioning matters more than raw aim.

The simulation is deterministic and tick-based. Every actor — human or bot —
consumes the same `Input` struct each tick (`Yaw, Pitch, WishX, WishY, Jump,
Dash, Fire, Orb, Weapon, Grenade, Flashlight, Zoom, Use, Drop`), which means
anything a bot can do, you can do, and vice versa. There are no hidden bot-only
abilities.

Five modes are available: **Deathmatch**, **Team Deathmatch**, **Capture the
Flag**, **Waves**, and **Bomb Defuse**. Every mode supports a `ClassMode`
modifier which replaces the standard loadout with a class with fixed weapon,
health and speed. Bomb Defuse always runs on classes.

### 2. Controls (defaults)

| Action | Key |
|---|---|
| Forward / Back / Left / Right | `W` / `S` / `A` / `D` |
| Jump | `Space` |
| Dash | `Shift` |
| Slide / wall slide | `C` (hold) |
| Grenade | `G` |
| Jump orb | `F` |
| Flashlight | `T` |
| Use (plant / defuse) | `E` |
| Drop (flag / bomb) | `Q` |

All bindings are remappable in Settings → Controls.

### 3. The body

Every actor is a capsule-ish box of radius **0.42 m** and height **1.85 m**,
with eyes at **1.60 m**. Gravity is **22 m/s²**, jump velocity **7.2 m/s**, and
base maximum ground speed **7.4 m/s**. Those constants are shared by everyone
except where a class modifies speed.

Health regenerates: after **3.0 seconds** without taking damage, health climbs
at **22 HP/s** until full. This has a large strategic consequence and is
referenced repeatedly below — **a wound is not permanent, so a retreat is a
purchase, not a loss**.

Two modifiers alter health:

- **Armour** (the Defuse BREACHER / SENTINEL class): incoming damage × **0.80**.
- **Class multipliers**: `MaxHealth = 100 × Health`, where the class table sets
  `Health` between 0.70 and 2.20.

### 4. Movement — the actual mechanics

Movement is the single largest skill expression in the game. The systems, in
order of importance:

#### 4.1 Ground acceleration and friction

On the ground you accelerate toward your wish direction at a fixed rate up to
`maxSpd × SpeedMult`, and friction bleeds speed whenever you are not pressing a
direction. Standing still is the fastest way to lose all momentum.

#### 4.2 Air strafing / bunny hopping

In the air, acceleration is applied along your wish direction but **only up to
the speed cap, projected onto that direction**. This is the classic Quake air
accelerate: turning your view while holding a strafe key converts a little
velocity into a new heading, so a chain of jumps with well-timed strafes
accumulates speed above the ground maximum.

Practical form:

1. Jump.
2. Hold a strafe key and slowly turn the mouse in the same direction.
3. Land, jump again immediately on the landing tick.
4. Repeat.

The key failure mode is holding a direction that is *opposite* the one you are
moving in — air accelerate will fight you. Strafe *into* the turn, not across it.

#### 4.3 Dash

`Shift` applies an instant forward impulse of **19 m/s** along your facing
direction, with a small upward component, and puts the dash on a **0.75 s**
cooldown. Dash is not available while sliding. It is an *escape and a gap
closer*, not a substitute for movement: used offensively it closes 19 m/s worth
of distance in one tick, which is usually a surprise and sometimes a suicide.

#### 4.4 Slide

`C` is **hold-to-slide** — there is no fixed duration. While on the ground and
moving faster than **2.2 m/s**:

- squashes the body to **0.58 m** tall and **0.56 m** radius — you fit under
  low geometry and present a smaller, wider target;
- multiplies current speed by **1.45** (a speed *kick*, not a cap);
- drops friction to **10%** of normal, so you keep the speed;
- hard ceiling of **30 m/s** horizontal while sliding;
- has a **0.85 s** cooldown before you can slide again.

Slide is a speed *generator* when entered at high speed (i.e. out of a bhop
chain) and a speed *saver* when entered off a jump. Sliding down a staircase or
off a ledge is the standard way to convert height into horizontal speed.

#### 4.5 Wall running and wall jumping

Touching a wall in the air while moving along it engages a wall run: the actor
accelerates along the wall's tangent and gravity drops to **10%**.

| Wall-run value | Setting |
|---|---|
| Wall reach (how far it looks) | 1.15 m |
| Minimum horizontal speed | 3.0 m/s |
| Gravity | 10% of normal |
| Acceleration along the wall | 20 m/s² |
| Speed cap along the wall | 14 m/s |
| Attach speed multiplier | ×1.25 |
| Absolute ceiling (dash speed) | 26 m/s |
| Vertical speed cap while running | 1.2 m/s |
| Wall jump up / out | 8.4 m/s up, 6.5 m/s away |
| Extra up per unit of run speed | +0.22, capped at +2.2 |

Jumping off the wall converts the run into a wall jump, with a bonus when your
facing is angled into the wall. Wall running is the fastest way across open
rooms that have vertical surfaces on both sides — and the reason the tunnels and
arches are not just cover but *routes*.

#### 4.6 Wall slide (the wall hang)

**Hold `C` while against a wall in the air.** This is the mechanic that makes
vertical maps playable, and it is the one most worth learning.

- Gravity drops to **5%** of normal and downward speed is capped at
  **0.30 m/s** — you sink, slowly, like you are being lowered.
- Horizontal speed is **shed at 70 m/s²** along a tangent that is *locked at
  the moment you attach*. The slide can never turn around and accelerate you
  backwards along the wall.
- When the horizontal speed reaches zero **you do not fall off**. You hang
  there, drifting down at 0.30 m/s, free to look around, aim and shoot. That is
  the sniper perch: a wall, a slow descent, and a full field of view.
- It ends only when you **let go of `C`**, **jump off** (a normal wall jump),
  **push away from the wall** (wish direction into the wall), or **land**.
  Walking away from the wall gives a small nudge off (0.7 m/s) and no boost.
- Leaving the wall mid-slide sets `WallLeft`, so you cannot instantly re-stick
  or grab a free wall-run boost on the way down.
- A wall slide never triggers a slam. Slam only happens when you are genuinely
  falling fast, not when you were riding a wall.

The intended use: run or jump at a wall, hold `C`, let the horizontal bleed off,
and you have a stable firing position a few metres off the ground with a
straight-down escape. On the large maps it is how you reach high ground that
used to be unreachable — and how you get out of it again.

#### 4.7 Slam

Falling from height and landing can trigger a slam: a ground impact that
damages and knocks back nearby actors, entered at **34 m/s** downward. It is a
commitment — the recovery is a real cost. A wall slide is the *opposite* of a
slam: it converts a lethal fall into a controlled descent.

#### 4.8 Jump orb

With the orb ability enabled, `F` fires a slow orb (42 m/s, 4 s lifetime,
0.55 s cooldown). On impact it pushes every actor within **11 m** away from the
impact point with a strength falling off linearly to a minimum of 2 m/s, and it
lifts them slightly. It does not discriminate by team. Uses: clearing a corner
without exposing yourself, breaking a sniper's perch (including someone hanging
on a wall slide), knocking an enemy out of a slide, or self-propelling.

### 5. The weapon set

Numbers are from the weapon table; damage is per pellet unless noted.

| Weapon | Cooldown | Damage | Pellets | Kind | Notes |
|---|---|---|---|---|---|
| KNIFE | 0.42 s | 101 | 1 | melee | kills a 100 HP body in one hit |
| INSTAGIB (rail) | 2.0 s | 1000 | 1 | hitscan | one shot, one kill; streak-banked free shots (below) |
| SHOTGUN | 0.85 s | 9 | 8 | spread | 72 max at point-blank |
| MACHINEGUN | 0.085 s | 9 | 1 | hitscan | sustained, ~106 DPS, spread 0.035 |
| DOUBLE BARREL | 1.85 s | 11 | 10 | burst of 2 | 110 max per blast, 0.16 s between shots |
| ROCKET LAUNCHER | 0.90 s | 90 | 1 | projectile, 26 m/s | 6 m radius, self-damage |
| BOW | 1.00 s | 85 | 1 | projectile, 55 m/s | silent, travel time |
| ASSAULT RIFLE | 0.11 s | 8 | 1 | hitscan | ~73 DPS, tighter than MGUN |
| THROWING KNIVES | 0.22 s | 35 | 1 | projectile, 45 m/s | three-hit kill, no reload |
| STICKY GRENADE | 0.80 s | 100 | 1 | projectile, 22 m/s | 6 m radius, sticks |
| MOLOTOV | 0.90 s | 18 | 1 | projectile | 3.5 m fire area, area denial |
| GATLING | 0.045 s | 7 | 1 | hitscan | spinning, scattered, enormous sustained output |

**Instagib streak bank.** The rail is not just one shot per two seconds.
Consecutive hits bank free shots:

- hits 1–4 each bank one free shot (`RAIL_MAX_STREAK = 4`), and a banked shot
  fires with only a **0.10 s** delay instead of the 2.0 s cooldown;
- the HUD shows a **diamond-pip arc** and an `×N` counter for the bank;
- a miss resets the streak while there are still pips;
- at **max streak (4)** the state goes **golden**: misses consume the bank
  *without* resetting it, hits refresh it, and golden only ends when the bank
  reaches zero — then a fresh combo starts.

So a good rail player does not trade shots. They land four, and then they have
four fast shots to spend on a run.

**Standard loadout** (no class mode): knife, rail, shotgun, machine gun.

**Weapon selection rule of thumb** — this is the range envelope, and it is the
same envelope the bots use:

| Envelope | Weapons | Fight at |
|---|---|---|
| Point-blank | knife, double barrel | 0–8 m |
| Close | shotgun | 4–9 m |
| Mid | AR, MGUN, rocket, molotov, sticky, gatling | 12–18 m |
| Long | rail, bow | 22–34 m |

Fighting outside your envelope is the most common way to lose a duel you could
have avoided. A shotgun at 30 m does 9 damage per pellet at best; an AR at 6 m
does the same as an AR at 30 m.

### 6. Grenades

Three kinds, thrown on `G` with a **0.35 s** anti-spam delay:

| Grenade | Radius | Effect |
|---|---|---|
| FRAG | 6 m | explosive damage |
| FLASH | 24 m | blinds for up to 3.2 s, scaled by how much of the flash you saw (0.35–1.0) |
| SMOKE | 6.5 m | 9 s smoke volume that blocks line of sight |

Smoke is a **raycast textured sphere**, not a flat sprite: from outside it is a
dark grey membrane with a soft rim; from inside it is a full-screen translucent
grey haze with grain, so you can still just make out the room and your own gun.
Mechanically it blocks *line of sight for bots as well as players* — the bot
perception code calls `smokeBlocks`. A smoke grenade is therefore a genuine
tactical tool: it breaks the bot's ability to see you, not just your ability to
see them.

Being flash-blinded puts a **`FLASHED ×N`** counter next to your crosshair and
plays a tick sound. `N` is how many flashes you are currently under.

### 7. Bots, and what they actually know

Bots are not aimbots with omniscience. Their perception is explicit:

- **Sight**: range, a facing cone, and a line-of-sight raycast that smoke can
  block. A bot that is flash-blinded cannot identify anything beyond 4 m.
- **Reaction time**: a fresh target costs a reaction delay before the bot fires.
- **Alertness**: after losing sight, a bot remembers the last position for a
  few seconds.
- **Cover and threat inference** (all modes): being damaged records *who* shot
  them and *where that actor was standing*, even through walls. A bot that is
  shot turns to face that angle, looks for a nearby spot that breaks the
  shooter's line of sight, runs to it, holds for about 1.6 s, then peeks back
  out — with a ~2.2 s cooldown before it will duck again, so a pinned bot still
  shoots, plants or pushes.
- **Team intel**: a bot taking damage publishes the shooter's position to its
  whole team for 8 s. One bot being shot means the squad knows. Rounds clear it.
- **Range discipline**: a bot will not stand and trade at a distance beyond
  ~1.35× the effective range of its own weapon. It will break contact and use
  cover instead.
- **Difficulty** (`EASY` / `NORMAL` / `HARD`) changes think interval, reaction
  time, turn speed, strafe frequency, orb probability and so on.

The practical reading: **you can out-think bots with information.** If they
cannot see you they only know what they last saw, what hit them, and what their
team reported. Break line of sight, change angle, and their model of the world
is stale.

### 8. Maps

Maps are built from axis-aligned boxes. Every map in every mode is
automatically dressed with additional structures at build time:

- **2–3 tunnels** — roofed passages with two open mouths, placed where there
  is clear floor and a clear approach at both ends;
- **4 arches** — a gateway: two piers and a lintel over a walk-through gap,
  which splits a lane without closing it.

Placement is deterministic (seeded from the map name), collision-checked, and
kept clear of spawns, bases and bomb sites. These are the *intended* cover: an
arch gives you a two-sided lane to peek from, and a tunnel gives you a route
that a shooter at the mouth has to come into.

Defuse maps also contain bomb sites (A, B, and in some maps C), **full-height
roof staircases with watch decks**, and raised blocks. Stairs are excluded from
the bot nav grid — bots path around them rather than up them, which is a real
advantage for a human who can wall-slide onto a deck.

| Mode | Maps |
|---|---|
| Deathmatch | `pit`, `towers`, `crossroads` |
| Team Deathmatch | `tdm_arena`, `tdm_bridge`, `tdm_yard` |
| Capture the Flag | `ctf`, `ctf_double`, `ctf_tunnels`, `ctf_bases` |
| Waves | `waves`, `waves_court`, `waves_pillars`, `waves_bunker` |
| Bomb Defuse | `defuse_street`, `defuse_market`, `defuse_docks`, `defuse_avenue` |

---

## Part II — Universal Strategy

These principles apply in every mode. Read this section once; it is the
foundation for the per-mode sections.

### 9. The four habits

**1. Never stop moving in the open.** Friction is your enemy; a stationary
target is the easiest target. If you must stop, stop behind geometry — or on a
wall, which is the one place you can stop that nobody expects.

**2. Fight inside your weapon's envelope.** Before you take a fight, ask what
range it is at and whether your gun works there. If it does not: use cover,
close the distance along cover, or leave.

**3. Treat health as a resource, not a score.** Regeneration starts 3 s after
the last hit and runs at 22 HP/s. A player at 30 HP who breaks contact for four
seconds is back to ~100. Chasing a wounded enemy into the open is usually worse
than letting them go and resetting.

**4. Own the angle.** Whoever sees the other first, from a position the other
did not expect, wins most duels. Every movement decision should be about
changing or protecting the angle.

### 10. Movement economy

The speed hierarchy, in order of how much it gives you:

1. **Bhop chain** (air strafe + jump timing) — no ceiling, the primary skill.
2. **Slide out of a chain** — ×1.45 kick, keeps the speed, lowers your profile.
3. **Wall run** — fast along any long wall, and a wall jump is a free height
   change.
4. **Dash** — a burst of 19 m/s with a 0.75 s cooldown; best used to *enter* a
   fight or *leave* one, not to travel.
5. **Walking** — 7.4 m/s, the baseline.

Two specific habits that pay for themselves:

- **Jump before you turn a corner.** You carry speed through the turn and
  present a moving target at head height rather than a body at chest height.
- **Slide into a room, not through the door.** A slide puts your head at 0.58 m
  for the moment the enemy is aiming at where a head usually is.

And the one that is not about speed at all: **the wall slide is a firing
position.** If you can see a wall, you can be three metres up it, hanging,
aiming, and hard to hit, with the option to drop straight down or wall-jump out.

### 11. Class weight

If the mode has classes, speed is not the only difference. A class's weight is
derived from its speed multiplier and it bites into *every* movement
accelerator, so a heavy class cannot use mobility tech to erase its penalty:

- dash impulse is reduced and dash cooldown lengthened;
- air-strafe acceleration is cut, so bhop chains gain less speed;
- carried ground momentum is capped just above the class's own maximum;
- slide boost is reduced;
- wall-run top speed is reduced.

Measured with identical run/dash/hop input over four seconds: a heavy class
travels roughly **half** the distance of a normal one, and a light class nearly
**double**. This is a hard constraint — plan routes accordingly. A HEAVY or
BREACHER should not be the one contesting a far objective; a SCOUT or RUNNER
should not be the one holding a long lane.

### 12. Cover discipline

The cover system is the game telling you what it values. The rules it encodes:

- **Being shot tells you where the shooter is** (for bots — and for you, if you
  are paying attention to the damage direction). Use that.
- **Break line of sight, then re-peek from a different spot.** Cover you return
  to identically is not cover, it is a pattern.
- **A tunnel is a trap for the person entering it.** If you are outside the
  mouth, do not walk in — throw a grenade, use the orb, or wait. If you are
  inside, you have the advantage on anyone who follows you in.
- **An arch is a two-sided lane.** It gives you a left and a right peek; use
  both.
- **Up is cover too.** A wall slide puts you above the sightline everyone else
  is checking. If a lane has a wall, the lane has a second storey.

### 13. Grenade and orb doctrine

- **Smoke** is for breaking sightlines — yours from them, and (importantly)
  theirs from you. Bots cannot see through it.
- **Flash** blinds bots scaled by how much of the flash they saw; throw it at a
  corner *before* you turn it, not after.
- **Frag** clears a tunnel mouth, a bomb site, or a doorway you do not want to
  walk through.
- **Orb** is a shove, not a grenade. Use it to knock someone out of position
  (a sniper off a perch, a wall-hanger off their wall, a defender off the bomb)
  and to give yourself a vertical boost.

### 14. Reading the HUD and the nametags

Nametags show a class name in class mode. If a class's weapon ever disagrees
with the gun actually in hand, the tag shows the real weapon — a bot will never
be labelled SNIPER while holding a machine gun. Use the tag to predict
behaviour: a SNIPER will be in a long lane, a BREACHER will be pushing you, a
RUNNER will be flanking at speed.

---

## Part III — Mode by Mode

### 15. Deathmatch (DM)

**Rules.** Free-for-all. First to the frag limit (default **15**) wins. Everyone
is an enemy. Respawns are automatic.

**What is different.** No team, no objective, no shared information. Every
actor on the map is a threat and the map is a closed system — the fight comes
to you if you let it.

**Strategy.**

1. **Pick a territory and hold it, but not the same corner.** DM rewards
   controlling a *circuit*: a loop through a section of the map that gives you
   sightlines, cover, and a retreat. Rotate the loop; do not sit.
2. **Let them come to you.** In DM the fastest way to die is to run into the
   middle of a fight you did not start. Find a choke (an arch, a tunnel mouth)
   and fight the person who has to come through it.
3. **Use the tunnels as reset points.** When you are hurt, drop into a tunnel,
   wait out the 3 s regen, and come out the other mouth. Nobody knows which
   mouth you will use.
4. **Weapon choice by range.** If you are carrying a shotgun, you are a close-
   quarters player — move through cover, not across open floor. If you have the
   rail, you are a long-lane player — hold sightlines and do not push into
   rooms.
5. **Respect the rail cooldown — unless the bank is full.** 2.0 s is an
   eternity, and a missed shot with an empty bank is a two-second window to
   close or cross. A rail player sitting on four pips is a different animal:
   assume they can fire again in a tenth of a second.
6. **Do not chase wounded targets into the open.** They regenerate; you do not
   get a refund for the risk.
7. **On `crossroads` and the bigger maps, get off the floor.** The wall slide
   turns any wall into a perch. Hang, look, shoot, drop.

**Class mode in DM.** All twelve classes are available: RUNNER, HEAVY, SNIPER,
ROCKETEER, ARCHER, ASSAULT, KNIFER, DEMO, PYRO, GUNNER, JUGGERNAUT. The weight
rule (§11) applies. A JUGGERNAUT (speed 0.55, 220 HP, gatling) is the slowest
thing in the game — it cannot run from a rail, so it has to pre-hold a corner
and spin up on whoever comes around it. A KNIFER (speed 1.30) is a bhop class;
a HEAVY (speed 0.75, 180 HP) is a wall that walks.

---

### 16. Team Deathmatch (TDM)

**Rules.** Two teams, shared frag limit. Team frags win the match. Friendly fire
is off — `friendlyFire` returns false for teammates in team modes.

**What is different.** Team intel now matters. Your bots share contacts: when
one of them is shot, the whole team learns roughly where the shooter is for 8
seconds. That is a live map advantage, and it means **your team's damage is
information you can act on**.

**Strategy.**

1. **Fight as a pair, not as a crowd.** Two players at different angles on the
   same target beat four players stacked behind one corner. The bots will
   converge on intel — use that: when a contact is reported, move to a *second*
   angle rather than the obvious one.
2. **Anchor and rotate.** One player holds a lane (ideally a long one with a
   rail or MGUN); the rest rotate. An anchor who dies is replaced, not avenged.
3. **Cover the retreat.** The regen rule applies to enemies too — a wounded
   enemy who gets behind cover will come back. If you are going to push a hurt
   enemy, do it with a teammate covering the escape route, or do not.
4. **Tunnels are contested objectives.** In TDM a tunnel is a free flank for
   your team and a blind spot for the enemy's. Control both mouths and you
   control the middle of the map without standing in it.
5. **Watch your team's health, not just yours.** The Support class heals nearby
   teammates; if you have one, stay near them. If you are one, stay near the
   front.

**Class mode in TDM.** Class teams are unrestricted (`Team: -1`) in the general
class set, so any composition is possible. A balanced team wants: one long-lane
weapon (SNIPER or ARCHER), two mid-range (ASSAULT, HEAVY), one close (RUNNER,
GUNNER, KNIFER), and one area-denial (ROCKETEER, DEMO, PYRO).

**Maps.** `tdm_arena`, `tdm_bridge`, `tdm_yard`.

---

### 17. Capture the Flag (CTF)

**Rules.** Two teams, a red and a blue base. Each team's flag sits at its base.
You capture by carrying the **enemy** flag to your own base — specifically to
within **1.0 m** of your own flag (`CaptureRadius`). First team to the capture
limit wins (default **5**). Carrying a flag is dropped on death (`dropFlag`).

**What is different.** The objective is *movement*, and the map is a relay
between two points. Speed classes and bhop chains are directly worth points
here. The tunnels and arches added to every map are the flanking routes between
bases.

**Strategy.**

1. **The flag runner is a speed build.** If classes are on, a SCOUT/RUNNER-type
   is the runner: 1.25–1.35 speed, and the whole point is to not fight. Do not
   make the slow class the runner — a HEAVY at 0.75 speed with halved bhop gain
   will not cross the map before the other team rotates.
2. **Run the tunnel, not the lane.** The direct lane between bases is where
   everyone looks. A tunnel route is longer in distance and shorter in risk.
3. **Escort, do not escort with your body.** The escort's job is to be
   *visible* at the mouth of the lane so the enemy looks at them while the
   runner comes through the tunnel. A second body next to the runner is just a
   second target.
4. **Defence is a delay, not a wall.** One defender in a long lane with a rail
   or MGUN does more than three defenders chasing a runner. If the flag is
   taken, do not chase — cut the route at the tunnel mouth.
5. **When you carry, do not shoot.** Every shot slows your turn and announces
   your line. Run, slide, wall-run, and let teammates clear the path.
6. **Recover your own flag first.** A team that has dropped its flag cannot
   score until it is returned; a defender who picks it up resets the enemy's
   progress. Returning your flag is worth as much as a capture in most
   situations.

**Maps.** `ctf`, `ctf_double`, `ctf_tunnels`, `ctf_bases`. `ctf_tunnels` is
the pure route-control map; `ctf_bases` is the one where defence matters most.

---

### 18. Waves (survival)

**Rules.** You and your team (bots can be on your side) against escalating
waves of hostile bots. Wave `n` spawns `2 + 2n` enemies (capped, with a reset
for very high waves). Clearing a wave gives a short pause, then the next one
begins. There is no frag limit — the only loss condition is your side being
wiped.

**What is different.** The enemy is a *mass*, not an individual. Every bot in
the wave knows where the fight is, and there are more of them each wave. The
resources that matter are space, chokes, and area damage.

**Strategy.**

1. **Pick a choke and make the wave come through it.** Tunnels and arches are
   the whole game here. Standing in the open against 10 bots is arithmetic; a
   tunnel mouth is a queue.
2. **Area weapons are king.** Rocket, molotov, frag and sticky each hit many
   bots at once. A molotov on a tunnel mouth is a wall of fire; a frag into an
   arch is a guaranteed multi-hit.
3. **Kill the closest first, always.** Waves do not retreat. Damage spreads out
   from where you are standing, so the enemy that is 3 m away decides whether
   you live, not the one at 30 m.
4. **Move after every exchange.** The wave respawns; a position you have used
   is now a known position. Rotate between two or three defensive spots.
5. **Do not get surrounded.** If you can hear enemies on two sides, you have
   already lost the position — pick the thinner side and break through it
   before the ring closes.
6. **Use the regen window.** Between waves you get free regeneration. Do not
   start the next wave at half health; wait the 3 s.
7. **Save grenades for the wave, not the straggler.** A single bot left at the
   end of a wave is knife/rail work.
8. **The wall hang is a panic button.** When the ring closes, go up a wall —
   bots do not follow you up a slide, and from a hang you can pick the nearest
   one off at your leisure.

**Maps.** `waves`, `waves_court`, `waves_pillars`, `waves_bunker` — all small,
all built around a central defensive position. Learn where the tunnels sit
relative to the centre; that is your fallback line.

---

### 19. Bomb Defuse

This is the most structured mode and the one where tactics dominate.

#### 19.1 Rules, exactly

- **Teams.** Attackers (team 0, usually spawning at RedBase) and defenders
  (team 1, at BluBase).
- **Classes are mandatory.** Each side picks from **five** roles:
  SCOUT, SNIPER, SUPPORT, BREACHER, JUGGERNAUT (attackers) /
  SCOUT, SNIPER, SUPPORT, SENTINEL, BASTION (defenders). JUGGERNAUT and BASTION
  are unarmoured but very slow and carry the gatling (210 HP, 0.55× speed).
- **Freeze time:** 3.0 s at round start. Nobody moves.
- **Round time:** 100 s to plant. If the bomb is not planted by then, the
  round is lost by the attackers.
- **Plant:** hold `E` inside a bomb site (radius **5.0 m**) for **3.0 s**.
  The SUPPORT class plants **1.6× faster**.
- **Fuse:** 35.0 s from plant to detonation. Once planted, the round is a race.
- **Defuse:** hold `E` on the bomb for **5.0 s**. The defender SUPPORT class
  defuses **1.6× faster**.
- **Explosion:** 16 m radius, 260 damage at the centre. Being near a planted
  bomb when it detonates is fatal regardless of class.
- **Death is final for the round.** There is no respawn timer. A dead player
  spectates a living teammate (the one closest to the bomb); clicking cycles
  the spectate target.
- **Round win conditions:** attackers win by detonation, by eliminating all
  defenders, or by the defenders failing to defuse in time. Defenders win by
  defusing, by eliminating all attackers, or by the timer expiring with no
  plant.
- **Match:** a series of rounds. A team frag limit can also end the match
  (`DefFragLim`, default **20**, adjustable on the setup screen).

#### 19.2 The classes, as they actually are

| Class | Side | Weapon | Health × | Speed × | Preferred range | Ability |
|---|---|---|---|---|---|---|
| SCOUT | both | ASSAULT RIFLE | 0.70 | 1.35 | 14 | — (glass rusher / fast rotator) |
| SNIPER | both | INSTAGIB | 0.80 | 0.92 | 30 | SPOT — calls out targets out to 90 m |
| SUPPORT | both | MACHINEGUN | 1.05 | 0.95 | 16 | PLANT / DEFUSE 1.6× faster; heals teammates 7 HP/s inside 7 m |
| BREACHER | ATK | SHOTGUN | 1.45 | 0.80 | 7 | ARMOUR — takes 20% less damage |
| SENTINEL | DEF | DOUBLE BARREL | 1.45 | 0.80 | 8 | ARMOUR — takes 20% less damage |
| JUGGERNAUT | ATK | GATLING | 2.10 | 0.55 | 10 | — (unarmoured, enormous health, spinning gatling) |
| BASTION | DEF | GATLING | 2.10 | 0.55 | 10 | — (unarmoured, enormous health, spinning gatling) |

The spread is deliberately wide: a SCOUT has 70 HP and moves 35% faster; a
BREACHER has 145 HP, moves 20% slower, and shrugs off a fifth of every hit; a
JUGGERNAUT has 210 HP, moves at just over half speed, and is unarmoured — its
health is its armour, and it cannot run from anything. **Nobody is average.**
And per §11, the slow classes cannot bhop or dash their way out of being slow.

#### 19.3 Attacker strategy

1. **The bomb carrier is the clock.** The carrier should not be the first
   person through a door. Send the SCOUT or BREACHER first, let them take the
   contact, and bring the carrier in behind the trade.
2. **Pick a site before you commit, not on arrival.** The two or three sites on
   a map are usually different distances and different lanes. Decide from the
   spawn: fast site = SCOUT rush, slow site = SUPPORT + BREACHER walk-in.
3. **Plant with your back to cover, not your face.** Plant inside the site but
   behind whatever geometry the site has. 3.0 s of holding `E` is a long time to
   be a stationary target.
4. **After the plant, play the clock, not the fight.** 35 s is the resource.
   Defenders must come to you. Set up crossfire on the two approaches to the
   bomb, and let them walk in.
5. **Do not all stand on the bomb.** One on the bomb, the rest on the
   approaches. A rocket into a cluster of four is a lost round.
6. **The SUPPORT's heal is a position, not a spell.** Stay near the SUPPORT.
   The bots know this too — the SUPPORT heals nearby teammates.
7. **If the plant is denied, reset and rotate.** Do not feed the same site
   three times. A failed push that costs two attackers is a lost round; a
   retreat that costs nothing is a free second attempt.
8. **The watch decks are yours.** The roof staircases on the defuse maps are
   excluded from the bot nav grid. A human who takes a deck — on foot or by
   wall slide — has a sightline the bots do not path to contest.

#### 19.4 Defender strategy

1. **Anchor first, rotate second.** Each site wants one anchor. The SCOUT
   rotates; the SNIPER holds the long lane. A defender who leaves their site to
   chase a contact has opened it.
2. **Do not peek the same angle twice.** Attackers infer your position from
   damage and share it with their team. After one exchange from a spot, move.
3. **Retake is a coordinated push.** If the bomb is planted, you have 35 s. Go
   in from two angles with the SENTINEL or BASTION first — 145 HP and 20%
   damage reduction, or 210 HP and a gatling, is what they are for. Do not
   trickle in one at a time; a 1v1 on the bomb is a coin flip you do not need
   to take.
4. **Defuse from the safe side.** 5.0 s on `E` is longer than the plant. Kill
   the attackers first, or have a teammate cover you while you defuse. The
   SUPPORT defuses faster — let them do it if they are alive.
5. **If the timer is running out, the bomb is the only thing that matters.**
   With 10 s left on the fuse and two attackers alive, you cannot kill both and
   defuse. Pick one: kill the defuser's threat, or defuse. Do not do half of
   each.
6. **Watch the clock at 100 s.** An attacker team that has not planted with
   15 s left is desperate. Desperate attackers make mistakes — hold your angle
   and let them.

#### 19.5 Bot behaviour in Defuse

Bots in defuse are deliberately conservative. They:

- hold corners rather than charging;
- respect engagement range and back off to their class's preferred distance;
- break for cover when shot, using the shared team intel;
- with the bomb, prioritize planting unless nearly dead — the round matters
  more than the duel.

The practical consequence for you: **the bots will not win the round for you by
running at the enemy.** If you are the human on an attacker team, you are the
one who has to break the stalemate.

---

## Part IV — Reference Tables

### 20. Class roster (general class mode)

| Class | Weapon | Health × | Speed × | Preferred range |
|---|---|---|---|---|
| RUNNER | SHOTGUN | 0.75 | 1.25 | 9 |
| HEAVY | MACHINEGUN | 1.80 | 0.75 | 18 |
| SNIPER | INSTAGIB | 0.90 | 1.00 | 30 |
| ROCKETEER | ROCKET LAUNCHER | 1.00 | 1.00 | 18 |
| ARCHER | BOW | 0.85 | 1.15 | 22 |
| ASSAULT | ASSAULT RIFLE | 1.25 | 1.00 | 16 |
| KNIFER | THROWING KNIVES | 0.80 | 1.30 | 12 |
| DEMO | STICKY GRENADE | 1.10 | 1.00 | 15 |
| PYRO | MOLOTOV | 1.10 | 1.10 | 14 |
| GUNNER | DOUBLE BARREL | 0.95 | 1.10 | 8 |
| JUGGERNAUT | GATLING | 2.20 | 0.55 | 10 |

### 21. Constants worth memorising

| Quantity | Value |
|---|---|
| Body radius / height / eye | 0.42 / 1.85 / 1.60 m |
| Gravity / jump velocity | 22 m/s² / 7.2 m/s |
| Base max ground speed | 7.4 m/s |
| Dash impulse / cooldown | 19 m/s / 0.75 s |
| Slide boost / min speed / cooldown | ×1.45 / 2.2 m/s / 0.85 s |
| Slide body height / radius | 0.58 m / 0.56 m |
| Slide speed ceiling | 30 m/s |
| Wall-run reach / min speed | 1.15 m / 3.0 m/s |
| Wall-run gravity / cap | 10% / 14 m/s |
| Wall jump up / out | 8.4 / 6.5 m/s |
| Wall-slide gravity / fall cap | 5% / 0.30 m/s |
| Wall-slide horizontal decel | 70 m/s² |
| Slam entry speed | 34 m/s |
| Health regen delay / rate | 3.0 s / 22 HP/s |
| Grenade throw delay | 0.35 s |
| Orb cooldown / radius | 0.55 s / 11 m |
| Flash radius / max blind | 24 m / 3.2 s |
| Smoke radius / lifetime | 6.5 m / 9 s |
| Instagib max streak / free-shot delay | 4 / 0.10 s |
| Defuse freeze / round / fuse | 3.0 / 100 / 35 s |
| Plant / defuse time | 3.0 / 5.0 s (SUPPORT ×1.6 faster) |
| Bomb site radius | 5.0 m |
| Bomb blast radius / damage | 16 m / 260 |
| Support heal range / rate | 7 m / 7 HP/s |
| Sniper spot range | 90 m |
| CTF capture radius | 1.0 m |
| Default frag limit | 15 (CTF captures: 5, Defuse match: 20) |

### 22. A ten-point checklist

1. Am I moving? (If not, why not — and is there a wall to hang on?)
2. Is this fight inside my weapon's envelope?
3. Do I know where the shooter is, or am I guessing?
4. Is there a wall between me and the thing that is killing me?
5. What is my escape route, and is it currently open?
6. Am I standing where I stood last time?
7. Do I have grenades, and is this the moment for one?
8. Is my health going up or down right now?
9. In a team mode: does my team know what I know?
10. In an objective mode: is the clock on my side or theirs?

---

*End of manual. For controls, settings, HUD layout and multiplayer setup, see
`GUIDE.md`.*
