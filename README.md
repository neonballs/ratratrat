# ratratrat

A low-poly Quake-like arena shooter in Go. Native binaries for Linux and Windows.

## Layout

    .                    shared simulation library (package ratratrat)
    cmd/ratratrat        GUI client (offline play + UDP multiplayer)
    cmd/ratserver        headless UDP server with terminal console

## Build

    make            # ./ratratrat and ./ratserver (Linux)
    make windows    # ratratrat.exe and ratserver.exe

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

Menu: keys 1-3 start offline games (deathmatch / ctf / waves).
Key 4 (or the CONNECT button) joins a server.
N edits your name, A edits the server address, T cycles your team.

## Controls

- WASD move, mouse look (click the window to capture, ESC releases)
- SPACE jump (hold to bunnyhop)
- SHIFT dash (forward, in the direction you're facing)
- LEFT CLICK fire weapon
- RIGHT CLICK jump orb — lobs a ball that detonates on impact and
  launches you away from it (no damage, stronger when close)
- 1 / 2 / 3 switch weapon
- R restart (offline) / leave (online), M menu

## Weapons

- 1 INSTAGIB — hitscan one-shot kill, 2s cooldown
- 2 SHOTGUN — 8 pellets
- 3 MACHINEGUN — fast hitscan

## Modes

- 1 DEATHMATCH (arena map)
- 2 CAPTURE THE FLAG (ctf map)
- 3 WAVES (waves map)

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

Software 3D rasterizer into a 480x270 framebuffer, scaled to 1280x720.
Palette-quantized procedural textures, depth buffer, distance fog.
