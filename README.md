# ratratrat

A low-poly Quake-like arena shooter in Go. Native binaries for Linux and Windows.

## Layout

    .                    shared simulation library (package ratratrat)
    cmd/ratratrat        GUI client (offline play + UDP multiplayer)
    cmd/ratserver        headless UDP server with terminal console

## Build

    make            # ./ratratrat and ./ratserver (Linux)
    make windows    # ratratrat.exe and ratserver.exe

Builds use GOAMD64=v3 (AVX2) and -trimpath -ldflags="-s -w".
The software renderer is multi-threaded: geometry is rasterized by a worker
pool split into horizontal screen bands (one goroutine per core, up to 16),
and post-processing runs on the same pool. `./ratratrat -bench` prints the
per-frame render cost.

## Running a server

    ./ratserver                       # uses ratserver.cfg next to you
    ./ratserver -config my.cfg
    ./ratserver -port 28000

Server config (ratserver.cfg):

    port = 27656
    mode = dm            # dm | ctf | waves
    bots = 7
    difficulty = normal  # easy | normal | hard
    fraglimit = 15
    tickrate = 60
    snaprate = 20
    hostname = ratratrat server

### Server console

    help
    status
    players
    mode <dm|ctf|waves>
    bots add <n> [easy|normal|hard]
    bots del <n>
    bots clear
    bots diff <easy|normal|hard>
    bots list
    team <id> <red|blue|auto>
    kick <id>
    fraglimit <n>
    say <text>
    config
    savecfg
    quit

## Playing

    ./ratratrat

Menu: keys 1-3 open a single-player setup screen (bot count, bot
difficulty, frag limit) and then start the match.
Key 4 (or the CONNECT button) joins a server.
N edits your name, A edits the server address, T cycles your team.

## Settings

Press `S` in the main menu for the settings screen (three tabs):

- **GAME** — field of view (60-130°), mouse sensitivity, zoom FOV, zoom
  speed (transition), zoom sensitivity, move FOV (widens with speed),
  collar colour (RGB)
- **FX** — name tags on/off, enemy death burst on/off, its colour (RGB)
  and strength (the burst is also a light source)
- **VIDEO** — internal resolution (480x270 / 640x360 / 854x480 / 1280x720),
  brightness, contrast, saturation, bloom, vignette, scanlines
- **CONTROLS** — rebind forward / back / left / right / jump / dash / grenade

Everything is stored in `settings.json`. The client reads `./settings.json` if
present, otherwise `~/.config/ratratrat/settings.json`, and saves changes there.

Loading is field-by-field and forgiving: a missing field, a field of the wrong
type, an out-of-range value, an unknown control binding, a bad preset or a
corrupt file each fall back to that field's default (not the whole file), and
the repaired settings are written back immediately.

## Skins

Every rat has a body colour (skin) and a collar band (drawn in its exact
colour, not palette-quantised, and wide enough to read at range).
- CTF: skin is the team colour (red / blue).
- WAVES: rats are red, humans are green.
- DEATHMATCH: skin is the bot's own colour.
The collar is always the player's chosen collar colour, in every mode.

## Single-player presets

The single-player setup screen remembers your last choices for each mode
(bot count, difficulty, frag limit, team, flashlight, darkness, fog) and
restores them the next time you open that mode. They live in `settings.json`
under `presets`.

## Server configs

Named configs live in `configs/<name>.cfg` next to the server.

    ./ratserver                 # uses configs/default.cfg (or ratserver.cfg)
    ./ratserver -config ctf-night
    ./ratserver -config ./my.cfg

Console: `configs` lists them, `config load <name>` switches to one,
`config save <name>` writes the current settings to it, `config new <name>`
creates one from defaults, `config del <name>` removes one.

## Modifiers

Single-player setup (keys 1-3) has modifier rows: **flashlight mode**
(on/off), **darkness** (0-100%) and **fog** (0-100%). The server has the
same three as config keys and console commands:

    flashlight on|off     darkness 0..1     fog 0..1

Darkness and fog combine: the stronger of the two sets how far you can see,
and when the scene is dark the fog colour fades to near-black so distant
walls go dark instead of bright. You always give off a faint personal light
(VIDEO tab slider), so nearby geometry stays readable.

The flashlight is a soft glow centred on the crosshair (not a hard cone).
In flashlight mode everyone starts with it lit; `F` toggles your own torch
at any time (rebindable in Controls). Bots use theirs tactically: on while
idle or engaging, off while stalking a lost target. A lit torch makes you
far easier to spot — bots see you ~1.7x further — and other players see a
faint glow at your position.

## Controls

- WASD move, mouse look (click the window to capture, ESC releases)
- SPACE jump (hold to bunnyhop)
- SHIFT dash (forward, in the direction you're facing)
- LEFT CLICK fire weapon
- RIGHT CLICK zoom — hold to zoom in (see the Zoom settings)
- F jump orb — lobs a ball that detonates on impact and launches you away
  from it (no damage, stronger when close)
- C slide — squashes you into a pancake: low ground friction, a speed kick,
  a shorter/wider hitbox and a lower camera for ~0.6s (0.85s cooldown)
- T flashlight toggle (only while flashlight mode is on)
- G frag grenade — bounces off walls/floors, explodes after ~2s,
  damage falls off with distance and the blast knocks actors away
- 1 / 2 / 3 switch weapon
- R restart (offline) / leave (online), M menu
- 5 opens settings at any time (pauses offline play while open)
- ESC in offline play opens the pause menu (resume / settings / restart / quit)

## Weapons

Standard loadout (no modifier): **1 KNIFE**, **2 INSTAGIB**, **3 SHOTGUN**,
**4 MACHINEGUN**.

Class mode gives you the **KNIFE** plus one class weapon. Extra weapons:
DOUBLE BARREL, ROCKET LAUNCHER, BOW, ASSAULT RIFLE, THROWING KNIVES,
STICKY GRENADE, MOLOTOV.

## Class mode

A modifier (setup screen / server `classmode on`). You pick a class at the
start of a game; the picker reopens when you die (you respawn with the new
class). To change class mid-game press **C** (offline this pauses; online
the game keeps running and the class takes effect on your next respawn), or
use **CHANGE CLASS** in the pause menu. Each class
is a main weapon plus stat modifiers:

| class | weapon | hp | speed |
|---|---|---|---|
| RUNNER | shotgun | 75 | 1.25x |
| HEAVY | machinegun | 180 | 0.75x |
| SNIPER | instagib | 90 | 1.0x |
| ROCKETEER | rocket launcher | 100 | 1.0x |
| ARCHER | bow | 85 | 1.15x |
| ASSAULT | assault rifle | 125 | 1.0x |
| KNIFER | throwing knives | 80 | 1.30x |
| DEMO | sticky grenade | 110 | 1.0x |
| PYRO | molotov | 110 | 1.10x |
| GUNNER | double barrel | 95 | 1.10x |

The double barrel fires two shots in a fast burst (0.16s apart) then needs
1.85s to recuperate.

In class mode you spawn *after* picking a class: joining a server or a
round restart puts you in the class picker instead of spawning you, and
picking again on every death is how you change class (there is no
mid-game class key).

Bots pick a class on every spawn and fight at a distance suited to it.

## Modes

- 1 DEATHMATCH (arena map)
- 2 CAPTURE THE FLAG (ctf map)
- 3 WAVES (waves map)

## Multiplayer extras

- Name tags float above every other player's head (hidden behind walls,
  fade with distance; class mode appends the class name). They can be
  turned off client-side (FX tab, `nametags` in settings.json) or
  server-side (`nametags = off` in the config, `nametags off` in the
  console). Both must allow them; on by default.
- Leaving a game (menu, quit) sends a `leave` packet, so the player drops
  off the scoreboard immediately.
- Timeouts hold the player's slot: after 5s of silence the actor is removed
  but the client record (id, frags, deaths, collar) is kept for 60s. The
  next input or join packet reattaches the same actor with the same score.
  The client re-joins automatically if the server goes quiet for 1.5s.
- The collar colour is sent with every input packet, so changing it in the
  settings menu updates it live for everyone.
- Each player's collar colour is sent on join and shown to everyone.

## Networking

UDP, JSON messages. The server simulates at 60 Hz and broadcasts a full
snapshot at 20 Hz. Clients send one input message per tick (yaw, pitch,
wish direction, buttons, weapon) and predict their own movement locally,
softly correcting toward the server position. Remote actors are
interpolated between the last two snapshots.

## Audio

All sound is synthesised at runtime (no asset files): instagib zap,
shotgun boom, machinegun click, orb launch/impact, dash, jump, land,
hurt, death, flag pickup, wave horn. Distance-attenuated for other rats.

## Rendering

Software 3D rasterizer into a variable-resolution framebuffer (480x270 up to
1280x720), scaled to the window. Palette-quantized 32x32 procedural textures,
depth buffer, distance fog.

Lighting is baked per map: every face is sampled on a ~4-unit grid for
ambient + sun shadowing + hemisphere occlusion (contact shadows in corners
and where walls meet the floor). The light is interpolated per-pixel across
each triangle, so surfaces get smooth gradients; low light levels are tinted
slightly cool so shadows read as mood.
