package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	rr "ratratrat"
)

//go:embed web_ui.html
var webPanelHTML string

// ---- web control panel ----
//
// A tiny HTTP server bound to localhost that mirrors the console: read the
// live state, drag players between teams, change the settings. Every state
// change is marshalled onto the server's own goroutine through s.web, so the
// sim is never touched from a handler goroutine.

// webReq is one unit of work for the game goroutine.
type webReq struct {
	fn   func() any
	done chan any
}

// doWeb runs fn on the server goroutine and returns its result (nil if the
// server is shutting down or busy for too long).
func (s *Server) doWeb(fn func() any) any {
	req := webReq{fn: fn, done: make(chan any, 1)}
	select {
	case s.web <- req:
	case <-s.quit:
		return nil
	case <-time.After(2 * time.Second):
		return nil
	}
	select {
	case v := <-req.done:
		return v
	case <-time.After(2 * time.Second):
		return nil
	}
}

// webPlayer is one row in the panel: a human or a bot.
type webPlayer struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Team   int     `json:"team"` // -1 = no team (bench)
	Bot    bool    `json:"bot"`
	Frags  int     `json:"frags"`
	Deaths int     `json:"deaths"`
	Alive  bool    `json:"alive"`
	RTT    float64 `json:"rtt"`
	Class  string  `json:"class"`
}

// webState is the JSON payload the panel polls.
type webState struct {
	Hostname   string      `json:"hostname"`
	Mode       string      `json:"mode"`
	ModeInt    int         `json:"modeInt"`
	Map        string      `json:"map"`
	Maps       []string    `json:"maps"`
	Bots       int         `json:"bots"`
	Difficulty string      `json:"difficulty"`
	FragLimit  int         `json:"fragLimit"`
	TickRate   int         `json:"tickRate"`
	SnapRate   int         `json:"snapRate"`
	Flashlight bool        `json:"flashlight"`
	Darkness   float64     `json:"darkness"`
	Fog        float64     `json:"fog"`
	Nametags   bool        `json:"nametags"`
	Regen      bool        `json:"regen"`
	ClassMode  bool        `json:"classMode"`
	Orb        bool        `json:"orb"`
	Lives      int         `json:"lives"`
	RedBots    int         `json:"redBots"`
	BlueBots   int         `json:"blueBots"`
	Scores     [2]int      `json:"scores"`
	TeamMode   bool        `json:"teamMode"`
	Players    []webPlayer `json:"players"`
	Uptime     float64     `json:"uptime"`
	TickP50    float64     `json:"tickP50"`
	TickP99    float64     `json:"tickP99"`
	Phase      string      `json:"phase"`
	Round      int         `json:"round"`
}

// buildWebState snapshots the server for the panel. Runs on the game goroutine.
func (s *Server) buildWebState() webState {
	g := s.game
	st := webState{
		Hostname:   s.cfg.Hostname,
		Mode:       modeToString(g.Mode),
		ModeInt:    g.Mode,
		Map:        g.MapName,
		Maps:       rr.MapsForMode(g.Mode),
		Bots:       s.cfg.Bots,
		Difficulty: diffToString(g.Difficulty),
		FragLimit:  g.FragLim,
		TickRate:   s.cfg.TickRate,
		SnapRate:   s.cfg.SnapRate,
		Flashlight: s.cfg.Flashlight,
		Darkness:   s.cfg.Darkness,
		Fog:        s.cfg.Fog,
		Nametags:   s.cfg.Nametags,
		Regen:      s.cfg.Regen,
		ClassMode:  s.cfg.ClassMode,
		Orb:        s.cfg.Orb,
		Lives:      s.cfg.Lives,
		RedBots:    s.cfg.RedBots,
		BlueBots:   s.cfg.BlueBots,
		Scores:     g.Scores,
		TeamMode:   rr.IsTeamMode(g.Mode),
		Uptime:     time.Since(s.started).Seconds(),
	}
	if p50, p99, _ := s.tickPercentiles(); p50 > 0 {
		st.TickP50, st.TickP99 = p50, p99
	}
	if g.Mode == rr.MODE_DEFUSE {
		st.Round = g.Def.Round
		switch g.Def.Phase {
		case rr.DEF_FREEZE:
			st.Phase = "freeze"
		case rr.DEF_LIVE:
			st.Phase = "live"
		case rr.DEF_OVER:
			st.Phase = "over"
		}
	}

	// humans first, then bots, so the panel reads naturally
	seen := map[int]bool{}
	for _, c := range s.clients {
		if !c.joined {
			continue
		}
		p := webPlayer{ID: c.cid, Name: c.name, Team: c.team, RTT: c.rtt}
		if c.actor != nil {
			p.Team = c.actor.Team
			p.Frags = c.actor.Frags
			p.Deaths = c.actor.Deaths
			p.Alive = c.actor.Alive
			p.Class = g.ClassDefAt(c.actor.Class).Name
		}
		st.Players = append(st.Players, p)
		seen[c.cid] = true
	}
	for _, a := range g.Actors {
		if !a.IsBot || seen[a.ID] {
			continue
		}
		st.Players = append(st.Players, webPlayer{
			ID: a.ID, Name: a.Name, Team: a.Team, Bot: true,
			Frags: a.Frags, Deaths: a.Deaths, Alive: a.Alive,
			Class: g.ClassDefAt(a.Class).Name,
		})
	}
	return st
}

// webSetTeam moves a player (human or bot) to a team.
func (s *Server) webSetTeam(id, team int) bool {
	g := s.game
	if !rr.IsTeamMode(g.Mode) {
		return false
	}
	if team != 0 && team != 1 {
		return false
	}
	if c := s.clientByID(id); c != nil {
		c.team = team
	}
	ok := g.SetTeam(id, team)
	if ok {
		fmt.Printf("[web] moved id %d to team %d\n", id, team)
	}
	return ok
}

// webSettings is the partial settings payload from the panel.
type webSettings struct {
	Mode       *string  `json:"mode"`
	Map        *string  `json:"map"`
	Bots       *int     `json:"bots"`
	Difficulty *string  `json:"difficulty"`
	FragLimit  *int     `json:"fragLimit"`
	Flashlight *bool    `json:"flashlight"`
	Darkness   *float64 `json:"darkness"`
	Fog        *float64 `json:"fog"`
	Nametags   *bool    `json:"nametags"`
	Regen      *bool    `json:"regen"`
	ClassMode  *bool    `json:"classMode"`
	Orb        *bool    `json:"orb"`
	Lives      *int     `json:"lives"`
	RedBots    *int     `json:"redBots"`
	BlueBots   *int     `json:"blueBots"`
	Hostname   *string  `json:"hostname"`
}

// webApply applies a partial settings change and rebuilds the round.
func (s *Server) webApply(ws webSettings) {
	c := &s.cfg
	rebuild := false
	if ws.Mode != nil {
		m := strings.ToLower(*ws.Mode)
		if m == "dm" || m == "ctf" || m == "waves" || m == "tdm" || m == "defuse" {
			c.Mode = m
			// each mode's win target means something different
			switch m {
			case "defuse":
				if c.FragLimit == 15 {
					c.FragLimit = 8
				}
			case "ctf":
				if c.FragLimit == 15 {
					c.FragLimit = 5
				}
			default:
				if c.FragLimit == 8 || c.FragLimit == 5 {
					c.FragLimit = 15
				}
			}
			rebuild = true
		}
	}
	if ws.Map != nil {
		c.Map = *ws.Map
		rebuild = true
	}
	if ws.Bots != nil && *ws.Bots >= 0 && *ws.Bots <= 32 {
		c.Bots = *ws.Bots
		rebuild = true
	}
	if ws.Difficulty != nil {
		d := strings.ToLower(*ws.Difficulty)
		if d == "easy" || d == "normal" || d == "hard" {
			c.Difficulty = d
			rebuild = true
		}
	}
	if ws.FragLimit != nil && *ws.FragLimit > 0 && *ws.FragLimit <= 100 {
		c.FragLimit = *ws.FragLimit
		rebuild = true
	}
	if ws.Flashlight != nil {
		c.Flashlight = *ws.Flashlight
		rebuild = true
	}
	if ws.Darkness != nil {
		c.Darkness = clampF(*ws.Darkness, 0, 1)
		rebuild = true
	}
	if ws.Fog != nil {
		c.Fog = clampF(*ws.Fog, 0, 1)
		rebuild = true
	}
	if ws.Nametags != nil {
		c.Nametags = *ws.Nametags
		rebuild = true
	}
	if ws.Regen != nil {
		c.Regen = *ws.Regen
		rebuild = true
	}
	if ws.ClassMode != nil {
		c.ClassMode = *ws.ClassMode
		rebuild = true
	}
	if ws.Orb != nil {
		c.Orb = *ws.Orb
		rebuild = true
	}
	if ws.Lives != nil && *ws.Lives >= 0 && *ws.Lives <= 50 {
		c.Lives = *ws.Lives
		rebuild = true
	}
	if ws.RedBots != nil && *ws.RedBots >= -1 && *ws.RedBots <= 32 {
		c.RedBots = *ws.RedBots
		rebuild = true
	}
	if ws.BlueBots != nil && *ws.BlueBots >= -1 && *ws.BlueBots <= 32 {
		c.BlueBots = *ws.BlueBots
		rebuild = true
	}
	if ws.Hostname != nil && strings.TrimSpace(*ws.Hostname) != "" {
		c.Hostname = strings.TrimSpace(*ws.Hostname)
	}
	if rebuild {
		s.rebuild()
	}
	if s.cfgPath != "" {
		s.cfg.Save(s.cfgPath)
	}
}

func clampF(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// webMux builds the control panel routes. Split out so tests can drive it
// with httptest without binding a port.
func webMux(s *Server) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(webPanelHTML))
	})
	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		v := s.doWeb(func() any { return s.buildWebState() })
		writeJSON(w, v)
	})
	mux.HandleFunc("/api/team", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		var req struct {
			ID   int `json:"id"`
			Team int `json:"team"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		ok := s.doWeb(func() any { return s.webSetTeam(req.ID, req.Team) })
		b, _ := ok.(bool)
		writeJSON(w, map[string]any{"ok": b})
	})
	mux.HandleFunc("/api/settings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		var ws webSettings
		if err := json.NewDecoder(r.Body).Decode(&ws); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		s.doWeb(func() any { s.webApply(ws); return nil })
		writeJSON(w, map[string]any{"ok": true})
	})
	mux.HandleFunc("/api/command", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "POST only", 405)
			return
		}
		var req struct {
			Line string `json:"line"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "bad json", 400)
			return
		}
		line := strings.TrimSpace(req.Line)
		bad := strings.HasPrefix(line, "quit") || strings.HasPrefix(line, "exit") || strings.HasPrefix(line, "stop")
		if line != "" && !bad {
			s.doWeb(func() any { s.handleConsole(line); return nil })
		}
		writeJSON(w, map[string]any{"ok": line != "" && !bad})
	})

	return mux
}

// startWeb runs the control panel HTTP server on addr (localhost only).
func startWeb(s *Server, addr string) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: webMux(s), ReadHeaderTimeout: 5 * time.Second}
	go srv.Serve(ln)
	fmt.Printf("  control panel: http://%s\n", ln.Addr().String())
	return nil
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}
