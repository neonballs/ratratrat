# ratratrat

A low-poly Quake-like arena shooter in Go. Native binaries for Linux and Windows.

## Run
    ./ratratrat            # Linux
    ratratrat.exe          # Windows

## Controls
- WASD move, mouse look (click the window to capture, ESC releases)
- SPACE jump (hold to bunnyhop)
- SHIFT dash (forward, in the direction you're facing)
- LEFT CLICK fire weapon
- RIGHT CLICK jump orb — lobs a ball that detonates on impact and
  launches you away from it (no damage, stronger when close)
- 1 / 2 / 3 switch weapon
- R restart, M menu

## Weapons
- 1 INSTAGIB — hitscan one-shot kill, 2s cooldown
- 2 SHOTGUN — 8 pellets
- 3 MACHINEGUN — fast hitscan

## Modes
- 1 DEATHMATCH (arena map)
- 2 CAPTURE THE FLAG (ctf map)
- 3 WAVES (waves map)

## Build
    go build -o ratratrat .
    GOOS=windows GOARCH=amd64 go build -o ratratrat.exe .

## Audio
All sound is synthesised at runtime (no asset files): instagib zap,
shotgun boom, machinegun click, orb launch/impact, dash, jump, land,
hurt, death, flag pickup, wave horn. Distance-attenuated for other rats.

## Rendering
Software 3D rasterizer into a 480x270 framebuffer, scaled to 1280x720.
Palette-quantized procedural textures, depth buffer, distance fog.
