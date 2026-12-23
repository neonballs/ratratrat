package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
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
	quit    chan struct{}
	pendEv  []rr.Event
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
	GT     int     `json:"gt"`
	JP     bool    `json:"jp"`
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
		packets: make(chan packet, 1024),
		console: make(chan string, 32),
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
		cp := make([]byte, n)
		copy(cp, buf[:n])
		select {
		case s.packets <- packet{addr, cp}:
		default:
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
	key := p.addr.String()
	c := s.clients[key]
	var head struct {
		T string `json:"t"`
	}
	if err := json.Unmarshal(p.data, &head); err != nil {
		return
	}
	switch head.T {
	case "join":
		var j struct {
			Name   string `json:"name"`
			Team   int    `json:"team"`
			Collar [3]int `json:"collar"`
		}
		json.Unmarshal(p.data, &j)
		if c == nil {
			c = &client{addr: p.addr, cid: s.nextCID, name: sanitizeName(j.Name), team: j.Team}
			s.nextCID++
			s.clients[key] = c
			fmt.Printf("[+] %s joined  id=%d  %s\n", c.name, c.cid, key)
		}
		c.lastSeen = time.Now()
		if j.Collar != [3]int{} {
			c.collar = [3]byte{byte(j.Collar[0]), byte(j.Collar[1]), byte(j.Collar[2])}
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
		s.sendWelcome(c)
	case "leave":
		if c != nil {
			s.removeClient(key, c, "left")
		}

	case "input":
		if c == nil || !c.joined {
			return
		}
		var m inputMsg
		if err := json.Unmarshal(p.data, &m); err != nil {
			return
		}
		c.lastSeen = time.Now()
		if c.away {
			// packet arrived again after a timeout: bring the player back
			c.away = false
			c.actor = s.game.AddPlayerID(c.cid, c.name, c.team)
			c.actor.Collar = c.collar
			c.actor.Frags = c.frags
			c.actor.Deaths = c.deaths
			fmt.Printf("[~] %s reconnected (id=%d)\n", c.name, c.cid)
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
		c.input = rr.Input{
			Yaw: m.Yaw, Pitch: m.Pitch, WishX: m.WX, WishY: m.WY,
			Jump: m.J, Dash: m.D, Fire: m.F, Orb: m.O, Grenade: m.G, Weapon: m.W, Flashlight: m.FL,
			Slide:       m.Slide,
			GrenadeType: m.GT,
			JumpPress:   m.JP,
		}
		c.hasInput = true
	}
}

// sendWelcome tells a client its id and the current mode.
func (s *Server) sendWelcome(c *client) {
	msg, _ := json.Marshal(map[string]any{"t": "welcome", "id": c.cid, "mode": s.game.Mode})
	s.conn.WriteToUDP(msg, c.addr)
}

// removeClient drops a client and its actor immediately.
func (s *Server) removeClient(key string, c *client, why string) {
	s.game.RemoveActor(c.cid)
	delete(s.clients, key)
	fmt.Printf("[-] %s %s (id=%d)\n", c.name, why, c.cid)
}

func (s *Server) step() {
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
			s.game.StepPlayer(c.actor, c.input, dt)
		}
	}
	s.game.Update(dt)
	s.tick++
	ev := s.game.DrainEvents()
	if len(ev) > 0 {
		s.pendEv = append(s.pendEv, ev...)
	}
	snapEvery := s.cfg.TickRate / s.cfg.SnapRate
	if snapEvery < 1 {
		snapEvery = 1
	}
	if s.tick%uint64(snapEvery) == 0 {
		snap := s.game.MakeSnapshot(s.tick, s.pendEv)
		s.pendEv = nil
		s.broadcast(snap)
	}
}

func (s *Server) broadcast(snap rr.Snapshot) {
	msg, err := json.Marshal(map[string]any{"t": "snap", "snap": snap})
	if err != nil {
		return
	}
	for _, c := range s.clients {
		if c.joined {
			s.conn.WriteToUDP(msg, c.addr)
		}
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
		cfg.SnapRate = 20
	}
	if cfg.SnapRate > cfg.TickRate {
		cfg.SnapRate = cfg.TickRate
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
	s.conn = conn
	defer conn.Close()

	go s.readLoop()
	go s.consoleLoop()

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
		case <-ticker.C:
			s.step()
		}
	}
}
