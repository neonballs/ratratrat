# RATRATRAT — How to Play

A complete guide to the low-poly rat arena shooter: controls, movement tech, weapons,
grenades, modes, maps, bots, the HUD, settings, and multiplayer.

---

## 1. Getting Started

### Running the game

```
cd ~/.src/ratratrat
./ratratrat          # Linux
ratratrat.exe        # Windows
```

You land on the main menu. Pick a mode:

| Key | Mode | What it is |
|-----|------|-----------|
| **1** | Deathmatch | Free-for-all on the big arena |
| **2** | Capture the Flag | Red vs blue, 5 caps to win |
| **3** | Waves | Survive endless waves of rats |
| **6** | Team Deathmatch | Red vs blue, first to the frag limit |
| **4** | Multiplayer | Connect to a server (see §10) |
| **5** | Settings | See §9 |

After picking 1/2/3/6 you get a **single-player setup screen**: map (choose from 4 maps
per mode), bot count, bot difficulty, frag limit, flashlight mode, darkness, fog,
class mode, health regen, and your team (in CTF/TDM). **ENTER** starts, **ESC** goes back.

### First game tips

- Click the window to capture the mouse. **ESC** releases it (offline: opens the pause menu).
- You start with the **knife** (slot 1). Press **2** for the instagib, **3** shotgun,
  **4** machine gun.
- Move fast, stay off the ground, and use the grenade key (**G**) liberally.

---

## 2. Controls

| Action | Default key | Notes |
|--------|-------------|-------|
| Move | **W A S D** | Relative to where you look |
| Look | **Mouse** | Sensitivity adjustable in Settings |
| Jump | **SPACE** | Hold to bunnyhop |
| Dash | **SHIFT** | Forward burst along your facing |
| Slide | **C** (hold) | Squashes you; press in mid-air to slam |
| Fire | **LMB** | Current weapon |
| Zoom | **RMB** (hold) | Lowers FOV while held |
| Jump orb | **F** | Launches you away from the impact |
| Grenade | **G** | Throw; press again for C4 detonate |
| Weapons | **1 2 3 4** | Your loadout slots |
| Flashlight | **T** | Only works in flashlight mode |
| Pause | **ESC** | Offline only |
| Restart | **R** | Offline: restart match; online: leave |
| Menu | **M** | Back to the main menu |
| Settings | **5** | Works in-game too (pauses offline) |

Every key is rebindable: **Settings → CONTROLS**.

---

## 3. Movement — the heart of the game

### Bunnyhopping

Hold **SPACE** and you jump again the instant you land. Landing does not slow you
down, so you keep (and build) speed. Turn the mouse while holding a strafe key in
the air to keep accelerating — that's **air strafing**, powered by Quake's rule that
air acceleration uses a low wish-speed cap.

### Dash (SHIFT)

A flat burst of 19 u/s along your facing, plus a small upward pop. 0.75 s cooldown.
Dashing into a wall while running alongside it keeps your speed — you don't get
clamped down.

### Slide (hold C)

While held on the ground you slide:

- Body squashes to a **pancake**: 0.58 tall, 0.56 wide — a shorter, wider hitbox.
- Ground friction drops to **10%**, with a **1.45× speed kick** on entry.
- The camera lowers with the body.
- Let go and you stand straight back up. **No cooldown** — re-slide instantly.
- Sliding from a standstill still squashes you; only the speed kick needs movement.
- You **cannot jump or dash while sliding** — release first.
- If there's no headroom you stay squashed until there is.

### Air slam

Press **C** while airborne: you're driven straight down at 34 u/s. Landing gives a
hard screen shake, a thud, and a burst of sparks.

### Wall running

- Jump at (or along) a wall while moving at 3 u/s or more and you **attach** to it.
- Your speed is kept and **boosted ×1.25**, redirected along the wall toward where
  you're facing. A faster entry (a dash) is never reduced; the boost caps at 26 u/s.
- Gravity drops to 10% and you accelerate along the wall up to 14 u/s.
- The rat model **rolls 77°** so its legs touch the wall, and your view leans with it.
- Vertical speed is heavily damped: a jump into a wall doesn't launch you up.
- **Wall jump**: press jump while on the wall to kick off — away from the wall, up,
  keeping your along-wall speed. Look *at* the wall when you jump for a stronger boost.
- After a wall jump you cannot re-attach to the **same** wall until you land (you can
  chain onto a different wall).
- If you fall off a wall without jumping, you **cannot wall-run again until you touch
  the ground**.
- You can only attach to a wall whose tangent roughly matches your travel direction.

### Jump orb (F)

Throws a cyan orb that detonates on impact and **launches every actor away from the
blast point** — no damage. The closer you are, the stronger the push. It also lights
the world as it flies. Classic use: aim at the floor ahead and jump-orb yourself across
the map, or fire it at a wall to bounce an enemy away.

---

## 4. Weapons

Standard loadout: **1 KNIFE · 2 INSTAGIB · 3 SHOTGUN · 4 MACHINEGUN**.

| Slot | Weapon | Damage | Notes |
|------|--------|--------|-------|
| 1 | **Knife** | 101 | Melee, 3.8-unit reach, swings a small cone. One-shots a 100 hp rat. |
| 2 | **Instagib** | 1000 | Hitscan one-shot kill, 2.0 s cooldown. |
| 3 | **Shotgun** | 8 × 9 | 8 pellets, 0.85 s cooldown. |
| 4 | **Machine gun** | 9 | 0.085 s between shots, small spread. |

Class-mode and extra weapons:

| Weapon | Damage | Notes |
|--------|--------|-------|
| Double barrel | 10 × 11 | Two shots 0.16 s apart, then 1.85 s to recuperate. |
| Rocket launcher | 90 splash | Radius 6, explodes on impact. |
| Bow | 85 | Fast arrow (55 u/s). |
| Assault rifle | 8 | 0.11 s cooldown, tight spread. |
| Throwing knives | 35 | Projectiles, 0.22 s cooldown. |
| Sticky grenade | 100 | Sticks, 1.5 s fuse, radius 6. |
| Molotov | 5/tick | Leaves a burning patch: radius 4, 4 s. |

### The instagib streak

Consecutive instagib **hits bank free shots**:

- 1st hit → your next shot is free
- that free hit → 2 free shots
- then 3, then **4 (the maximum)**

Any **miss** below the maximum resets everything.

At 4 (the **golden state**): misses no longer reset it — they just consume a banked
shot. A hit refreshes the bank back to 4. The golden state ends only when the bank
reaches **0**, after which a fresh combo starts from 1 again.

Free shots fire in **0.10 s** instead of the 2 s cooldown. Respawn clears the streak.

**Indicator**: with the instagib equipped, an arc of **four diamond pips** sits above
the crosshair — cyan = banked shot available, grey = empty, pulsing **gold** = golden
state — with a small `xN` counter below the crosshair.

---

## 5. Grenades

You carry **3 charges** of **one chosen grenade type** (Settings → GAME → GRENADE).

- Each throw uses one charge.
- A charge regenerates every **7 seconds** (one at a time, capped at 3).
- **Dying refills you to 3.**
- A short 0.35 s delay sits between throws.
- The HUD shows three ammo pips and a recharge bar.

| Type | Behaviour |
|------|-----------|
| **FRAG** | Bounces, 2.1 s fuse, radius 10, 175 damage. |
| **STICKY** | Sticks to whatever it hits, 1.5 s fuse, radius 8.5, 150 damage. |
| **MOLOTOV** | Smashes and leaves a burning patch: radius 4, 4 s, 5 dmg/tick. |
| **C4** | Sticks and waits — **no fuse**. Press the grenade key again to detonate (radius 12, 230 damage). **While armed you cannot fire or switch weapons**; the HUD blinks `C4 ARMED [key] DETONATE`. Dying drops it. |
| **FLASH** | Pure area effect: blinds every actor within **24 units** for up to 3.2 s (scaled by distance). Walls do not shield anyone. Blinded bots can only see targets within 4 units; you get a white screen flash and "FLASHED!". A `FLASHED xN` counter shows how many enemies your flash caught. |
| **SMOKE** | Explodes **on impact** into a single 6.5-unit sphere lasting 9 s. From outside it is a dark grey membrane (opaque, soft rim); from inside it is a dark translucent haze you can just see the room through. One-way sight: you can see out, nobody can see in. |

### Suicide

Killing yourself (your own grenade or rocket) **subtracts 1 from your frags** and
scores for no team.

---

## 6. Game Modes

### Deathmatch (key 1, map: arena)
Free-for-all. First player to the frag limit (default 15) wins. Any map works.

### Capture the Flag (key 2, map: ctf)
Red vs blue, 5 captures to win.
- Run the **enemy flag** into your own base — you must **literally touch your own
  flag** (within 1 unit).
- **Your own flag must be at home** to score.
- Touch your own **dropped flag** to send it home — you can do that even while
  carrying the enemy flag.
- Each team spawns on its own side of the map.

### Waves (key 3, map: waves)
Survive endless waves of rats. Wave *n* spawns **2 + 2n** rats (max 14). Killed rats
are gone for good; when the wave is cleared a 3 s countdown starts the next one.

### Team Deathmatch (key 6, map: tdm)
Red vs blue on the compact TDM arena. Kills score for your team, friendly fire is
off, first team to the frag limit wins. Each team spawns on its own side.

### Class mode (modifier)
Turn on **CLASS MODE** in the single-player setup (or `classmode on` on the server).
You pick a class at the start and again whenever you die, and you get the **knife plus
one class weapon** with stat modifiers:

| Class | Weapon | HP | Speed |
|-------|--------|----|-------|
| RUNNER | Shotgun | 75 | 1.25× |
| HEAVY | Machine gun | 180 | 0.75× |
| SNIPER | Instagib | 90 | 1.0× |
| ROCKETEER | Rocket launcher | 100 | 1.0× |
| ARCHER | Bow | 85 | 1.15× |
| ASSAULT | Assault rifle | 125 | 1.0× |
| KNIFER | Throwing knives | 80 | 1.30× |
| DEMO | Sticky grenade | 110 | 1.0× |
| PYRO | Molotov | 110 | 1.10× |
| GUNNER | Double barrel | 95 | 1.10× |

Bots pick a class every spawn and fight at a distance suited to it.

### Other modifiers
- **Health regen** — after 3 s without damage, health climbs 22 hp/s to your max.
  Turning it off: setup screen **HEALTH REGEN OFF**, or `regen off` on the server.
- **Flashlight mode** — everyone starts with a torch lit; **T** toggles it. A lit
  torch makes you far easier to spot (bots see you ~1.7× further, and other players
  see a faint glow at your position).
- **Darkness / fog** — 0–100% sliders. Both cut how far you can see; when the scene
  is dark the fog turns near-black instead of bright. Bots' sight range shrinks with
  fog and darkness.
- **Nametags** — on by default; toggle in Settings → FX or on the server.

---

## 7. Maps

16 maps, 4 per mode:

- **Deathmatch** — arena (200×200), pit, towers, crossroads
- **CTF** — ctf (240×120), ctf_double, ctf_tunnels, ctf_bases
- **Waves** — waves (160×160), waves_court, waves_pillars, waves_bunker
- **TDM** — tdm (120×76, the compact one), tdm_arena, tdm_bridge, tdm_yard

Pick a map in the single-player setup screen (**MAP** row, `<` `>` to cycle — saved
per mode), or on the server with `map <name>`.

All maps have walkable stairs (you walk up steps up to 0.62 units without jumping),
a ceiling cage so you cannot fly out, and baked occlusion lighting with contact
shadows.

---

## 8. Bots

Bots are rats with humanlike reflexes and weaknesses.

- **Reaction time** — 0.90 s easy, 0.48 s normal, 0.26 s hard (±20% random). Paid
  whenever a target first comes into view or is re-acquired after losing sight.
- **Aim** — scatter grows with **target speed** (a sprinting rat is ~1.7× harder to
  hit), **distance**, the bot's **own movement**, and **stress**: nearby enemies, low
  health, recent hits, orbs flying by.
- **Retreat** — badly hurt or outnumbered bots run away for 1.4–3.2 s, weaving and
  only firing back occasionally. Harder bots are braver.
- **Movement** — bots jump, dash, slide, **wall-run and wall-jump**, throw orbs,
  plant and **detonate C4**, and **back away from an armed C4**, a grenade about to
  blow, or a fire.
- **Sight** — limited by fog and darkness, blocked by smoke, and cut short by flash
  blindness.

Difficulty (EASY / NORMAL / HARD) changes sight range, turn speed, reaction, aim
scatter, firing cone, and how often bots dash/jump/throw.

---

## 9. HUD and Feedback

- **Top-left** — mode, score, your team (CTF/TDM), flag states (HOME / TAKEN /
  DROPPED / YOU HAVE IT) and a hint line.
- **Top-right** — scoreboard (sorted by frags).
- **Bottom-left** — health + bar.
- **Bottom-centre** — weapon name, cooldown bar, weapon slots (1–4), class name.
- **Bottom-right** — DASH, ORB and grenade abilities with bars/ammo pips, or
  `C4 ARMED`.
- **Centre** — the crosshair (fully customisable), roman-numeral **hit counter**
  (I, II, III …), `FLASHED xN`, and the instagib streak pips.
- **Kill confirm** — crosshair flares red and expands, "KILL" / DOUBLE KILL / TRIPLE
  KILL / QUAD KILL / RAMPAGE, a ping, and offline a 50 ms hitstop.
- **Kill streaks** — top-centre "STREAK n"; banners at 3 KILLING SPREE, 5 RAMPAGE,
  7 UNSTOPPABLE, 10 GODLIKE, 15 LEGENDARY, 20 RAT GOD. Dying resets it.
- **Hit markers** — every hit you land (guns, melee, grenades) ticks and counts
  toward the roman-numeral combo.

---

## 10. Settings

Press **5** for the settings screen: four tabs (**GAME, VIDEO, FX, CONTROLS**), a
scrollable list (mouse wheel or arrow keys) with a scrollbar, and a RESET DEFAULTS
button (click twice to confirm).

**GAME** — FOV (60–130°), mouse sensitivity, zoom FOV / zoom speed / zoom sensitivity
/ move FOV, grenade type, crosshair (style, size, gap, thickness, colour, expand on
fire), collar colour.

**VIDEO** — internal resolution (480×270 / 640×360 / 854×480 / 1280×720 / 1920×1080;
**native = window size, 1:1 pixels**), window size (1280×720 or 1920×1080), textures
(sharp / blurry), FPS counter, pixel filter (crisp / smooth), post-processing CPU or
GPU, anti-aliasing (off / low / high), sharpness, brightness, contrast, saturation,
bloom, vignette, scanlines, screen shake, fisheye, render threads.

**FX** — name tags on/off, enemy death burst colour and strength.

**CONTROLS** — rebind every action.

Everything is stored in `settings.json`. Missing, corrupt or out-of-range values fall
back to defaults. Your single-player preset (map, bots, difficulty, team, flashlight,
darkness, fog, class mode, regen) is remembered per mode.

---

## 11. Multiplayer

### Start a server

```
./ratserver                       # uses ratserver.cfg (or configs/default.cfg)
./ratserver -config myconfig      # configs/myconfig.cfg
./ratserver -port 28000
```

Config keys (`ratserver.cfg`):

```
port = 27656
mode = dm            # dm | ctf | waves | tdm
map = arena          # a map name, "random", or empty for the mode default
bots = 7
difficulty = normal  # easy | normal | hard
fraglimit = 15
tickrate = 60
snaprate = 20
hostname = ratratrat server
flashlight = off
darkness = 0.00
fog = 0.00
nametags = on
classmode = off
regen = on
grenade = any        # any | frag | sticky | molotov | c4 | flash | smoke
loadout = standard   # e.g. 0,1,2,3 (weapon ids)
redbots = 3
bluebots = 2
```

Named configs live in `configs/<name>.cfg`. `map random` picks a fresh map for the
mode on every round restart.

### Server console

`help`, `status`, `players`, `mode <dm|ctf|waves|tdm>`, `map <name|random|default>`,
`maps [mode]`, `bots add <n> [easy|normal|hard]`, `bots del <n>`, `bots clear`,
`bots diff <d>`, `bots list`, `team <id> <red|blue|auto>`, `kick <id>`,
`fraglimit <n>`, `say <text>`, `nametags on|off`, `regen on|off`, `classmode on|off`,
`flashlight on|off`, `darkness 0..1`, `fog 0..1`, `grenade <type>`,
`loadout <ids|standard|show>`, `teambots <red> <blue>`, `config`, `savecfg`, `quit`.

### Join a server

Run `./ratratrat`, then on the main menu press **4** (or click CONNECT). Use **N** to
edit your name, **A** to edit the server address (default `127.0.0.1:27656`), **T** to
cycle your team (AUTO / RED / BLUE).

The server simulates at 60 Hz and broadcasts snapshots at 20 Hz. You predict your own
movement locally and remote rats are interpolated between snapshots. If the server
goes quiet for 1.5 s the client rejoins automatically; if you time out your slot is
held for 60 s so you can reconnect with the same name and score.

---

## 12. Performance and Troubleshooting

- **`-fpslog`** prints actual FPS/TPS once a second.
- **`-bench`** measures render cost per frame.
- **`-shot <mode> <path>`** renders one headless frame to a PNG.
- If the game crashes, check that the window size and resolution match (a mismatch
  with the GPU post-processing shader used to panic — fixed, but keep `native`
  resolution set to your window size).
- Too slow? Lower the internal resolution (VIDEO → RESOLUTION), turn post-processing
  to GPU (default), or lower AA / bloom / sharpness.
- The client saves to `./settings.json` if present, otherwise
  `~/.config/ratratrat/settings.json`.

---

## 13. Quick Reference Card

| | |
|---|---|
| **Move fast** | Hold SPACE, air-strafe with A/D + mouse |
| **Gap closer** | SHIFT dash → wall-run → wall-jump |
| **Get height** | F jump orb at the floor ahead |
| **Slide under** | Hold C; press C in the air to slam |
| **Instagib** | 2 → hit → free shot → chain to 4 (golden) |
| **C4** | G throw → G detonate (weapons locked while armed) |
| **Flash** | G throw → blinds everyone within 24 units |
| **Smoke** | G throw → 6.5-unit sphere, 9 s, see out not in |
| **Score a flag** | Touch your own flag while carrying theirs, own flag home |
| **Survive waves** | Kill every rat; 3 s countdown to the next wave |
