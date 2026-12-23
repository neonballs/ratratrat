package main

import (
	"image/color"
	"math"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	rr "ratratrat"
)

// netClassPick is the class chosen in class mode online (-1 = none chosen).
var netClassPick = -1

var (
	modeMenu     = true
	gameInst     *Game
	netClient    *NetClient
	netMode      = false
	mouseInit    = false
	lastMX       = 0
	lastMY       = 0
	menuAddr     = "127.0.0.1:27656"
	menuName     = "PLAYER"
	menuTeam     = -1 // -1 auto, 0 red, 1 blue
	menuEdit     = 0  // 0 none, 1 name, 2 address
	menuStatus   = ""
	menuStatusT  = 0.0
	connectTries = 0
	paused       = false
)

func menuSetStatus(s string) {
	menuStatus = s
	menuStatusT = 4.0
}

type App struct{}

func startSoloWith(cfg rr.Config) {
	paused = false
	if netClient != nil {
		netClient.Close()
		netClient = nil
	}
	gameInst = rr.NewSoloGame(cfg, rng)
	viewShake = 0
	hitstop = 0
	killFlash = 0
	hitCombo = 0
	hitComboT = 0
	flashHits = 0
	flashHitsT = 0
	streak = 0
	streakMsg = ""
	streakMsgT = 0
	landDip = 0
	camZInit = false
	camRoll = 0
	classPickArmed = true
	netClassPick = -1
	curFOV = settings.FOV
	zoomAmount = 0
	moveFovCur = 0
	if gameInst.Player != nil {
		gameInst.Player.Collar = [3]byte{byte(settings.Collar[0]), byte(settings.Collar[1]), byte(settings.Collar[2])}
	}
	netMode = false
	modeMenu = false
	setupOpen = false
	// defuse opens the class picker at the start of every round instead
	// (the round is held frozen until the player picks)
	if gameInst.ClassMode && gameInst.Mode != rr.MODE_DEFUSE {
		paused = true
		openClassPick(classPickStart)
		return
	}
	ebiten.SetCursorMode(ebiten.CursorModeCaptured)
	mouseInit = false
}

// startOffline keeps the old signature for the menu shortcuts.
func startOffline(mode int) {
	startSoloWith(rr.Config{Mode: mode, Bots: 7, Difficulty: rr.DIFF_NORMAL, FragLim: 15})
}

// syncMenuFromSettings seeds the multiplayer menu fields from settings.json
// so the last server address / display name / team come back on next launch.
func syncMenuFromSettings() {
	if a := strings.TrimSpace(settings.ServerAddr); a != "" {
		menuAddr = a
	}
	if n := strings.TrimSpace(settings.PlayerName); n != "" {
		menuName = n
	}
	menuTeam = settings.MenuTeam
	if menuTeam < -1 || menuTeam > 1 {
		menuTeam = -1
	}
}

// persistMenuPrefs silently stores the menu's server address, display name
// and team into settings.json. No status message, no UI noise.
func persistMenuPrefs() {
	def := defaultSettings()
	addr := strings.TrimSpace(menuAddr)
	if addr == "" {
		addr = def.ServerAddr
	}
	if len(addr) > 40 {
		addr = addr[:40]
	}
	name := strings.TrimSpace(menuName)
	if name == "" {
		name = def.PlayerName
	}
	if len(name) > 14 {
		name = name[:14]
	}
	if settings.ServerAddr == addr && settings.PlayerName == name && settings.MenuTeam == menuTeam {
		return
	}
	settings.ServerAddr = addr
	settings.PlayerName = name
	settings.MenuTeam = menuTeam
	saveSettings()
}

// cycleMenuTeam advances AUTO -> RED -> BLUE -> AUTO and persists it.
func cycleMenuTeam() {
	menuTeam++
	if menuTeam > 1 {
		menuTeam = -1
	}
	persistMenuPrefs()
}

func startNet() {
	persistMenuPrefs()
	addr := strings.TrimSpace(menuAddr)
	name := strings.TrimSpace(menuName)
	if name == "" {
		name = defaultSettings().PlayerName
	}
	nc, err := dialNet(addr, name, menuTeam)
	if err != nil {
		menuSetStatus("CONNECT FAILED: " + err.Error())
		return
	}
	if netClient != nil {
		netClient.Close()
	}
	netClient = nc
	netMode = true
	gameInst = nil
	netClassPick = -1
	classPickArmed = true
	modeMenu = false
	mouseInit = false
	connectTries = 0
	ebiten.SetCursorMode(ebiten.CursorModeCaptured)
}

func backToMenu() {
	paused = false
	viewShake = 0
	modeMenu = true
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
	if netClient != nil {
		netClient.Close()
		netClient = nil
	}
	netMode = false
	gameInst = nil
}

func updateMenuInput(dt float64) {
	if menuStatusT > 0 {
		menuStatusT -= dt
	}
	mx, my := ebiten.CursorPosition()
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyControlLeft) || ebiten.IsKeyPressed(ebiten.KeyControlRight)
	mod := ctrl || ebiten.IsKeyPressed(ebiten.KeyMeta)

	if menuEdit != 0 {
		field := &menuName
		maxLen := 14
		if menuEdit == 2 {
			field = &menuAddr
			maxLen = 40
		}

		// clipboard: paste (Ctrl+V), copy (Ctrl+C), cut (Ctrl+X), select all (Ctrl+A)
		if mod && inpututil.IsKeyJustPressed(ebiten.KeyV) {
			pasted := clipboardRead()
			if menuEdit == 1 {
				*field = cleanPastedName(pasted)
			} else {
				*field = cleanPastedAddr(pasted)
			}
			menuSelectAll = false
		}
		if mod && inpututil.IsKeyJustPressed(ebiten.KeyC) {
			if *field != "" {
				clipboardWrite(*field)
			}
		}
		if mod && inpututil.IsKeyJustPressed(ebiten.KeyX) {
			if *field != "" {
				clipboardWrite(*field)
			}
			*field = ""
			menuSelectAll = false
		}
		if mod && inpututil.IsKeyJustPressed(ebiten.KeyA) {
			menuSelectAll = true
		}

		// typing: a "selected" field is replaced by the first character
		if !mod {
			for _, c := range ebiten.AppendInputChars(nil) {
				if c >= 32 && c < 127 {
					if menuSelectAll {
						*field = ""
						menuSelectAll = false
					}
					if len(*field) < maxLen {
						*field += string(c)
					}
				}
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyBackspace) {
			if menuSelectAll {
				*field = ""
				menuSelectAll = false
			} else if len(*field) > 0 {
				*field = (*field)[:len(*field)-1]
			}
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyDelete) {
			*field = ""
			menuSelectAll = false
		}
		if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
			if w := menuFieldAt(mx, my); w == 1 || w == 2 {
				menuEdit = w
				menuSelectAll = true
				return
			}
			menuEdit = 0
			menuSelectAll = false
			persistMenuPrefs()
			return
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyTab) {
			menuEdit = 0
			menuSelectAll = false
			persistMenuPrefs()
			return
		}
		if menuEdit == 1 && strings.TrimSpace(menuName) == "" {
			menuName = ""
		}
		return
	}

	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		openSetup(rr.MODE_DM)
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		openSetup(rr.MODE_CTF)
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.Key3) {
		openSetup(rr.MODE_WAVES)
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.Key6) {
		openSetup(rr.MODE_TDM)
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.Key7) {
		openSetup(rr.MODE_DEFUSE)
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.Key4) {
		startNet()
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if w := menuFieldAt(mx, my); w == 1 || w == 2 {
			menuEdit = w
			menuSelectAll = true
			return
		} else if w == 3 {
			cycleMenuTeam()
			return
		}
		if menuSettingsHover {
			settingsOpen = true
			settingsTab = tabGame
			settingsScrollRow = 0
			return
		}
		if menuConnectHover {
			startNet()
			return
		}
		if menuHover >= 0 && menuHover < 5 {
			openSetup([]int{rr.MODE_DM, rr.MODE_CTF, rr.MODE_WAVES, rr.MODE_TDM, rr.MODE_DEFUSE}[menuHover])
			return
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.Key5) || inpututil.IsKeyJustPressed(ebiten.KeyS) {
		settingsOpen = true
		settingsTab = tabGame
		settingsScrollRow = 0
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyN) {
		menuEdit = 1
		menuSelectAll = true
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyA) {
		menuEdit = 2
		menuSelectAll = true
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyT) {
		cycleMenuTeam()
		return
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		persistMenuPrefs()
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
		saveSettings()
		panic(ebiten.Termination)
	}
}

// appliedWindow tracks the window size / filter we last pushed to Ebiten.
var appliedWindow = ""

// applyDisplaySettings pushes the window size and pixel filter from settings.
func applyDisplaySettings() {
	if appliedWindow != settings.WindowSize {
		appliedWindow = settings.WindowSize
		w, h := 1280, 720
		if settings.WindowSize == "1080" {
			w, h = 1920, 1080
		}
		ebiten.SetWindowSize(w, h)
		// "native" resolution follows the window size
		if settings.Resolution == "native" {
			applyResolution()
		}
	}
	if appliedFullscreen != settings.Fullscreen {
		appliedFullscreen = settings.Fullscreen
		ebiten.SetFullscreen(settings.Fullscreen)
		if settings.Resolution == "native" {
			applyResolution()
		}
	}
	// crisp = nearest-neighbour screen scaling (no blur on the pixel art)
	ebiten.SetScreenFilterEnabled(!settings.CrispPixels)
}

var appliedFullscreen bool

// toggleFullscreen flips fullscreen at runtime (F11) and persists the choice.
func toggleFullscreen() {
	settings.Fullscreen = !settings.Fullscreen
	appliedFullscreen = !settings.Fullscreen // force re-apply below
	applyDisplaySettings()
	saveSettings()
	if settings.Fullscreen {
		menuSetStatus("FULLSCREEN ON")
	} else {
		menuSetStatus("FULLSCREEN OFF")
	}
}

// fpsLog, when set (via -fpslog), prints the actual FPS/TPS once a second.
var fpsLog bool
var fpsLogTick int

func (a *App) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeyF11) {
		toggleFullscreen()
	}
	if fpsLog {
		fpsLogTick++
		if fpsLogTick%int(ebiten.TPS()) == 0 {
			println("fps", int(ebiten.ActualFPS()+0.5), "tps", int(ebiten.ActualTPS()+0.5))
		}
	}
	applyDisplaySettings()
	// window close button: save and quit
	if ebiten.IsWindowBeingClosed() {
		persistMenuPrefs()
		saveSettings()
		return ebiten.Termination
	}
	// simulation step = the TPS interval (120 Hz)
	dt := 1.0 / float64(ebiten.TPS())
	if dt > 0.05 {
		dt = 0.05 // clamp huge hitches
	}
	if modeMenu {
		uiTime += dt
		if settingsOpen {
			updateSettingsInput()
			return nil
		}
		if setupOpen {
			updateSetupInput()
			return nil
		}
		updateMenuInput(dt)
		return nil
	}
	if gameInst == nil {
		// connecting / waiting for first snapshot
		if netClient == nil {
			backToMenu()
			return nil
		}
		netClient.Pump()
		netClient.SendInput(rr.Input{Weapon: -1}) // sends join until welcomed
		if s := netClient.Latest(); s != nil {
			g := rr.NewGameWith(rr.Config{Mode: s.Mode, Bots: 0}, rng)
			g.NoSim = true
			g.ApplySnapshot(*s, netClient.ID())
			g.Player = g.ActorByID(netClient.ID())
			gameInst = g
		} else if netClient.Err() != "" {
			menuSetStatus(netClient.Err())
			backToMenu()
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			backToMenu()
		}
		return nil
	}
	g := gameInst

	// settings overlay in game (pauses offline play while open)
	if settingsOpen {
		updateSettingsInput()
		if netMode && netClient != nil {
			// keep the server connection alive (and push collar changes)
			netClient.SendInput(rr.Input{Weapon: -1, Yaw: lastViewYaw, Pitch: lastViewPitch})
		}
		if !settingsOpen {
			// closed: resume capture unless we are still in the pause menu
			if !paused && ebiten.CursorMode() != ebiten.CursorModeCaptured {
				ebiten.SetCursorMode(ebiten.CursorModeCaptured)
				mouseInit = false
			}
		}
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.Key5) {
		openGameSettings()
		return nil
	}

	// class pick overlay (class mode: start of game / respawn / C key)
	if classPickOpen {
		if classPickMode == classPickOnline && g.Player != nil && g.Player.Alive {
			// respawned before picking (e.g. cancelled): drop the overlay
			closeClassPick()
		} else {
			updateClassPick()
			if netMode && netClient != nil {
				netClient.SendInput(rr.Input{Weapon: -1, Yaw: lastViewYaw, Pitch: lastViewPitch, ClassHold: true})
			}
			return nil
		}
	}

	// pause menu (offline only; online games cannot be paused)
	if paused {
		pauseClick()
		if !paused || settingsOpen {
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
			paused = false
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
			mouseInit = false
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyT) && g.Mode == MODE_CTF {
			switchTeam()
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyR) {
			paused = false
			startSoloWith(lastSoloCfg)
			return nil
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyM) {
			paused = false
			backToMenu()
			return nil
		}
		return nil
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if netMode {
			if ebiten.CursorMode() == ebiten.CursorModeCaptured {
				ebiten.SetCursorMode(ebiten.CursorModeVisible)
			} else {
				ebiten.SetCursorMode(ebiten.CursorModeCaptured)
				mouseInit = false
			}
		} else {
			paused = true
			ebiten.SetCursorMode(ebiten.CursorModeVisible)
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		backToMenu()
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		if netMode {
			backToMenu()
		} else {
			startSoloWith(lastSoloCfg)
		}
		return nil
	}
	if netMode {
		updateNet(g, dt)
	} else {
		updateOffline(g, dt)
	}
	return nil
}

// openGameSettings shows the settings screen over the running game.
// Offline play pauses while it is open.
func openGameSettings() {
	settingsOpen = true
	settingsTab = tabGame
	settingsScrollRow = 0
	settingsDirty = false
	if !netMode {
		paused = true
	}
	ebiten.SetCursorMode(ebiten.CursorModeVisible)
}

// readInput builds one tick of input from keyboard + mouse.
// lastView remembers the view angles so a missing player actor (e.g. while
// reconnecting) does not snap the camera back to zero.
var lastViewYaw, lastViewPitch float64

func readInput(p *Actor) rr.Input {
	in := rr.Input{Weapon: -1}
	if p != nil {
		in.Yaw = p.Yaw
		in.Pitch = p.Pitch
	} else {
		in.Yaw = lastViewYaw
		in.Pitch = lastViewPitch
	}
	if ebiten.CursorMode() == ebiten.CursorModeCaptured {
		cx, cy := ebiten.CursorPosition()
		if !mouseInit {
			lastMX, lastMY = cx, cy
			mouseInit = true
		}
		dx := float64(cx - lastMX)
		dy := float64(cy - lastMY)
		lastMX, lastMY = cx, cy
		// sensitivity shrinks while zoomed so the aim stays controllable
		sensMul := lerp(1, settings.ZoomSens, clamp(zoomAmount, 0, 1))
		sens := 0.0026 * settings.Sensitivity * sensMul
		in.Yaw -= dx * sens
		in.Pitch -= dy * sens
		in.Pitch = clamp(in.Pitch, -1.5, 1.5)
	}
	lastViewYaw, lastViewPitch = in.Yaw, in.Pitch
	cy_, sy_ := math.Cos(in.Yaw), math.Sin(in.Yaw)
	var wx, wy float64
	if keyHeld(&settings, "forward") {
		wx += cy_
		wy += sy_
	}
	if keyHeld(&settings, "back") {
		wx -= cy_
		wy -= sy_
	}
	if keyHeld(&settings, "left") {
		wx += -sy_
		wy += cy_
	}
	if keyHeld(&settings, "right") {
		wx += sy_
		wy += -cy_
	}
	in.WishX, in.WishY = wx, wy
	in.Jump = keyHeld(&settings, "jump")
	in.JumpPress = inpututil.IsKeyJustPressed(bindKey(&settings, "jump"))
	in.Dash = keyHeld(&settings, "dash")
	in.Slide = keyHeld(&settings, "slide")
	in.Grenade = keyHeld(&settings, "grenade")
	in.GrenadeType = settings.GrenadeType
	in.Flashlight = inpututil.IsKeyJustPressed(bindKey(&settings, "flashlight"))
	in.Fire = ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)
	in.Orb = inpututil.IsKeyJustPressed(bindKey(&settings, "orb"))
	in.Zoom = ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	in.Use = keyHeld(&settings, "use")
	in.Drop = inpututil.IsKeyJustPressed(bindKey(&settings, "drop"))
	in.Build = inpututil.IsKeyJustPressed(bindKey(&settings, "build"))
	// weapon slots: 1 = knife, then the rest of the loadout
	var lo []int
	if p != nil && len(p.Loadout) > 0 {
		lo = p.Loadout
	} else {
		lo = StandardLoadout
	}
	for i, k := range weaponKeys {
		if inpututil.IsKeyJustPressed(k) && i < len(lo) {
			in.Weapon = lo[i]
		}
	}
	return in
}

// smoothed speed-FOV contribution (degrees), so backpedal/strafe changes
// ease in rather than snapping
var moveFovCur = 0.0

// updateFOV smooths the view field of view: zoom while the right mouse
// button is held, plus a little FOV that follows your speed along the
// camera's forward direction (forward widens, backpedalling narrows).
func updateFOV(p *Actor, zooming bool, dt float64) {
	base := settings.FOV
	z := settings.ZoomFOV
	if z < 15 {
		z = 15
	}
	if z > base {
		z = base
	}
	target := 0.0
	if zooming && p != nil && p.Alive {
		target = 1
	}
	k := 1 - math.Exp(-settings.ZoomSpeed*dt)
	zoomAmount += (target - zoomAmount) * k
	if zoomAmount < 0.001 {
		zoomAmount = 0
	}
	if zoomAmount > 0.999 {
		zoomAmount = 1
	}
	fov := lerp(base, z, zoomAmount)

	// speed-based FOV, signed by velocity projected on the view direction
	wantMove := 0.0
	if settings.MoveFOV > 0 && p != nil && zoomAmount < 0.5 {
		cy, sy := math.Cos(p.Yaw), math.Sin(p.Yaw)
		along := p.Vel.X*cy + p.Vel.Y*sy // + forward, - backpedal
		along = clamp(along/7.4, -1, 1.4)
		wantMove = settings.MoveFOV * along
	}
	// smooth the move-FOV contribution toward its target
	moveFovCur += (wantMove - moveFovCur) * k
	if math.Abs(moveFovCur) < 0.01 {
		moveFovCur = 0
	}
	fov += moveFovCur * (1 - zoomAmount*2)
	curFOV = fov
}

// recoilKick is how much the view jumps when each weapon fires (radians),
// indexed by weapon id.
var recoilKick = [NUMW]float64{
	W_KNIFE:     0.010,
	W_RAIL:      0.075,
	W_SHOTGUN:   0.100,
	W_MGUN:      0.020,
	W_DBLBARREL: 0.140,
	W_ROCKET:    0.090,
	W_BOW:       0.060,
	W_AR:        0.015,
	W_KNIVES:    0.012,
	W_STICKY:    0.070,
	W_MOLOTOV:   0.060,
}

// applyRecoil kicks the player's view up (and a little sideways) after a shot.
func applyRecoil(p *Actor) {
	if p == nil {
		return
	}
	k := recoilKick[p.Weapon]
	p.Pitch += k
	if p.Pitch > 1.5 {
		p.Pitch = 1.5
	}
	p.Yaw += (float64(time.Now().UnixNano()%1000)/1000.0 - 0.5) * k * 0.45
}

func updateOffline(g *Game, dt float64) {
	if killFlash > 0 {
		killFlash -= dt
	}
	if hitComboT > 0 {
		hitComboT -= dt
		if hitComboT <= 0 {
			hitCombo = 0
		}
	}
	if streakMsgT > 0 {
		streakMsgT -= dt
	}
	if flashHitsT > 0 {
		flashHitsT -= dt
		if flashHitsT <= 0 {
			flashHits = 0
		}
	}
	p := g.Player
	// always read input first: during hitstop the world freezes but the
	// mouse must still be consumed (otherwise the movement piles up and
	// snaps the view when the freeze ends)
	in := readInput(p)
	if hitstop > 0 {
		hitstop -= dt
		if p != nil {
			p.Yaw = in.Yaw
			p.Pitch = clamp(in.Pitch, -1.5, 1.5)
		}
		updateFOV(p, in.Zoom, dt)
		updateCamRoll(p, dt)
		updateCamHeight(p, dt)
		return
	}
	if p != nil {
		wasGround := p.OnGround
		dashWas := p.DashCD
		fired := g.StepPlayer(p, in, dt)
		if fired {
			applyRecoil(p)
		}
		updateFOV(p, in.Zoom, dt)
		updateCamRoll(p, dt)
		updateCamHeight(p, dt)
		if in.Jump && wasGround && !p.Sliding {
			playSFX("jump", 0.45)
		}
		if p.OnGround && !wasGround {
			playSFX("land", 0.35)
			// dip the camera on landing, scaled by how fast we came down
			landDip = clamp(-p.LandSpeed/14, 0, 1)
		}
		if p.DashCD > dashWas {
			playSFX("dash", 0.7)
		}
		// collar follows the settings live
		p.Collar = [3]byte{byte(settings.Collar[0]), byte(settings.Collar[1]), byte(settings.Collar[2])}
	}
	g.Update(dt)
	decayViewShake(dt)
	playEvents(g, g.DrainEvents(), p)
	if p != nil && p.Alive {
		classPickArmed = true
	}
	// dead and watching: click (or Q/E) cycles the actor we ride
	updateSpectateInput(g, p)
	if g.ClassMode && g.Mode != MODE_DEFUSE && p != nil && !p.Alive && !classPickOpen && !paused && classPickArmed {
		classPickArmed = false
		openClassPick(classPickDeath)
	}
	// defuse: pick a class at the start of every round, and only then —
	// a dead player spectates instead of being asked again
	if g.Mode == MODE_DEFUSE && p != nil && p.MustPick && p.Alive && !classPickOpen {
		openClassPick(classPickStart)
	}
}

func updateNet(g *Game, dt float64) {
	if killFlash > 0 {
		killFlash -= dt
	}
	if hitComboT > 0 {
		hitComboT -= dt
		if hitComboT <= 0 {
			hitCombo = 0
		}
	}
	if streakMsgT > 0 {
		streakMsgT -= dt
	}
	if flashHitsT > 0 {
		flashHitsT -= dt
		if flashHitsT <= 0 {
			flashHits = 0
		}
	}
	nc := netClient
	nc.Pump()
	p := g.Player
	in := readInput(p)
	if p != nil && p.Alive {
		wasGround := p.OnGround
		dashWas := p.DashCD
		fired := g.StepPlayer(p, in, dt)
		if fired {
			// record the aim this shot was fired with, before the recoil kick
			// below moves the view; the server fires with this angle
			nc.NoteFire(in.Pitch, in.Yaw)
			applyRecoil(p)
		}
		updateFOV(p, in.Zoom, dt)
		updateCamRoll(p, dt)
		if in.Jump && wasGround && !p.Sliding {
			playSFX("jump", 0.45)
		}
		if p.OnGround && !wasGround {
			playSFX("land", 0.35)
		}
		if p.DashCD > dashWas {
			playSFX("dash", 0.7)
		}
	}
	// send input every sim tick (120 Hz). Edge-triggered presses live for a
	// single tick, so skipping sends used to drop half of them.
	netSendTick++
	nc.SendInput(in)
	if s := nc.Latest(); s != nil && s != nc.applied {
		if s.Mode != g.Mode || (s.MapName != "" && s.MapName != g.MapName) {
			// server switched mode -> new map
			ng := rr.NewGameWith(rr.Config{Mode: s.Mode, Map: s.MapName, Bots: 0}, rng)
			ng.NoSim = true
			ng.ApplySnapshot(*s, nc.ID())
			ng.Player = ng.ActorByID(nc.ID())
			gameInst = ng
			g = ng
			p = g.Player
			nc.applied = s
			playEvents(g, s.Events, p)
		} else {
			g.ApplySnapshot(*s, nc.ID())
			g.Player = g.ActorByID(nc.ID())
			p = g.Player
			nc.applied = s
			playEvents(g, s.Events, p)
		}
	}
	// Jitter-buffered remote interpolation: blend between the two snapshots
	// bracketing (now - 1.5 intervals). Falls back to the single-pair blend
	// if the buffer has nothing yet.
	if prev, cur, t, ok := nc.InterpPair(); ok {
		g.InterpActorsFrom(prev, cur, t, nc.ID())
	} else {
		g.InterpActors(nc.Interp(), nc.ID())
	}
	g.Update(dt)
	decayViewShake(dt)
	updateSpectateInput(g, p)
	if p != nil && p.MustPick {
		// the server wants a fresh pick: forget the previous choice
		netClassPick = -1
	}
	// class mode online: when dead, let the player pick the class they
	// respawn as (the server holds the respawn while the picker is open)
	if p != nil && p.Alive {
		classPickArmed = true
	}
	if g.ClassMode && g.Mode != MODE_DEFUSE && p != nil && !p.Alive && !classPickOpen && !paused && classPickArmed {
		classPickArmed = false
		openClassPick(classPickOnline)
	}
	if g.Mode == MODE_DEFUSE && p != nil && p.MustPick && p.Alive && !classPickOpen {
		openClassPick(classPickStart)
	}
}

// playEvents turns simulation events into sounds, attenuated by distance.
// decayViewShake fades the client-side shake out (about a quarter second).
func decayViewShake(dt float64) {
	if viewShake > 0 {
		viewShake -= dt * 4.0
		if viewShake < 0 {
			viewShake = 0
		}
	}
}

// addViewShake raises the client-side shake (keeps the strongest).
func addViewShake(v float64) {
	if v > viewShake {
		viewShake = v
	}
}

func playEvents(g *Game, evs []Event, p *Actor) {
	for _, e := range evs {
		vol := 0.8
		if p != nil {
			d := p.Pos.Dist(e.Pos)
			vol = clamp(1-d/70.0, 0, 1)
			if e.Actor == p.ID {
				vol = 1.0
			}
		}
		switch e.Kind {
		case "rail":
			playSFX("rail", vol*0.8)
			if p != nil && e.Actor == p.ID {
				addViewShake(0.34)
			}
		case "shotgun":
			playSFX("shotgun", vol*0.9)
			if p != nil && e.Actor == p.ID {
				addViewShake(0.26)
			}
		case "mgun":
			playSFX("mgun", vol*0.6)
			if p != nil && e.Actor == p.ID {
				addViewShake(0.06)
			}
		case "walljump":
			if p != nil && e.Actor == p.ID {
				playSFX("walljump", 0.5)
			}
		case "slam":
			if p != nil && e.Actor == p.ID {
				addViewShake(1.0)
			}
			playSFX("land", 0.9)
		case "knife":
			playSFX("knife", vol*0.7)
			if p != nil && e.Actor == p.ID {
				addViewShake(0.10)
			}
		case "launch":
			playSFX("launch", vol*0.7)
		case "bow":
			playSFX("bow", vol*0.6)
		case "thwack":
			playSFX("thwack", vol*0.8)
		case "orb":
			playSFX("orb", vol*0.5)
		case "orbhit":
			playSFX("orbhit", vol*0.9)
		case "hurt":
			playSFX("hurt", vol*0.7)
			if p != nil && e.Actor == p.ID {
				addViewShake(0.75)
			}
		case "flashed":
			if p != nil && e.Actor == p.ID && e.Count > 0 {
				flashHits = e.Count
				flashHitsT = 2.2
				playSFX("hit", 0.5)
				if e.Count >= 3 {
					playSFX("streak", 0.5)
				}
			}
		case "hitmark":
			if p != nil && e.Actor == p.ID {
				// server-confirmed hit: light the crosshair marker here, not
				// from the local prediction
				g.HitMark = 0.18
				if hitComboT > 0 {
					hitCombo++
				} else {
					hitCombo = 1
				}
				hitComboT = 1.6
				playSFX("hit", 0.55)
			}
		case "kill":
			if p != nil && e.Actor == p.ID {
				if killFlash > 0 {
					killStreak++
				} else {
					killStreak = 1
				}
				streak++
				if msg, ok := streakMilestone(streak); ok {
					streakMsg = msg
					streakMsgT = 2.6
					playSFX("streak", 0.8)
				}
				killFlash = 0.9
				switch {
				case killStreak >= 5:
					killLabel = "RAMPAGE!"
				case killStreak == 4:
					killLabel = "QUAD BITE"
				case killStreak == 3:
					killLabel = "TRIPLE BITE"
				case killStreak == 2:
					killLabel = "DOUBLE BITE"
				default:
					killLabel = "BITE"
				}
				playSFX("kill", 0.7)
				if !netMode {
					hitstop = killHitstop
				}
			}
		case "death":
			playSFX("death", vol*0.8)
			if p != nil && e.Actor == p.ID {
				streak = 0
				streakMsg = ""
				streakMsgT = 0
			}
			// enemy death burst in the configured colour (client-side visual)
			if settings.DeathColorOn && (p == nil || e.Actor != p.ID) && g != nil {
				c := [3]byte{byte(settings.DeathColor[0]), byte(settings.DeathColor[1]), byte(settings.DeathColor[2])}
				dp := e.Pos.Add(rr.V3(0, 0, 0.9))
				g.AddLight(dp, 10, 2.2*settings.DeathColorStrength, 0.7, c)
				g.Burst(dp, c, 26)
			}
		case "pickup":
			playSFX("pickup", vol*0.8)
		case "score":
			playSFX("score", 0.9)
		case "throw":
			playSFX("throw", vol*0.5)
		case "flash":
			playSFX("flash", vol)
			if p != nil {
				d := p.Pos.Dist(e.Pos)
				if d < 26 {
					addViewShake(clamp(1-d/26, 0, 1) * 0.5)
				}
			}
		case "smoke":
			playSFX("smoke", vol*0.8)
		case "explode":
			playSFX("explode", vol)
			// explosions shake you based on how close they are, not globally
			if p != nil {
				d := p.Pos.Dist(e.Pos)
				if d < 28 {
					addViewShake(clamp(1-d/28, 0, 1) * 0.9)
				}
			}
		case "wave":
			playSFX("wave", 0.8)
		}
	}
}

func (a *App) Draw(screen *ebiten.Image) {
	if modeMenu {
		if settingsOpen {
			drawSettings(screen)
			return
		}
		if setupOpen {
			drawSetup(screen)
			return
		}
		drawMenu(screen)
		return
	}
	if gameInst == nil {
		flushRects()
		screen.Fill(color.RGBA{12, 10, 22, 255})
		drawTextCentered(screen, "CONNECTING TO "+menuAddr, SCRW/2, SCRH/2-10, 2, color.RGBA{230, 230, 245, 255})
		drawTextCentered(screen, "ESC TO CANCEL", SCRW/2, SCRH/2+30, 1.5, color.RGBA{150, 150, 170, 255})
		return
	}
	g := gameInst
	renderGame(g)
	if sh := gpuPostShader(); sh != nil {
		// GPU path: software lighting only, then the shader does the rest
		postLighting()
		flushRects()
		screenImg.WritePixels(fb)
		drawPostGPU(screen, sh)
	} else {
		postProcess()
		flushRects()
		screenImg.WritePixels(fb)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(float64(SCRW)/float64(SW), float64(SCRH)/float64(SH))
		flushRects()
		screen.DrawImage(screenImg, op)
	}
	drawHUD(g, screen)
	drawOverlays(screen)
	if settingsOpen {
		drawSettings(screen)
		return
	}
	if classPickOpen {
		drawClassPick(screen)
		return
	}
	if paused {
		drawPause(screen)
	}
	flushRects()
}

type pauseItem struct {
	key    string
	label  string
	accent color.RGBA
	action string
}

func pauseItems() []pauseItem {
	items := []pauseItem{
		{"ESC", "RESUME", color.RGBA{120, 230, 150, 255}, "resume"},
		{"5", "SETTINGS", color.RGBA{255, 180, 90, 255}, "settings"},
	}
	if gameInst != nil && gameInst.Mode == MODE_CTF && !netMode {
		items = append(items, pauseItem{"T", "SWITCH TEAM", color.RGBA{140, 190, 255, 255}, "team"})
	}
	items = append(items,
		pauseItem{"R", "RESTART", color.RGBA{170, 200, 255, 255}, "restart"},
		pauseItem{"M", "QUIT TO MENU", color.RGBA{240, 120, 110, 255}, "quit"},
	)
	return items
}

// drawPause dims the frozen game and shows the pause menu.
func drawPause(screen *ebiten.Image) {
	initUI()
	fillRect(screen, 0, 0, SCRW, SCRH, color.RGBA{6, 5, 12, 190})
	drawTextCenteredShadow(screen, "PAUSED", SCRW/2, 190, 5, color.RGBA{250, 240, 230, 255})
	fillRect(screen, SCRW/2-200, 280, 400, 3, color.RGBA{255, 120, 60, 255})

	items := pauseItems()
	ph := 24 + len(items)*48 + 16
	px, pw := SCRW/2-220, 440
	py := 320
	card(screen, px, py, pw, ph, 18, color.RGBA{14, 14, 24, 240})
	strokeRoundRect(screen, px, py, pw, ph, 18, 2, color.RGBA{90, 90, 120, 255})

	mx, my := ebiten.CursorPosition()
	hoverIdx := -1
	for i := range items {
		iy := py + 24 + i*48
		if mx >= px+20 && mx < px+pw-20 && my >= iy && my < iy+40 {
			hoverIdx = i
		}
	}
	for i, it := range items {
		iy := py + 24 + i*48
		bg := color.RGBA{22, 22, 36, 240}
		bd := color.RGBA{70, 70, 96, 255}
		if i == hoverIdx {
			bg = color.RGBA{40, 36, 60, 240}
			bd = it.accent
		}
		if i == hoverIdx {
			fillRoundRect(screen, px+16, iy-4, pw-32, 48, 14, color.RGBA{it.accent.R, it.accent.G, it.accent.B, 36})
		}
		fillRoundRect(screen, px+20, iy, pw-40, 40, 10, bg)
		strokeRoundRect(screen, px+20, iy, pw-40, 40, 10, 2, bd)
		fillRoundRect(screen, px+30, iy+6, 64, 28, 7, color.RGBA{10, 10, 18, 240})
		strokeRoundRect(screen, px+30, iy+6, 64, 28, 7, 1, it.accent)
		drawTextCentered(screen, it.key, px+62, iy+12, 1.5, it.accent)
		drawText(screen, it.label, px+112, iy+12, 1.8, color.RGBA{230, 230, 245, 255})
	}
	drawTextCentered(screen, "GAME PAUSED — OFFLINE ONLY", SCRW/2, 620, 1.3, color.RGBA{120, 120, 140, 255})
}

// switchTeam moves the local player to the other CTF team.
func switchTeam() {
	if gameInst == nil || netMode {
		return
	}
	p := gameInst.Player
	if p == nil {
		return
	}
	newTeam := 1 - p.Team
	gameInst.SetTeam(p.ID, newTeam)
	if gameInst.Player != nil {
		gameInst.Player.Collar = [3]byte{byte(settings.Collar[0]), byte(settings.Collar[1]), byte(settings.Collar[2])}
	}
	lastSoloCfg.Team = newTeam
}

// pauseClick handles mouse clicks on the pause menu items (called from Update).
func pauseClick() {
	if !paused || settingsOpen {
		return
	}
	if !inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		return
	}
	mx, my := ebiten.CursorPosition()
	items := pauseItems()
	px, pw := SCRW/2-220, 440
	py := 320
	for i, it := range items {
		iy := py + 24 + i*48
		if mx >= px+20 && mx < px+pw-20 && my >= iy && my < iy+40 {
			switch it.action {
			case "resume":
				paused = false
				ebiten.SetCursorMode(ebiten.CursorModeCaptured)
				mouseInit = false
			case "settings":
				openGameSettings()
			case "team":
				switchTeam()
			case "restart":
				paused = false
				startSoloWith(lastSoloCfg)
			case "quit":
				paused = false
				backToMenu()
			}
		}
	}
}

// renderGame draws the world into the software framebuffer.
// spectateName is the actor the dead camera is riding ("" = none).
var spectateName string

// spectateIdx is which living actor we are watching; the cycle key moves it.
var spectateIdx int

// spectateTarget picks the actor the dead camera should watch: whichever
// living actor spectateIdx points at. In defuse the list is ordered by
// distance to the bomb, so index 0 is the most interesting seat (the
// teammate closest to the action) and cycling walks outward from there.
func spectateTarget(g *Game, p *Actor) *Actor {
	list := g.SpectateList(p)
	if len(list) == 0 {
		return nil
	}
	if g.Mode == MODE_DEFUSE {
		bp := g.Def.Bomb.Pos
		sort.SliceStable(list, func(i, j int) bool {
			return list[i].Pos.Dist(bp) < list[j].Pos.Dist(bp)
		})
	}
	if spectateIdx < 0 {
		spectateIdx = 0
	}
	return list[spectateIdx%len(list)]
}

// cycleSpectate moves to the next (or previous) living actor to watch.
func cycleSpectate(g *Game, p *Actor, dir int) {
	list := g.SpectateList(p)
	if len(list) == 0 {
		return
	}
	spectateIdx = (spectateIdx + dir + len(list)) % len(list)
}

// wasDeadLast remembers the player was dead on the previous tick so the
// spectate index can be reset to 0 on the frame they die.
var wasDeadLast bool

// updateSpectateInput handles the cycle controls while dead. Shared by the
// offline and online update paths.
func updateSpectateInput(g *Game, p *Actor) {
	if p == nil || p.Alive {
		wasDeadLast = false
		spectateIdx = 0
		return
	}
	if !wasDeadLast {
		wasDeadLast = true
		spectateIdx = 0 // start on the default seat
	}
	if paused || classPickOpen {
		return
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) ||
		inpututil.IsKeyJustPressed(ebiten.KeyE) || inpututil.IsKeyJustPressed(ebiten.KeyRightBracket) {
		cycleSpectate(g, p, 1)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyQ) || inpututil.IsKeyJustPressed(ebiten.KeyLeftBracket) {
		cycleSpectate(g, p, -1)
	}
}

// hudCam is the camera used for the last render, so the HUD can project
// world points (name tags) to screen space.
var hudCam *Camera

// camRoll is the smoothed camera lean (radians). While wall running the view
// tilts away from the wall a little.
var camRoll float64

// updateCamRoll eases the camera lean toward the wall-run lean target.
func updateCamRoll(p *Actor, dt float64) {
	target := 0.0
	if p != nil && p.WallRun {
		// lean the horizon away from the wall: the wall is on the side the
		// model rolls toward, so the camera rolls the other way
		target = p.WallRoll * 0.22
	}
	k := 1 - math.Exp(-10*dt)
	camRoll += (target - camRoll) * k
	if math.Abs(camRoll) < 0.0005 {
		camRoll = 0
	}
}

// viewShake is a client-side camera shake (0..1) from being hit, firing, or
// a nearby explosion. It decays every frame (see decayViewShake).
var viewShake float64

// game-feel state: kill hitstop, kill confirm flash, smoothed camera height
// (so stairs glide instead of snapping) and a landing dip.
var netSendTick int

// weaponKeys are the number keys for the weapon slots.
var weaponKeys = []ebiten.Key{ebiten.Key1, ebiten.Key2, ebiten.Key3, ebiten.Key4}

var (
	hitstop    float64
	killFlash  float64
	killStreak int
	killLabel  string
	hitCombo   int     // hits landed in the current window (roman numeral)
	hitComboT  float64 // seconds left in the hit-combo window
	flashHits  int     // enemies blinded by the last flash you threw
	flashHitsT float64 // seconds left showing the flash counter
	streak     int     // kills without dying
	streakMsg  string  // milestone banner text
	streakMsgT float64
	camZ       float64
	camZInit   bool
	landDip    float64
)

// killHitstop is how long the world freezes when the player gets a kill.
const killHitstop = 0.05

// updateCamHeight smooths the camera eye height toward the actor's eye, and
// eases the landing dip back to zero.
func updateCamHeight(p *Actor, dt float64) {
	if p == nil {
		return
	}
	target := p.EyePos().Z
	if !camZInit {
		camZ = target
		camZInit = true
	}
	// rise smoothly (stairs feel like a glide), fall fast (jumps feel crisp)
	k := 26.0
	if target < camZ {
		k = 70.0
	}
	camZ += (target - camZ) * (1 - math.Exp(-k*dt))
	if landDip > 0 {
		landDip -= dt * 4.5
		if landDip < 0 {
			landDip = 0
		}
	}
}

func renderGame(g *Game) {
	// world modifiers must be set before clearFrame (it decides whether the
	// lit buffer is needed for the flashlight)
	lightMul = 1 - 0.88*clamp(g.Darkness, 0, 1)
	setFog(g.Fog, g.Darkness)
	orbLights = orbLights[:0]
	clearFrame()
	p := g.Player
	if p == nil || g.World == nil {
		return
	}
	eyeZ := p.EyePos().Z
	if camZInit && p.Alive {
		eyeZ = camZ
	}
	eyeZ -= landDip * 0.22 // landing dip
	cam := &Camera{Pos: V3(p.Pos.X, p.Pos.Y, eyeZ), Yaw: p.Yaw, Pitch: p.Pitch, Roll: camRoll}
	hudCam = cam
	if !p.Alive {
		cam.Pos.Z = p.Pos.Z + 0.5
	}
	// dead players ride a living actor's eyes instead of staring at their
	// own corpse: defuse always, and any limited-lives match once out
	spectateName = ""
	canSpectate := g.Mode == MODE_DEFUSE || (g.Lives > 0 && (g.Mode == MODE_DM || g.Mode == MODE_TDM))
	if !p.Alive && canSpectate {
		if t := spectateTarget(g, p); t != nil {
			cam.Pos = t.EyePos()
			cam.Yaw = t.Yaw
			cam.Pitch = t.Pitch
			spectateName = t.Name
		}
	}
	totalShake := viewShake
	if totalShake > 1 {
		totalShake = 1
	}
	totalShake *= settings.ShakeScale
	if totalShake > 0 {
		// screen shake: jitter the camera a little
		s := totalShake * totalShake * 0.35
		t := g.Time * 46
		cam.Pos.X += math.Sin(t*1.7) * s
		cam.Pos.Y += math.Cos(t*2.3) * s
		cam.Pos.Z += math.Sin(t*3.1) * s * 0.6
	}
	cam.Setup()
	lastFocal = cam.Focal
	flashlightOn = p.Flashlight
	for i := range g.World.Boxes {
		drawBox(cam, g.World.Boxes[i])
	}
	for _, a := range g.Actors {
		if !a.Alive || a == p {
			continue
		}
		drawRat(cam, a, a.HurtFlash > 0, g.SkinColor(a), a.Collar)
		if a.Flashlight {
			// faint glow of another player's torch so you can spot them
			ep := a.EyePos()
			drawGlow(cam, ep, 1.6, [3]byte{255, 240, 200}, 0.85)
		}
		if a.Health < 100 {
			hx, hy, ok := projectPoint(cam, V3(a.Pos.X, a.Pos.Y, a.Pos.Z+1.55))
			if ok && hx > -20 && hx < float64(SW)+20 && hy > -10 && hy < float64(SH)+10 {
				ix, iy := int(hx), int(hy)
				fillRectFB(ix-12, iy, 24, 3, [3]byte{10, 10, 14})
				w := int(24 * float64(a.Health) / 100.0)
				hc := [3]byte{90, 230, 110}
				if a.Health < 40 {
					hc = [3]byte{240, 80, 60}
				}
				fillRectFB(ix-12, iy, w, 3, hc)
			}
		}
	}
	if g.Mode == MODE_CTF {
		for i := 0; i < 2; i++ {
			f := g.Flags[i]
			if f == nil {
				continue
			}
			c := [3]byte{230, 60, 60}
			if i == 1 {
				c = [3]byte{70, 110, 240}
			}
			drawSolidBox(cam, V3(f.Pos.X-0.08, f.Pos.Y-0.08, f.Pos.Z), V3(f.Pos.X+0.08, f.Pos.Y+0.08, f.Pos.Z+2.4), c)
		}
	}
	for _, gr := range g.Grenades {
		// blinking grenade: flashes faster as the fuse runs out
		blink := gr.Fuse > 0 && int(gr.Fuse*10)%2 == 0
		col := [3]byte{60, 70, 60}
		if blink {
			col = [3]byte{255, 80, 50}
		}
		drawSolidBox(cam, V3(gr.Pos.X-0.14, gr.Pos.Y-0.14, gr.Pos.Z-0.14), V3(gr.Pos.X+0.14, gr.Pos.Y+0.14, gr.Pos.Z+0.14), col)
	}
	if g.Mode == MODE_DEFUSE {
		b := g.Def.Bomb
		if b.State == BOMB_DROPPED || b.State == BOMB_PLANTED {
			// the bomb is a physical object on the floor: a small blinking box
			blink := int(uiTime*4)%2 == 0
			col := [3]byte{255, 200, 70}
			if b.State == BOMB_PLANTED && blink {
				col = [3]byte{255, 70, 50}
			}
			drawSolidBox(cam, V3(b.Pos.X-0.24, b.Pos.Y-0.24, b.Pos.Z), V3(b.Pos.X+0.24, b.Pos.Y+0.24, b.Pos.Z+0.34), col)
			drawSolidBox(cam, V3(b.Pos.X-0.12, b.Pos.Y-0.12, b.Pos.Z+0.34), V3(b.Pos.X+0.12, b.Pos.Y+0.12, b.Pos.Z+0.52), [3]byte{40, 40, 48})
		}
	}
	// all textured geometry is queued: rasterize it now, then draw the
	// depth-tested sprites and beams on top.
	rasterizeAll()
	// orbs are light sources: project each one for the lighting pass
	orbLights = orbLights[:0]
	for _, o := range g.Orbs {
		cc := cam.ToCam(o.Pos)
		if cc.Z > 0.3 {
			invz := 1 / cc.Z
			sx := float64(SW)/2 + cc.X*cam.Focal*invz
			sy := float64(SH)/2 - cc.Y*cam.Focal*invz
			orbLights = append(orbLights, screenLight{
				sx: sx, sy: sy, depth: cc.Z,
				radius: 8.0, strength: 1.6,
				col: [3]byte{120, 200, 255},
			})
			// tight bright core so the orb reads as a glowing ball
			orbLights = append(orbLights, screenLight{
				sx: sx, sy: sy, depth: cc.Z,
				radius: 2.6, strength: 3.0,
				col: [3]byte{200, 235, 255},
			})
		}
	}
	// burning patches (molotovs) glow orange and flicker
	for _, f := range g.Fires {
		cc := cam.ToCam(f.Pos.Add(V3(0, 0, 0.4)))
		if cc.Z > 0.3 {
			invz := 1 / cc.Z
			life := f.Life / f.Max
			flick := 0.85 + 0.15*math.Sin(g.Time*17+f.Pos.X)
			orbLights = append(orbLights, screenLight{
				sx: float64(SW)/2 + cc.X*cam.Focal*invz, sy: float64(SH)/2 - cc.Y*cam.Focal*invz,
				depth: cc.Z, radius: f.Radius * 2.2, strength: 1.9 * flick * clamp(life*3, 0, 1),
				col: [3]byte{255, 140, 60},
			})
		}
	}
	// short-lived flash lights (orb impacts, grenade blasts)
	for _, L := range g.Lights {
		cc := cam.ToCam(L.Pos)
		if cc.Z > 0.3 {
			invz := 1 / cc.Z
			// fade out with remaining life
			f := L.Life / L.Max
			orbLights = append(orbLights, screenLight{
				sx:       float64(SW)/2 + cc.X*cam.Focal*invz,
				sy:       float64(SH)/2 - cc.Y*cam.Focal*invz,
				depth:    cc.Z,
				radius:   L.Radius,
				strength: L.Strength * f,
				col:      L.Col,
			})
		}
	}
	for _, o := range g.Orbs {
		// soft round glow only (no square sprite): a wide cyan halo with a
		// small bright core, occlusion-tested against the depth buffer
		drawGlow(cam, o.Pos, 2.6, [3]byte{90, 170, 255}, 0.55)
		drawGlow(cam, o.Pos, 0.9, [3]byte{210, 240, 255}, 1.0)
	}
	for _, L := range g.Lights {
		f := L.Life / L.Max
		drawGlow(cam, L.Pos, L.Radius*0.5, L.Col, 0.8*f)
	}
	// molotov fire: a ring of animated flame blobs + a bright core so it is
	// obvious where the fire is
	// smoke clouds: big grey blobs that fade in and out
	// smoke clouds: textured spheres (opaque outside, see-through membrane inside)
	for _, s := range g.Smokes {
		drawSmokeSphere(cam, s, g.Time)
	}
	for _, f := range g.Fires {
		life := f.Life / f.Max
		inten := clamp(life*3, 0, 1)
		// soft glow under the fire
		drawGlow(cam, f.Pos.Add(V3(0, 0, 0.35)), f.Radius*1.5, [3]byte{255, 120, 40}, 0.5*inten)
		// ring of flames around the edge
		const n = 12
		for i := 0; i < n; i++ {
			ang := float64(i)/n*2*math.Pi + g.Time*1.3
			rr := f.Radius * 0.72
			pp := V3(f.Pos.X+math.Cos(ang)*rr, f.Pos.Y+math.Sin(ang)*rr, f.Pos.Z+0.2)
			// flicker height
			h := 0.55 + 0.45*math.Sin(g.Time*11+float64(i)*1.7)
			drawGlow(cam, pp.Add(V3(0, 0, h*0.5)), 0.95+h*0.35, [3]byte{255, 130, 40}, 0.55*inten)
			drawGlow(cam, pp.Add(V3(0, 0, h*0.35)), 0.5+h*0.15, [3]byte{255, 220, 120}, 0.8*inten)
		}
		// hot core in the middle
		drawGlow(cam, f.Pos.Add(V3(0, 0, 0.3)), f.Radius*0.75, [3]byte{255, 180, 80}, 0.6*inten)
	}
	for _, pt := range g.Parts {
		// grow slightly over the particle's life (fireball / shock ring feel)
		age := 1 - pt.Life/pt.Max
		drawSprite(cam, pt.Pos, pt.Size*(0.45+0.75*age), pt.Color)
	}
	// the local player's own tracers start at the gun muzzle rather than at
	// the eye, so they read as coming out of the barrel you can see
	muzzleX := float64(SW) * 0.5
	muzzleY := float64(SH)*0.5 + 41
	for _, b := range g.Beams {
		if b.Owner == p.ID {
			ex, ey, ok := projectPoint(cam, b.B)
			if !ok {
				continue
			}
			drawLine2D(int(muzzleX), int(muzzleY), int(ex), int(ey), b.Color)
			continue
		}
		drawLine3D(cam, b.A, b.B, b.Color)
	}
}

func drawSolidBox(cam *Camera, mn, mx Vec3, c [3]byte) {
	t := solidTex(c)
	old := textures
	textures = []*Texture{t}
	drawBox(cam, Box{Min: mn, Max: mx, Tex: 0})
	textures = old
}

var _ = rand.New

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) { return SCRW, SCRH }

// streakMilestone returns the banner text for a kill-streak length.
func streakMilestone(n int) (string, bool) {
	switch n {
	case 3:
		return "BITING SPREE", true
	case 5:
		return "RAMPAGE", true
	case 7:
		return "UNSTOPPABLE", true
	case 10:
		return "RAT GOD", true
	case 15:
		return "LEGENDARY", true
	case 20:
		return "RAT GOD", true
	}
	return "", false
}

// romanNumeral formats n as a roman numeral (1..20 used by the hit counter).
func romanNumeral(n int) string {
	if n <= 0 {
		return ""
	}
	vals := []int{10, 9, 5, 4, 1}
	syms := []string{"X", "IX", "V", "IV", "I"}
	out := ""
	for i, v := range vals {
		for n >= v {
			out += syms[i]
			n -= v
		}
	}
	return out
}
