package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	rr "ratratrat"
)

type client struct {
	addr     *net.UDPAddr
	cid      int
	name     string
	team     int
	actor    *rr.Actor
	collar   [3]byte
	lastSeen time.Time
	away     bool
	awayAt   time.Time
	frags    int
	deaths   int
	input    rr.Input
	hasInput bool
	joined   bool
	// binary is set once the client has sent a binary (v1) datagram. It
	// switches this client's snapshot stream from JSON to the binary
	// encoding; legacy JSON clients keep working unchanged.
	binary bool

	// Edge-triggered inputs (orb, flashlight toggle, jump press, weapon
	// switch) are single-frame pulses from the client. Latch them until a
	// tick consumes them so a packet landing just before a tick can't be
	// clobbered by the next packet, and each press is applied exactly once.
	pulseOrb    bool
	pulseFlash  bool
	pulseJump   bool
	pulseDrop   bool
	pulseBuild  bool
	dropID      int
	buildID     int
	pulseWeapon int // -1 = none

	// fire aim: the exact pitch/yaw the client fired its last predicted shot
	// with (sent as fai/fap/fay). Recoil kicks the client's view right after
	// the shot, so later packets carry the kicked angle — the server fires
	// with this aim instead.
	fireAimID   int
	fireAimP    float64
	fireAimY    float64
	fireAimUsed int

	// lag compensation: smoothed round-trip time from echoed server stamps
	rtt      float64
	hasRTT   bool
	lastEcho int64

	// idempotent pulse tracking (see inputMsg.OI/FLI/JPI/WI)
	lastSeq  int
	orbID    int
	flashID  int
	jumpID   int
	weaponID int
	lastWeap int // last weapon id already applied
}

type packet struct {
	addr *net.UDPAddr
	data []byte
}

type Server struct {
	cfg     Config
	cfgPath string
	cfgName string
	conn    *net.UDPConn
	game    *rr.Game
	clients map[string]*client
	nextCID int
	tick    uint64
	started time.Time
	packets chan packet
	console chan string
	web     chan webReq
	quit    chan struct{}
	pendEv  []rr.Event

	// lag compensation history: ring of per-tick actor positions
	hist    []histFrame
	histIdx int

	// byAddr mirrors clients keyed by a comparable address value so the
	// packet path never calls (*net.UDPAddr).String() (which allocates).
	// clients stays the source of truth and the iteration order.
	byAddr map[netip.AddrPort]*client

	// tick timing (ms) over the last tickDurN ticks, for p50/p99 in status
	tickDur  [240]float64
	tickDurI int
	tickDurN int

	// packet stats
	rxPkts  atomic.Uint64
	dropped atomic.Uint64

	// reusable encode buffers (the tick loop allocates nothing per snapshot)
	snapBuf    rr.Snapshot
	snapWire   []byte
	welcomeBuf []byte
}

// histFrame is one tick of actor positions, for rewinding targets to the
// moment the shooter actually saw them.
type histFrame struct {
	tick uint64
	pos  map[int][3]float64
}

type inputMsg struct {
	T      string  `json:"t"`
	Yaw    float64 `json:"yaw"`
	Pitch  float64 `json:"pitch"`
	WX     float64 `json:"wx"`
	WY     float64 `json:"wy"`
	J      bool    `json:"j"`
	D      bool    `json:"d"`
	F      bool    `json:"f"`
	O      bool    `json:"o"`
	G      bool    `json:"g"`
	W      int     `json:"w"`
	FL     bool    `json:"fl"`
	Collar [3]int  `json:"collar"`
	Class  int     `json:"class"`
	Hold   bool    `json:"hold"`
	Slide  bool    `json:"s"`
	Use    bool    `json:"use"`
	Drop   bool    `json:"drop"`
	Build  bool    `json:"build"`
	GT     int     `json:"gt"`
	JP     bool    `json:"jp"`
	// Seq increments on every client send. Packets older than the newest
	// one already applied are dropped so reordering can't rewind state.
	Seq int `json:"seq"`
	// Pulse ids (level-triggered): the client bumps an id when the key is
	// pressed and repeats the latest id in every packet, so a lost or
	// reordered packet can never swallow a press. The server edge-detects
	// by comparing against the last id it saw.
	DI  int `json:"di"`
	BI  int `json:"bi"`
	OI  int `json:"oi"`
	FLI int `json:"fli"`
	JPI int `json:"jpi"`
	WI  int `json:"wi"`
	WV  int `json:"wv"`
	// Echo is the server timestamp (ms) of the last snapshot the client saw.
	// RTT = now - echo, used to rewind targets for lag compensation.
	Echo int64 `json:"echo"`
	// Fire aim (fai/fap/fay): id, pitch, yaw of the client's last predicted
	// shot. The id repeats in every packet until the next shot.
	FAI int     `json:"fai"`
	FAP float64 `json:"fap"`
	FAY float64 `json:"fay"`
}

func sanitizeName(n string) string {
	n = strings.TrimSpace(n)
	if n == "" {
		return "PLAYER"
	}
	out := make([]rune, 0, len(n))
	for _, r := range n {
		if r >= 32 && r < 127 && len(out) < 14 {
			out = append(out, r)
		}
	}
	if len(out) == 0 {
		return "PLAYER"
	}
	return string(out)
}

func newServer(cfg Config, cfgPath string) *Server {
	g := rr.NewGameWith(rr.Config{
		Mode:          modeFromString(cfg.Mode),
		Bots:          cfg.Bots,
		Difficulty:    diffFromString(cfg.Difficulty),
		FragLim:       cfg.FragLimit,
		Flashlight:    cfg.Flashlight,
		Darkness:      cfg.Darkness,
		Fog:           cfg.Fog,
		ClassMode:     cfg.ClassMode,
		Orb:           cfg.Orb,
		Lives:         cfg.Lives,
		NoNametags:    !cfg.Nametags,
		NoRegen:       !cfg.Regen,
		GrenadeType:   grenadeTypeFor(cfg.Grenade),
		CustomLoadout: cfg.Loadout,
		Map:           mapForMode(cfg.Map, modeFromString(cfg.Mode), rand.New(rand.NewSource(time.Now().UnixNano()))),
		BotTeams:      botTeamsFor(cfg.RedBots, cfg.BlueBots),
	}, rand.New(rand.NewSource(time.Now().UnixNano())))
	return &Server{
		cfg:     cfg,
		cfgPath: cfgPath,
		cfgName: strings.TrimSuffix(filepath.Base(cfgPath), ".cfg"),
		game:    g,
		clients: map[string]*client{},
		nextCID: 1000,
		started: time.Now(),
		hist:    make([]histFrame, 128),
		byAddr:  map[netip.AddrPort]*client{},
		packets: make(chan packet, 1024),
		console: make(chan string, 32),
		web:     make(chan webReq, 16),
		quit:    make(chan struct{}),
	}
}

func (s *Server) readLoop() {
	buf := make([]byte, 65535)
	for {
		n, addr, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			select {
			case <-s.quit:
				return
			default:
			}
			continue
		}
		s.rxPkts.Add(1)
		cp := make([]byte, n)
		copy(cp, buf[:n])
		select {
		case s.packets <- packet{addr, cp}:
		default:
			// channel full: the packet is lost. Count it so `status` can
			// show it instead of silently eating input.
			s.dropped.Add(1)
		}
	}
}

// clientFor returns the client bound to addr without allocating a string
// key on the hot path. Falls back to the string map (which tests populate
// directly) and warms the fast map from it.
func (s *Server) clientFor(addr *net.UDPAddr) *client {
	ap := addr.AddrPort()
	if c, ok := s.byAddr[ap]; ok {
		return c
	}
	c := s.clients[addr.String()]
	if c != nil {
		s.byAddr[ap] = c
	}
	return c
}

// drainPackets handles everything queued on the packet channel without
// blocking, so input that arrived mid-tick is applied before the step.
func (s *Server) drainPackets() {
	for {
		select {
		case p := <-s.packets:
			s.handlePacket(p)
		default:
			return
		}
	}
}

func (s *Server) consoleLoop() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*64), 1024*64)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		select {
		case s.console <- line:
		case <-s.quit:
			return
		}
	}
}

func (s *Server) handlePacket(p packet) {
	if rr.IsBinary(p.data) {
		s.handleBinary(p)
		return
	}
	// Legacy JSON path. One unmarshal for the hot (input) case: inputMsg
	// already carries the "t" discriminator. join is rare and pays a second
	// decode only when it happens.
	key := p.addr.String()
	c := s.clients[key]
	var m inputMsg
	if err := json.Unmarshal(p.data, &m); err != nil {
		return
	}
	switch m.T {
	case "join":
		var j struct {
			Name   string `json:"name"`
			Team   int    `json:"team"`
			Collar [3]int `json:"collar"`
		}
		json.Unmarshal(p.data, &j)
		s.handleJoin(p.addr, key, j.Name, j.Team, j.Collar, false)
	case "leave":
		if c != nil {
			s.removeClient(key, c, "left")
		}
	case "input":
		s.applyInput(c, &m)
	}
}

// handleBinary decodes a binary (v1) datagram and feeds it into the same
// handlers the JSON path uses.
func (s *Server) handleBinary(p packet) {
	key := p.addr.String()
	c := s.clientFor(p.addr)
	if c != nil {
		c.binary = true
	}
	switch p.data[2] {
	case rr.WireTJoin:
		name, team, collar, err := rr.DecodeJoinPacket(p.data)
		if err != nil {
			return
		}
		s.handleJoin(p.addr, key, name, team, collar, true)
	case rr.WireTLeave:
		if c != nil {
			s.removeClient(key, c, "left")
		}
	case rr.WireTInput:
		in, err := rr.DecodeInputPacket(p.data)
		if err != nil {
			return
		}
		if c == nil {
			return
		}
		m := inputMsg{
			T:   "input",
			Yaw: in.Yaw, Pitch: in.Pitch, WX: in.WX, WY: in.WY,
			J: in.Jump, D: in.Dash, F: in.Fire, O: in.Orb, G: in.Grenade,
			W: in.Weapon, FL: in.Flashlight, Class: in.Class,
			Hold: in.Hold, Slide: in.Slide, GT: in.GT, JP: in.JumpPress,
			Use: in.Use, Drop: in.Drop, Build: in.Build, DI: in.DI, BI: in.BI,
			Seq: in.Seq, OI: in.OI, FLI: in.FLI, JPI: in.JPI, WI: in.WI, WV: in.WV,
			Echo: in.Echo, FAI: in.FAI, FAP: in.FAP, FAY: in.FAY,
		}
		if in.HasCollar {
			m.Collar = in.Collar
		}
		s.applyInput(c, &m)
	}
}

// handleJoin registers or revives a client and sends it the welcome packet.
func (s *Server) handleJoin(addr *net.UDPAddr, key string, name string, team int, collar [3]int, binary bool) {
	c := s.clients[key]
	if c == nil {
		c = &client{addr: addr, cid: s.nextCID, name: sanitizeName(name), team: team, pulseWeapon: -1, binary: binary}
		s.nextCID++
		s.clients[key] = c
		s.byAddr[addr.AddrPort()] = c
		fmt.Printf("[+] %s joined  id=%d  %s\n", c.name, c.cid, key)
	}
	c.lastSeen = time.Now()
	if collar != [3]int{} {
		c.collar = [3]byte{byte(collar[0]), byte(collar[1]), byte(collar[2])}
	}
	if c.away {
		// reconnect: same id, same score
		c.away = false
		c.actor = s.game.AddPlayerID(c.cid, c.name, c.team)
		c.actor.Collar = c.collar
		c.actor.Frags = c.frags
		c.actor.Deaths = c.deaths
		fmt.Printf("[~] %s reconnected (id=%d)\n", c.name, c.cid)
	}
	if c.actor == nil {
		c.actor = s.game.AddPlayerID(c.cid, c.name, c.team)
	}
	c.actor.Collar = c.collar
	c.joined = true
	if binary {
		c.binary = true
	}
	s.sendWelcome(c)
}

// applyInput folds one decoded input message into the client's latched state.
func (s *Server) applyInput(c *client, m *inputMsg) {
	if c == nil || !c.joined {
		return
	}
	c.lastSeen = time.Now()
	if m.Echo > 0 && m.Echo != c.lastEcho {
		c.lastEcho = m.Echo
		rtt := float64(time.Now().UnixMilli()-m.Echo) / 1000.0
		if rtt >= 0 && rtt < 1.0 {
			if !c.hasRTT {
				c.rtt = rtt
				c.hasRTT = true
			} else {
				c.rtt = c.rtt*0.85 + rtt*0.15
			}
		}
	}
	// drop stale/reordered packets (seq wraps are far away: 2^63 sends)
	if m.Seq > 0 && m.Seq <= c.lastSeq {
		return
	}
	if m.Seq > 0 {
		c.lastSeq = m.Seq
	}
	if c.away {
		// packet arrived again after a timeout: bring the player back
		c.away = false
		c.actor = s.game.AddPlayerID(c.cid, c.name, c.team)
		c.actor.Collar = c.collar
		c.actor.Frags = c.frags
		c.actor.Deaths = c.deaths
		fmt.Printf("[~] %s reconnected (id=%d)\n", c.name, c.cid)
		c.pulseOrb, c.pulseFlash, c.pulseJump = false, false, false
		c.pulseWeapon = -1
		s.sendWelcome(c)
	}
	if m.Collar != [3]int{} {
		nc := [3]byte{byte(m.Collar[0]), byte(m.Collar[1]), byte(m.Collar[2])}
		if nc != c.collar {
			c.collar = nc
			if c.actor != nil {
				c.actor.Collar = nc
			}
		}
	}
	if c.actor != nil {
		// a player who still has to pick a class cannot be released by a
		// stray hold=false packet (e.g. the pre-join loop)
		c.actor.HoldRespawn = m.Hold || c.actor.MustPick
		if m.Class >= 0 && c.actor.Class != m.Class {
			s.game.PickClass(c.actor, m.Class)
		}
	}
	// latch the aim the client fired its last shot with
	if m.FAI > c.fireAimID {
		c.fireAimID = m.FAI
		c.fireAimP = m.FAP
		c.fireAimY = m.FAY
	}
	// continuous inputs: overwrite every packet (latest wins)
	c.input = rr.Input{
		Yaw: m.Yaw, Pitch: m.Pitch, WishX: m.WX, WishY: m.WY,
		Jump: m.J, Dash: m.D, Fire: m.F, Grenade: m.G,
		Weapon:      -1,
		Slide:       m.Slide,
		GrenadeType: m.GT,
		Use:         m.Use,
		Drop:        m.Drop,
		Build:       m.Build,
	}
	// one-shot pulses: latch until the next tick consumes them.
	// Prefer the id form (a press repeated across packets only latches
	// once); fall back to the raw bool for older clients.
	if m.OI > 0 {
		if m.OI != c.orbID {
			c.orbID = m.OI
			c.pulseOrb = true
		}
	} else if m.O {
		c.pulseOrb = true
	}
	if m.FLI > 0 {
		if m.FLI != c.flashID {
			c.flashID = m.FLI
			c.pulseFlash = true
		}
	} else if m.FL {
		c.pulseFlash = true
	}
	if m.JPI > 0 {
		if m.JPI != c.jumpID {
			c.jumpID = m.JPI
			c.pulseJump = true
		}
	} else if m.JP {
		c.pulseJump = true
	}
	if m.DI > 0 {
		if m.DI != c.dropID {
			c.dropID = m.DI
			c.pulseDrop = true
		}
	} else if m.Drop {
		c.pulseDrop = true
	}
	if m.BI > 0 {
		if m.BI != c.buildID {
			c.buildID = m.BI
			c.pulseBuild = true
		}
	} else if m.Build {
		c.pulseBuild = true
	}
	if m.WI > 0 {
		if m.WI != c.weaponID {
			c.weaponID = m.WI
			c.pulseWeapon = m.WV
		}
	} else if m.W >= 0 {
		c.pulseWeapon = m.W
	}
	c.hasInput = true
}

// sendWelcome tells a client its id and the current mode.
func (s *Server) sendWelcome(c *client) {
	if c.binary {
		s.welcomeBuf = rr.EncodeWelcomePacket(s.welcomeBuf[:0], c.cid, s.game.Mode, s.cfg.TickRate)
		s.conn.WriteToUDP(s.welcomeBuf, c.addr)
		return
	}
	msg, _ := json.Marshal(map[string]any{"t": "welcome", "id": c.cid, "mode": s.game.Mode, "tickrate": s.cfg.TickRate})
	s.conn.WriteToUDP(msg, c.addr)
}

// removeClient drops a client and its actor immediately.
func (s *Server) removeClient(key string, c *client, why string) {
	s.game.RemoveActor(c.cid)
	delete(s.clients, key)
	delete(s.byAddr, c.addr.AddrPort())
	fmt.Printf("[-] %s %s (id=%d)\n", c.name, why, c.cid)
}

func (s *Server) step() {
	t0 := time.Now()
	dt := 1.0 / float64(s.cfg.TickRate)
	for key, c := range s.clients {
		if !c.away && time.Since(c.lastSeen) > 5*time.Second {
			// don't drop them: park the client so it can reconnect
			if c.actor != nil {
				c.frags = c.actor.Frags
				c.deaths = c.actor.Deaths
			}
			s.game.RemoveActor(c.cid)
			c.actor = nil
			c.away = true
			c.awayAt = time.Now()
			fmt.Printf("[-] %s timed out (id=%d) — holding slot\n", c.name, c.cid)
			continue
		}
		if c.away {
			if time.Since(c.awayAt) > 60*time.Second {
				s.removeClient(key, c, "gave up reconnecting")
			}
			continue
		}
		if c.actor != nil && c.actor.Alive && c.hasInput {
			in := c.input
			in.Orb = c.pulseOrb
			in.Flashlight = c.pulseFlash
			in.JumpPress = c.pulseJump
			in.Drop = c.pulseDrop
			in.Build = c.pulseBuild
			in.Weapon = -1
			if c.pulseWeapon >= 0 {
				in.Weapon = c.pulseWeapon
			}
			// consume the pulses: one press = one tick of effect
			c.pulseOrb, c.pulseFlash, c.pulseJump = false, false, false
			c.pulseDrop, c.pulseBuild = false, false
			c.pulseWeapon = -1
			// The client predicts its own shots (its cooldown gates them) and
			// reports each one by bumping the fire-aim id (fai), together with
			// the exact pitch/yaw it fired with. That is the authority for
			// when and where a human shot happens: fire exactly once per id,
			// using the client's aim — never the recoil-kicked angle, and
			// never a stale id from a previous shot.
			fireNow := false
			if c.fireAimID != c.fireAimUsed {
				c.fireAimUsed = c.fireAimID
				fireNow = true
			}
			if fireNow && !s.game.C4Locked(c.actor) {
				in.Fire = true
				in.Pitch = c.fireAimP
				in.Yaw = c.fireAimY
				// the client already gated this shot on its own cooldown; a
				// one-tick skew between the two clocks must not swallow it
				if c.actor.Cool[c.actor.Weapon] > 0 {
					c.actor.Cool[c.actor.Weapon] = 0
				}
			} else {
				in.Fire = false
			}
			restore := s.rewindFor(c, in.Fire)
			s.game.StepPlayer(c.actor, in, dt)
			restore()
		} else {
			// dead or not yet spawned: don't let a press fire on respawn
			c.pulseOrb, c.pulseFlash, c.pulseJump = false, false, false
			c.pulseDrop, c.pulseBuild = false, false
			c.pulseWeapon = -1
			// consume any fire-aim id so a shot predicted just before death
			// can't go off when the actor respawns
			c.fireAimUsed = c.fireAimID
		}
	}
	s.game.Update(dt)
	s.tick++
	s.recordHistory()
	ev := s.game.DrainEvents()
	if len(ev) > 0 {
		s.pendEv = append(s.pendEv, ev...)
	}
	snapEvery := s.cfg.TickRate / s.cfg.SnapRate
	if snapEvery < 1 {
		snapEvery = 1
	}
	if s.tick%uint64(snapEvery) == 0 {
		s.game.MakeSnapshotInto(&s.snapBuf, s.tick, s.pendEv)
		s.pendEv = nil
		s.broadcast(&s.snapBuf)
	}
	s.recordTickDur(time.Since(t0))
}

// recordTickDur keeps a rolling window of tick durations (ms) for `status`.
func (s *Server) recordTickDur(d time.Duration) {
	s.tickDur[s.tickDurI] = float64(d) / float64(time.Millisecond)
	s.tickDurI = (s.tickDurI + 1) % len(s.tickDur)
	if s.tickDurN < len(s.tickDur) {
		s.tickDurN++
	}
}

// tickPercentiles returns p50 and p99 tick duration in ms, plus the max.
func (s *Server) tickPercentiles() (p50, p99, max float64) {
	if s.tickDurN == 0 {
		return 0, 0, 0
	}
	v := make([]float64, s.tickDurN)
	copy(v, s.tickDur[:s.tickDurN])
	sort.Float64s(v)
	p50 = v[len(v)*50/100]
	p99 = v[(len(v)*99)/100]
	max = v[len(v)-1]
	return
}

// recordHistory stores the current actor positions for this tick.
func (s *Server) recordHistory() {
	f := histFrame{tick: s.tick, pos: make(map[int][3]float64, len(s.game.Actors))}
	for _, a := range s.game.Actors {
		f.pos[a.ID] = [3]float64{a.Pos.X, a.Pos.Y, a.Pos.Z}
	}
	s.hist[s.histIdx] = f
	s.histIdx = (s.histIdx + 1) % len(s.hist)
}

// rewindFor moves every other actor back to the position the shooter saw at
// its own perceived time (now - rtt/2 - one snapshot of interpolation), so a
// shot that looked like a hit on the client also counts on the server.
// Returns a restore func that puts everything back.
func (s *Server) rewindFor(c *client, firing bool) func() {
	noop := func() {}
	if !firing || c.actor == nil || !c.hasRTT {
		return noop
	}
	lag := c.rtt/2 + 1.0/float64(maxInt(s.cfg.SnapRate, 1))
	back := uint64(lag * float64(s.cfg.TickRate))
	if back < 1 {
		back = 1
	}
	if back >= uint64(len(s.hist)) {
		back = uint64(len(s.hist)) - 1
	}
	target := s.tick - back
	// find the newest frame at or before target
	var frame *histFrame
	for i := 0; i < len(s.hist); i++ {
		f := &s.hist[i]
		if f.pos == nil || f.tick == 0 {
			continue
		}
		if f.tick <= target && (frame == nil || f.tick > frame.tick) {
			frame = f
		}
	}
	if frame == nil {
		return noop
	}
	type saved struct {
		a  *rr.Actor
		px float64
		py float64
		pz float64
	}
	var sv []saved
	for _, a := range s.game.Actors {
		if a.ID == c.actor.ID {
			continue
		}
		p, ok := frame.pos[a.ID]
		if !ok {
			continue
		}
		sv = append(sv, saved{a, a.Pos.X, a.Pos.Y, a.Pos.Z})
		a.Pos = rr.V3(p[0], p[1], p[2])
	}
	return func() {
		for _, s := range sv {
			s.a.Pos = rr.V3(s.px, s.py, s.pz)
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func (s *Server) broadcast(snap *rr.Snapshot) {
	st := time.Now().UnixMilli()
	var jsn []byte
	var jerr error
	encodedBin := false
	for _, c := range s.clients {
		if !c.joined {
			continue
		}
		if c.binary {
			if !encodedBin {
				// one encode for every binary client
				s.snapWire = rr.EncodeSnapPacket(s.snapWire[:0], snap, st)
				encodedBin = true
			}
			s.conn.WriteToUDP(s.snapWire, c.addr)
			continue
		}
		if jsn == nil && jerr == nil {
			jsn, jerr = json.Marshal(map[string]any{"t": "snap", "snap": *snap, "st": st})
		}
		if jerr != nil {
			continue
		}
		s.conn.WriteToUDP(jsn, c.addr)
	}
}

func (s *Server) rebuild() {
	g := rr.NewGameWith(rr.Config{
		Mode:          modeFromString(s.cfg.Mode),
		Bots:          s.cfg.Bots,
		Difficulty:    diffFromString(s.cfg.Difficulty),
		FragLim:       s.cfg.FragLimit,
		Flashlight:    s.cfg.Flashlight,
		Darkness:      s.cfg.Darkness,
		Fog:           s.cfg.Fog,
		ClassMode:     s.cfg.ClassMode,
		Orb:           s.cfg.Orb,
		Lives:         s.cfg.Lives,
		NoNametags:    !s.cfg.Nametags,
		NoRegen:       !s.cfg.Regen,
		GrenadeType:   grenadeTypeFor(s.cfg.Grenade),
		CustomLoadout: s.cfg.Loadout,
		Map:           mapForMode(s.cfg.Map, modeFromString(s.cfg.Mode), rand.New(rand.NewSource(time.Now().UnixNano()))),
		BotTeams:      botTeamsFor(s.cfg.RedBots, s.cfg.BlueBots),
	}, rand.New(rand.NewSource(time.Now().UnixNano())))
	for _, c := range s.clients {
		if c.joined {
			c.actor = g.AddPlayerID(c.cid, c.name, c.team)
			c.actor.Collar = c.collar
			// class mode: everyone respawns to pick their class
			if g.ClassMode {
				g.RequireClassPick(c.actor)
			}
		}
	}
	s.game = g
	s.pendEv = nil
}

func main() {
	cfgName := flag.String("config", "default", "config name in configs/ (or a path to a .cfg)")
	port := flag.Int("port", 0, "override UDP port")
	webAddr := flag.String("web", "127.0.0.1:8081", "control panel listen address (empty disables)")
	flag.Parse()

	cfgPath, activeName := resolveConfig(*cfgName)
	cfg, err := loadConfig(cfgPath)
	if err != nil {
		fmt.Printf("no config %q — writing defaults to %s\n", activeName, cfgPath)
		cfg = defaultConfig()
		os.MkdirAll(filepath.Dir(cfgPath), 0755)
		cfg.Save(cfgPath)
	}
	if *port != 0 {
		cfg.Port = *port
	}
	if cfg.TickRate < 10 {
		cfg.TickRate = 60
	}
	if cfg.SnapRate < 1 {
		cfg.SnapRate = cfg.TickRate
	}
	if cfg.SnapRate > cfg.TickRate {
		cfg.SnapRate = cfg.TickRate
	}
	// Old configs shipped snaprate = 20, which is far too coarse for a
	// 60 Hz shooter: every shot, orb and hit event landed up to 50 ms late.
	// Lift those once and persist the new value.
	if cfg.SnapRate < 30 && cfg.TickRate >= 30 {
		fmt.Printf("[cfg] snaprate %d too coarse — raising to %d Hz\n", cfg.SnapRate, cfg.TickRate)
		cfg.SnapRate = cfg.TickRate
		if cfgPath != "" {
			cfg.Save(cfgPath)
		}
	}

	s := newServer(cfg, cfgPath)
	s.cfgName = activeName

	addr, err := net.ResolveUDPAddr("udp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		fmt.Println("bad address:", err)
		os.Exit(1)
	}
	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		fmt.Println("listen failed:", err)
		os.Exit(1)
	}
	// Bigger socket buffers: the kernel default (~212 KB) is smaller than a
	// burst of snapshots to 8 clients plus a 120 Hz input stream, and a drop
	// there is invisible to the game.
	_ = conn.SetReadBuffer(4 << 20)
	_ = conn.SetWriteBuffer(4 << 20)
	s.conn = conn
	defer conn.Close()

	go s.readLoop()
	go s.consoleLoop()
	if *webAddr != "" {
		if err := startWeb(s, *webAddr); err != nil {
			fmt.Printf("  control panel disabled: %v\n", err)
		}
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	fmt.Printf("==============================================\n")
	fmt.Printf("  %s\n", cfg.Hostname)
	fmt.Printf("  ratratrat server on udp :%d  (config: %s)\n", cfg.Port, activeName)
	fmt.Printf("  mode=%s  map=%s  bots=%d (%s)  fraglimit=%d  tick=%dHz snap=%dHz\n",
		cfg.Mode, mapForMode(cfg.Map, modeFromString(cfg.Mode), rand.New(rand.NewSource(1))), cfg.Bots, cfg.Difficulty, cfg.FragLimit, cfg.TickRate, cfg.SnapRate)
	fmt.Printf("  type 'help' for console commands\n")
	fmt.Printf("==============================================\n")

	ticker := time.NewTicker(time.Second / time.Duration(cfg.TickRate))
	defer ticker.Stop()

	for {
		select {
		case <-sig:
			fmt.Println("\nshutting down")
			close(s.quit)
			return
		case p := <-s.packets:
			s.handlePacket(p)
		case line := <-s.console:
			if s.handleConsole(line) {
				close(s.quit)
				return
			}
		case req := <-s.web:
			req.done <- req.fn()
		case <-ticker.C:
			// drain every packet that arrived since the last tick first so
			// the tick always sees the freshest input
			s.drainPackets()
			s.step()
		}
	}
}
