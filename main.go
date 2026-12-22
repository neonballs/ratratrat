package main

import (
	"math"
	"image/color"
	"math/rand"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	SCRW = 1280
	SCRH = 720
)

var sunDir = V3(0.35, 0.45, 0.82).Norm()

func lightLevel(n Vec3) int {
	d := n.Dot(sunDir)
	if d < 0 {
		d = 0
	}
	b := 0.52 + 0.48*d
	l := int(b * 15)
	if l < 1 {
		l = 1
	}
	if l > 15 {
		l = 15
	}
	return l
}

func drawBox(cam *Camera, b Box) {
	tex := textures[b.Tex]
	if tex == nil {
		return
	}
	x0, y0, z0 := b.Min.X, b.Min.Y, b.Min.Z
	x1, y1, z1 := b.Max.X, b.Max.Y, b.Max.Z

	type face struct {
		n    Vec3
		p    [4]Vec3
		uv   [4][2]float64
		axis int
	}
	faces := [6]face{
		{V3(-1, 0, 0), [4]Vec3{{x0, y0, z0}, {x0, y1, z0}, {x0, y1, z1}, {x0, y0, z1}}, [4][2]float64{{y0 / 2, z0 / 2}, {y1 / 2, z0 / 2}, {y1 / 2, z1 / 2}, {y0 / 2, z1 / 2}}, 0},
		{V3(1, 0, 0), [4]Vec3{{x1, y0, z0}, {x1, y0, z1}, {x1, y1, z1}, {x1, y1, z0}}, [4][2]float64{{y0 / 2, z0 / 2}, {y0 / 2, z1 / 2}, {y1 / 2, z1 / 2}, {y1 / 2, z0 / 2}}, 0},
		{V3(0, -1, 0), [4]Vec3{{x0, y0, z0}, {x0, y0, z1}, {x1, y0, z1}, {x1, y0, z0}}, [4][2]float64{{x0 / 2, z0 / 2}, {x0 / 2, z1 / 2}, {x1 / 2, z1 / 2}, {x1 / 2, z0 / 2}}, 1},
		{V3(0, 1, 0), [4]Vec3{{x0, y1, z0}, {x1, y1, z0}, {x1, y1, z1}, {x0, y1, z1}}, [4][2]float64{{x0 / 2, z0 / 2}, {x1 / 2, z0 / 2}, {x1 / 2, z1 / 2}, {x0 / 2, z1 / 2}}, 1},
		{V3(0, 0, -1), [4]Vec3{{x0, y0, z0}, {x1, y0, z0}, {x1, y1, z0}, {x0, y1, z0}}, [4][2]float64{{x0 / 2, y0 / 2}, {x1 / 2, y0 / 2}, {x1 / 2, y1 / 2}, {x0 / 2, y1 / 2}}, 2},
		{V3(0, 0, 1), [4]Vec3{{x0, y0, z1}, {x0, y1, z1}, {x1, y1, z1}, {x1, y0, z1}}, [4][2]float64{{x0 / 2, y0 / 2}, {x0 / 2, y1 / 2}, {x1 / 2, y1 / 2}, {x1 / 2, y0 / 2}}, 2},
	}
	for i := range faces {
		f := &faces[i]
		cx := (f.p[0].X + f.p[1].X + f.p[2].X + f.p[3].X) / 4
		cy := (f.p[0].Y + f.p[1].Y + f.p[2].Y + f.p[3].Y) / 4
		cz := (f.p[0].Z + f.p[1].Z + f.p[2].Z + f.p[3].Z) / 4
		center := V3(cx, cy, cz)
		toCam := cam.Pos.Sub(center)
		if f.n.Dot(toCam) <= 0 {
			continue
		}
		drawQuad(cam, f.p, f.uv, tex, lightLevel(f.n))
	}
}

var solidCache = map[[3]byte]*Texture{}

func solidTex(c [3]byte) *Texture {
	if t, ok := solidCache[c]; ok {
		return t
	}
	t := &Texture{}
	for i := 0; i < 256; i++ {
		// subtle checker for shading
		v := 1.0
		if (i/16+i%16)%2 == 0 {
			v = 0.86
		}
		t.Base[i*3+0] = byte(float64(c[0]) * v)
		t.Base[i*3+1] = byte(float64(c[1]) * v)
		t.Base[i*3+2] = byte(float64(c[2]) * v)
	}
	t.build()
	solidCache[c] = t
	return t
}

func drawActorBox(cam *Camera, pos Vec3, w, d, h float64, c [3]byte) {
	t := solidTex(c)
	drawBox(cam, Box{Min: V3(pos.X-w/2, pos.Y-d/2, pos.Z), Max: V3(pos.X+w/2, pos.Y+d/2, pos.Z+h), Tex: 0})
	_ = t
}

func drawSprite(cam *Camera, p Vec3, size float64, col [3]byte) {
	cc := cam.ToCam(p)
	if cc.Z < 0.1 {
		return
	}
	invz := 1 / cc.Z
	sx := float64(SW)/2 + cc.X*cam.Focal*invz
	sy := float64(SH)/2 - cc.Y*cam.Focal*invz
	px := size * cam.Focal * invz
	if px < 0.6 {
		px = 0.6
	}
	x0 := int(sx - px/2)
	x1 := int(sx + px/2)
	y0 := int(sy - px/2)
	y1 := int(sy + px/2)
	depth := cc.Z
	f := fogAt(depth)
	r := byte(float64(col[0])*(1-f) + float64(fogColor[0])*f)
	g := byte(float64(col[1])*(1-f) + float64(fogColor[1])*f)
	bl := byte(float64(col[2])*(1-f) + float64(fogColor[2])*f)
	for y := y0; y <= y1; y++ {
		if y < 0 || y >= SH {
			continue
		}
		for x := x0; x <= x1; x++ {
			if x < 0 || x >= SW {
				continue
			}
			idx := y*SW + x
			if depth >= zbuf[idx] {
				continue
			}
			zbuf[idx] = depth
			fb[idx*4+0] = r
			fb[idx*4+1] = g
			fb[idx*4+2] = bl
		}
	}
}

func drawLine3D(cam *Camera, a, b Vec3, col [3]byte) {
	ca := cam.ToCam(a)
	cb := cam.ToCam(b)
	if ca.Z < 0.1 && cb.Z < 0.1 {
		return
	}
	if ca.Z < 0.1 {
		t := (0.1 - ca.Z) / (cb.Z - ca.Z)
		ca = Vec3{lerp(ca.X, cb.X, t), lerp(ca.Y, cb.Y, t), 0.1}
	}
	if cb.Z < 0.1 {
		t := (0.1 - cb.Z) / (ca.Z - cb.Z)
		cb = Vec3{lerp(ca.X, cb.X, t), lerp(ca.Y, cb.Y, t), 0.1}
	}
	ia, ib := 1/ca.Z, 1/cb.Z
	ax := float64(SW)/2 + ca.X*cam.Focal*ia
	ay := float64(SH)/2 - ca.Y*cam.Focal*ia
	bx := float64(SW)/2 + cb.X*cam.Focal*ib
	by := float64(SH)/2 - cb.Y*cam.Focal*ib
	drawLine2D(int(ax), int(ay), int(bx), int(by), col)
}

func drawLine2D(x0, y0, x1, y1 int, col [3]byte) {
	dx := abs(x1 - x0)
	dy := abs(y1 - y0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx - dy
	for {
		if x0 >= 0 && x0 < SW && y0 >= 0 && y0 < SH {
			i := (y0*SW + x0) * 4
			fb[i] = col[0]
			fb[i+1] = col[1]
			fb[i+2] = col[2]
		}
		if x0 == x1 && y0 == y1 {
			break
		}
		e2 := 2 * err
		if e2 > -dy {
			err -= dy
			x0 += sx
		}
		if e2 < dx {
			err += dx
			y0 += sy
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func plot(x, y int, c [3]byte) {
	if x < 0 || x >= SW || y < 0 || y >= SH {
		return
	}
	i := (y*SW + x) * 4
	fb[i] = c[0]
	fb[i+1] = c[1]
	fb[i+2] = c[2]
}

func drawCrosshair() {
	cx, cy := SW/2, SH/2
	col := [3]byte{220, 255, 220}
	for i := 3; i < 8; i++ {
		plot(cx+i, cy, col)
		plot(cx-i, cy, col)
		plot(cx, cy+i, col)
		plot(cx, cy-i, col)
	}
}

var (
	screenImg *ebiten.Image
	gameInst  *Game
	modeMenu  = true
	rng       = rand.New(rand.NewSource(12345))
	lastMX    = 0
	lastMY    = 0
	mouseInit = false
)

type App struct{}

func (a *App) Update() error {
	if modeMenu {
		if inpututil.IsKeyJustPressed(ebiten.Key1) {
			gameInst = NewGame(MODE_DM, rng)
			modeMenu = false
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
			mouseInit = false
		}
		if inpututil.IsKeyJustPressed(ebiten.Key2) {
			gameInst = NewGame(MODE_CTF, rng)
			modeMenu = false
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
			mouseInit = false
		}
		if inpututil.IsKeyJustPressed(ebiten.Key3) {
			gameInst = NewGame(MODE_WAVES, rng)
			modeMenu = false
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
			mouseInit = false
		}
		if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			return ebiten.Termination
		}
		return nil
	}
	g := gameInst
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		if ebiten.CursorMode() == ebiten.CursorModeCaptured {
			ebiten.SetCursorMode(ebiten.CursorModeVisible)
		} else {
			ebiten.SetCursorMode(ebiten.CursorModeCaptured)
			mouseInit = false
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		gameInst = NewGame(g.Mode, rng)
		return nil
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyM) {
		modeMenu = true
		ebiten.SetCursorMode(ebiten.CursorModeVisible)
		return nil
	}
	dt := 1.0 / 60.0
	g.update(dt)
	return nil
}

func (g *Game) update(dt float64) {
	p := g.Player
	g.Time += dt
	if g.MsgT > 0 {
		g.MsgT -= dt
	}
	// mouse look
	if ebiten.CursorMode() == ebiten.CursorModeCaptured {
		cx, cy := ebiten.CursorPosition()
		if !mouseInit {
			lastMX, lastMY = cx, cy
			mouseInit = true
		}
		dx := float64(cx - lastMX)
		dy := float64(cy - lastMY)
		lastMX, lastMY = cx, cy
		p.Yaw -= dx * 0.0026
		p.Pitch -= dy * 0.0026
		p.Pitch = clamp(p.Pitch, -1.5, 1.5)
	}
	// input
	var wish Vec3
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		wish = wish.Add(V3(math.Cos(p.Yaw), math.Sin(p.Yaw), 0))
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		wish = wish.Add(V3(-math.Cos(p.Yaw), -math.Sin(p.Yaw), 0))
	}
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		wish = wish.Add(V3(math.Sin(p.Yaw), -math.Cos(p.Yaw), 0))
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		wish = wish.Add(V3(-math.Sin(p.Yaw), math.Cos(p.Yaw), 0))
	}
	if wish.Len() > 0.01 {
		wish = wish.Norm()
	}
	jump := ebiten.IsKeyPressed(ebiten.KeySpace)
	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		p.Weapon = W_RAIL
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		p.Weapon = W_SHOTGUN
	}
	if inpututil.IsKeyJustPressed(ebiten.Key3) {
		p.Weapon = W_MGUN
	}
	if p.Alive {
		stepActor(p, g.World, wish, jump, dt)
		// dash
		if ebiten.IsKeyPressed(ebiten.KeyShift) && p.DashCD <= 0 {
			f := p.facing()
			p.Vel = p.Vel.Add(f.Mul(19))
			if p.Vel.Z < 1.2 {
				p.Vel.Z = 1.2
			}
			p.DashCD = 0.75
			p.OnGround = false
		}
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
			g.fireWeapon(p)
		}
		if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
			g.fireOrb(p)
		}
	} else {
		p.Respawn -= dt
		if p.Respawn <= 0 {
			g.respawn(p)
		}
	}
	// timers
	for _, a := range g.Actors {
		for i := range a.Cool {
			if a.Cool[i] > 0 {
				a.Cool[i] -= dt
			}
		}
		if a.OrbCD > 0 {
			a.OrbCD -= dt
		}
		if a.DashCD > 0 {
			a.DashCD -= dt
		}
		if a.HurtFlash > 0 {
			a.HurtFlash -= dt
		}
	}
	// bots
	for _, a := range g.Actors {
		if a.IsBot {
			g.updateBot(a, dt)
		}
	}
	g.updateOrbs(dt)
	g.updateFlags(dt)
	g.updateWaves(dt)
	// beams & particles
	nb := g.Beams[:0]
	for _, b := range g.Beams {
		b.Life -= dt
		if b.Life > 0 {
			nb = append(nb, b)
		}
	}
	g.Beams = nb
	np := g.Parts[:0]
	for _, pt := range g.Parts {
		pt.Life -= dt
		pt.Vel.Z -= 14 * dt
		pt.Pos = pt.Pos.Add(pt.Vel.Mul(dt))
		if pt.Life > 0 {
			np = append(np, pt)
		}
	}
	g.Parts = np
}

func (g *Game) render() {
	clearFrame()
	p := g.Player
	cam := &Camera{Pos: p.eyePos(), Yaw: p.Yaw, Pitch: p.Pitch}
	if !p.Alive {
		cam.Pos.Z = p.Pos.Z + 0.5
	}
	cam.Setup()
	for i := range g.World.Boxes {
		drawBox(cam, g.World.Boxes[i])
	}
	// actors
	for _, a := range g.Actors {
		if !a.Alive {
			continue
		}
		c := a.Color
		if a == p {
			continue
		}
		if a.HurtFlash > 0 {
			c = [3]byte{255, 255, 255}
		}
		// torso + head
		drawBox(cam, Box{Min: V3(a.Pos.X-0.35, a.Pos.Y-0.3, a.Pos.Z), Max: V3(a.Pos.X+0.35, a.Pos.Y+0.3, a.Pos.Z+1.1), Tex: 0, NoClip: true})
		drawSolid(cam, V3(a.Pos.X-0.35, a.Pos.Y-0.3, a.Pos.Z), V3(a.Pos.X+0.35, a.Pos.Y+0.3, a.Pos.Z+1.1), c)
		drawSolid(cam, V3(a.Pos.X-0.22, a.Pos.Y-0.22, a.Pos.Z+1.1), V3(a.Pos.X+0.22, a.Pos.Y+0.22, a.Pos.Z+1.5), c)
	}
	// flags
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
			drawSolid(cam, V3(f.Pos.X-0.08, f.Pos.Y-0.08, f.Pos.Z), V3(f.Pos.X+0.08, f.Pos.Y+0.08, f.Pos.Z+2.4), c)
		}
	}
	// orbs
	for _, o := range g.Orbs {
		drawSprite(cam, o.Pos, 0.5, [3]byte{120, 200, 255})
	}
	// particles
	for _, pt := range g.Parts {
		drawSprite(cam, pt.Pos, 0.16, pt.Color)
	}
	// beams
	for _, b := range g.Beams {
		drawLine3D(cam, b.A, b.B, b.Color)
	}
	drawCrosshair()
}

func drawSolid(cam *Camera, mn, mx Vec3, c [3]byte) {
	t := solidTex(c)
	_ = t
	old := textures
	textures = []*Texture{t}
	drawBox(cam, Box{Min: mn, Max: mx, Tex: 0})
	textures = old
}

func (a *App) Draw(screen *ebiten.Image) {
	if modeMenu {
		screen.Fill(color.RGBA{18, 16, 28, 255})
		ebitenutil.DebugPrintAt(screen, "RATRATRAT", 540, 240)
		ebitenutil.DebugPrintAt(screen, "1 = DEATHMATCH   (arena)", 540, 300)
		ebitenutil.DebugPrintAt(screen, "2 = CAPTURE THE FLAG  (ctf)", 540, 330)
		ebitenutil.DebugPrintAt(screen, "3 = WAVES  (waves)", 540, 360)
		ebitenutil.DebugPrintAt(screen, "ESC = quit", 540, 420)
		return
	}
	g := gameInst
	g.render()
	screenImg.WritePixels(fb)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(SCRW)/SW, float64(SCRH)/SH)
	screen.DrawImage(screenImg, op)
	g.hud(screen)
}

func (g *Game) hud(screen *ebiten.Image) {
	p := g.Player
	w := weapons[p.Weapon]
	cd := p.Cool[p.Weapon]
	line := "HP " + itoa(p.Health) + "   " + w.Name
	if cd > 0 {
		line += "  [" + itoa(int(cd*100)) + "%]"
	} else {
		line += "  [READY]"
	}
	ebitenutil.DebugPrintAt(screen, line, 12, SCRH-40)
	ebitenutil.DebugPrintAt(screen, "DASH "+itoa(int(clamp(p.DashCD/0.75*100, 0, 100)))+"%   ORB "+itoa(int(clamp(p.OrbCD/0.55*100, 0, 100)))+"%", 12, SCRH-22)
	switch g.Mode {
	case MODE_DM:
		ebitenutil.DebugPrintAt(screen, "FRAGS "+itoa(p.Frags)+" / "+itoa(g.FragLim), 12, 12)
		s := "BOTS:"
		for _, a := range g.Actors {
			if a.IsBot {
				s += " " + a.Name + ":" + itoa(a.Frags)
			}
		}
		ebitenutil.DebugPrintAt(screen, s, 12, 30)
	case MODE_CTF:
		ebitenutil.DebugPrintAt(screen, "RED "+itoa(g.Scores[0])+"  BLUE "+itoa(g.Scores[1]), 12, 12)
		if p.Carrying == 2 {
			ebitenutil.DebugPrintAt(screen, "CARRYING BLUE FLAG -> RETURN TO RED BASE", 12, 30)
		}
	case MODE_WAVES:
		ebitenutil.DebugPrintAt(screen, "WAVE "+itoa(g.Wave)+"   FRAGS "+itoa(p.Frags), 12, 12)
	}
	if g.MsgT > 0 {
		ebitenutil.DebugPrintAt(screen, g.Msg, 560, 120)
	}
	if g.Over {
		ebitenutil.DebugPrintAt(screen, g.Winner+"   [R] restart  [M] menu", 520, 200)
	}
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) { return SCRW, SCRH }

func main() {
	if len(os.Args) > 2 && os.Args[1] == "-shot" {
		mode := MODE_DM
		switch os.Args[2] {
		case "ctf":
			mode = MODE_CTF
		case "waves":
			mode = MODE_WAVES
		}
		out := "/tmp/ratratrat_shot.png"
		if len(os.Args) > 3 {
			out = os.Args[3]
		}
		headlessShot(out, mode, 40)
		return
	}
	initFog()
	buildTextures()
	screenImg = ebiten.NewImage(SW, SH)
	ebiten.SetWindowSize(SCRW, SCRH)
	ebiten.SetWindowTitle("ratratrat")
	ebiten.SetTPS(60)
	if err := ebiten.RunGame(&App{}); err != nil {
		panic(err)
	}
}
