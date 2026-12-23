package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	rr "ratratrat"
)

// defusePhaseName names a defuse round phase for the console.
func defusePhaseName(p int) string {
	switch p {
	case rr.DEF_FREEZE:
		return "freeze"
	case rr.DEF_LIVE:
		return "live"
	case rr.DEF_OVER:
		return "over"
	}
	return "?"
}

func (s *Server) handleConsole(line string) bool {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return false
	}
	cmd := strings.ToLower(fields[0])
	args := fields[1:]

	switch cmd {
	case "help", "?":
		fmt.Print(`commands:
  status                       show server + game state
  players                      list connected players
  mode <dm|ctf|waves|tdm|defuse>   change game mode (restarts the round)
  bots add <n> [easy|normal|hard]   add bots (optionally set difficulty)
  bots del <n>                 remove <n> bots
  bots clear                   remove all bots
  bots diff <easy|normal|hard> set bot difficulty
  bots list                    list bots
  team <id> <red|blue|auto>    move a player/bot to a team (ctf)
  kick <id>                    disconnect a player
  fraglimit <n>                set deathmatch frag limit
  map <name|random|default>    set the map (restarts the round)
  maps [mode]                  list maps for a mode (or all)
  nametags <on|off>            show name tags above players (live)
  regen <on|off>               health regeneration (live)
  grenade <any|frag|sticky|molotov|c4|flash|smoke>  force the grenade type
  loadout <ids|standard>       custom loadout, e.g. "0,1,2,3" (restarts round)
  teambots <red> <blue>        set bot counts per team (team modes; restarts round)
  loadout show                 list weapon ids and the current loadout
  classmode <on|off>           class mode modifier (restarts round)
  orb <on|off>                 jump orb ability (off by default)
  lives <n>                    limited lives in DM/TDM (0 = unlimited)
  flashlight <on|off>          flashlight mode for everyone
  darkness <0..1>              how dark the map lighting is
  fog <0..1>                   fog density
  say <text>                   broadcast a message to players
  config                       show current config
  configs                      list saved configs
  config load <name>           load a saved config (restarts the round)
  config save <name>           save the current config under <name>
  config new <name>            create a new config from defaults and switch to it
  config del <name>            delete a saved config
  savecfg                      write current config to its file
  quit                         stop the server
`)

	case "status":
		humans, bots := 0, 0
		for _, a := range s.game.Actors {
			if a.IsBot {
				bots++
			} else {
				humans++
			}
		}
		fmt.Printf("hostname   : %s\n", s.cfg.Hostname)
		fmt.Printf("udp port   : %d\n", s.cfg.Port)
		fmt.Printf("uptime     : %s\n", time.Since(s.started).Round(time.Second))
		fmt.Printf("mode       : %s\n", modeToString(s.game.Mode))
		fmt.Printf("map        : %s\n", s.game.MapName)
		fmt.Printf("difficulty : %s\n", diffToString(s.game.Difficulty))
		fmt.Printf("fraglimit  : %d\n", s.game.FragLim)
		fmt.Printf("players    : %d human, %d bots\n", humans, bots)
		fmt.Printf("tick       : %d (%.1f Hz)\n", s.tick, float64(s.cfg.TickRate))
		if p50, p99, mx := s.tickPercentiles(); p50 > 0 || p99 > 0 {
			budget := 1000.0 / float64(s.cfg.TickRate)
			fmt.Printf("tick cost  : p50 %.2f ms  p99 %.2f ms  max %.2f ms  (budget %.2f ms)\n", p50, p99, mx, budget)
		}
		bin, leg := 0, 0
		for _, c := range s.clients {
			if c.binary {
				bin++
			} else {
				leg++
			}
		}
		fmt.Printf("wire       : %d binary, %d legacy JSON\n", bin, leg)
		fmt.Printf("packets    : %d received, %d dropped (queue full)\n", s.rxPkts.Load(), s.dropped.Load())
		if s.game.Mode == rr.MODE_CTF {
			fmt.Printf("score      : red %d - blue %d\n", s.game.Scores[0], s.game.Scores[1])
		}
		if s.game.Mode == rr.MODE_WAVES {
			fmt.Printf("wave       : %d\n", s.game.Wave)
		}
		if s.game.Mode == rr.MODE_DEFUSE {
			d := &s.game.Def
			fmt.Printf("round      : %d  phase %s  (round wins: attack %d - defend %d)\n",
				d.Round, defusePhaseName(d.Phase), s.game.Scores[0], s.game.Scores[1])
			bs := []string{"carried", "dropped", "PLANTED", "defused", "exploded"}
			st := "?"
			if d.Bomb.State >= 0 && d.Bomb.State < len(bs) {
				st = bs[d.Bomb.State]
			}
			if d.Bomb.State == rr.BOMB_PLANTED {
				fmt.Printf("bomb       : %s at site %c, fuse %.1fs\n", st, 'A'+rune(d.Bomb.Site), d.Bomb.Fuse)
			} else {
				fmt.Printf("bomb       : %s, %.0fs on the round clock\n", st, d.RoundT)
			}
		}

	case "players", "list":
		fmt.Printf("connected players (%d):\n", len(s.clients))
		for _, c := range s.clients {
			team := "-"
			if c.team == 0 {
				team = "red"
			} else if c.team == 1 {
				team = "blue"
			}
			frags, deaths := 0, 0
			if c.actor != nil {
				frags, deaths = c.actor.Frags, c.actor.Deaths
			}
			fmt.Printf("  id=%-5d %-14s team=%-4s frags=%d deaths=%d  %s\n",
				c.cid, c.name, team, frags, deaths, c.addr.String())
		}

	case "mode":
		if len(args) == 0 {
			fmt.Printf("mode is %s (use: mode dm|ctf|waves|tdm|defuse)\n", modeToString(s.game.Mode))
			return false
		}
		m := strings.ToLower(args[0])
		if m != "dm" && m != "ctf" && m != "waves" && m != "tdm" && m != "defuse" {
			fmt.Println("usage: mode <dm|ctf|waves|tdm|defuse>")
			return false
		}
		s.cfg.Mode = m
		// each mode's win target means something different: swap the DM
		// default for the mode's own when the admin has not set one
		switch m {
		case "defuse":
			if s.cfg.FragLimit == 15 {
				s.cfg.FragLimit = 8
			}
		case "ctf":
			if s.cfg.FragLimit == 15 {
				s.cfg.FragLimit = 5
			}
		default:
			if s.cfg.FragLimit == 8 || s.cfg.FragLimit == 5 {
				s.cfg.FragLimit = 15
			}
		}
		s.rebuild()
		fmt.Printf("mode changed to %s — round restarted\n", m)
		s.game.Say("MODE: " + strings.ToUpper(m))

	case "bots":
		s.consoleBots(args)

	case "team":
		if len(args) < 2 {
			fmt.Println("usage: team <id> <red|blue|auto>")
			return false
		}
		id, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Println("bad id")
			return false
		}
		team := -1
		switch strings.ToLower(args[1]) {
		case "red":
			team = 0
		case "blue":
			team = 1
		case "auto":
			team = -1
		default:
			fmt.Println("usage: team <id> <red|blue|auto>")
			return false
		}
		if c := s.clientByID(id); c != nil {
			c.team = team
		}
		if s.game.SetTeam(id, team) {
			fmt.Printf("moved id %d to team %s\n", id, args[1])
		} else {
			fmt.Println("could not set team (ctf mode only)")
		}

	case "kick":
		if len(args) < 1 {
			fmt.Println("usage: kick <id>")
			return false
		}
		id, _ := strconv.Atoi(args[0])
		for key, c := range s.clients {
			if c.cid == id {
				s.game.RemoveActor(c.cid)
				delete(s.clients, key)
				fmt.Printf("kicked %s (id %d)\n", c.name, c.cid)
				return false
			}
		}
		fmt.Println("no such player")

	case "teambots":
		if len(args) < 2 {
			fmt.Printf("teambots red=%d blue=%d\n", s.cfg.RedBots, s.cfg.BlueBots)
			return false
		}
		r, err1 := strconv.Atoi(args[0])
		b, err2 := strconv.Atoi(args[1])
		if err1 != nil || err2 != nil || r < 0 || b < 0 {
			fmt.Println("usage: teambots <red> <blue>")
			return false
		}
		s.cfg.RedBots = r
		s.cfg.BlueBots = b
		s.cfg.Bots = r + b
		s.rebuild()
		fmt.Printf("teambots red=%d blue=%d — round restarted\n", r, b)

	case "grenade":
		if len(args) < 1 {
			fmt.Printf("grenade = %s\n", s.cfg.Grenade)
			return false
		}
		v := strings.ToLower(args[0])
		if v != "any" && v != "frag" && v != "sticky" && v != "molotov" && v != "c4" && v != "flash" && v != "smoke" {
			fmt.Println("usage: grenade <any|frag|sticky|molotov|c4|flash|smoke>")
			return false
		}
		s.cfg.Grenade = v
		s.rebuild()
		fmt.Printf("grenade %s — round restarted\n", v)

	case "loadout":
		if len(args) < 1 || strings.ToLower(args[0]) == "show" {
			if len(s.cfg.Loadout) == 0 {
				fmt.Println("loadout: standard (0,1,2,3)")
			} else {
				fmt.Printf("loadout: %v\n", s.cfg.Loadout)
			}
			fmt.Println("weapon ids: 0 KNIFE 1 INSTAGIB 2 SHOTGUN 3 MGUN 4 DBARREL 5 ROCKET 6 BOW 7 AR 8 KNIVES 9 STICKY 10 MOLOTOV")
			return false
		}
		raw := strings.Join(args, "")
		if strings.ToLower(raw) == "standard" || strings.ToLower(raw) == "default" {
			s.cfg.Loadout = nil
			s.rebuild()
			fmt.Println("loadout reset to standard — round restarted")
			return false
		}
		ids := parseLoadout(raw)
		if ids == nil {
			fmt.Println("bad loadout; usage: loadout 0,1,2,3   (or loadout standard)")
			return false
		}
		s.cfg.Loadout = ids
		s.rebuild()
		fmt.Printf("loadout %v — round restarted\n", ids)

	case "regen":
		if len(args) < 1 {
			fmt.Printf("regen is %v\n", s.cfg.Regen)
			return false
		}
		v := strings.ToLower(args[0])
		on := !(v == "off" || v == "0" || v == "false" || v == "no")
		s.cfg.Regen = on
		s.game.NoRegen = !on
		fmt.Printf("regen %s\n", map[bool]string{true: "on", false: "off"}[on])

	case "map":
		if len(args) < 1 {
			fmt.Printf("map = %q (current: %s)\n", s.cfg.Map, s.game.MapName)
			return false
		}
		v := strings.ToLower(args[0])
		if v != "default" && v != "random" && rr.MapByName(v) == nil {
			fmt.Printf("unknown map %q — try 'maps'\n", v)
			return false
		}
		if v == "default" {
			v = ""
		}
		s.cfg.Map = v
		s.rebuild()
		fmt.Printf("map %s -> %s — round restarted\n", args[0], s.game.MapName)

	case "maps":
		mode := -1
		if len(args) >= 1 {
			switch strings.ToLower(args[0]) {
			case "dm":
				mode = rr.MODE_DM
			case "ctf":
				mode = rr.MODE_CTF
			case "waves":
				mode = rr.MODE_WAVES
			case "tdm":
				mode = rr.MODE_TDM
			case "defuse":
				mode = rr.MODE_DEFUSE
			default:
				fmt.Println("usage: maps [dm|ctf|waves|tdm|defuse]")
				return false
			}
		}
		for _, mi := range rr.Maps {
			if mode >= 0 && mi.Mode != mode {
				continue
			}
			mark := "  "
			if mi.Name == s.game.MapName {
				mark = "* "
			}
			fmt.Printf("  %s%-14s %s\n", mark, mi.Name, modeToString(mi.Mode))
		}

	case "nametags":
		if len(args) < 1 {
			fmt.Printf("nametags is %v\n", s.cfg.Nametags)
			return false
		}
		v := strings.ToLower(args[0])
		on := !(v == "off" || v == "0" || v == "false" || v == "no")
		s.cfg.Nametags = on
		s.game.Nametags = on
		fmt.Printf("nametags %s\n", map[bool]string{true: "on", false: "off"}[on])

	case "classmode":
		if len(args) < 1 {
			fmt.Printf("class mode is %v\n", s.cfg.ClassMode)
			return false
		}
		v := strings.ToLower(args[0])
		on := v == "on" || v == "1" || v == "true"
		s.cfg.ClassMode = on
		s.rebuild()
		fmt.Printf("class mode %s — round restarted\n", map[bool]string{true: "on", false: "off"}[on])

	case "lives":
		if len(args) < 1 {
			fmt.Printf("lives is %d (0 = unlimited)\n", s.cfg.Lives)
			return false
		}
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 0 || n > 50 {
			fmt.Println("usage: lives <0-50> (0 = unlimited)")
			return false
		}
		s.cfg.Lives = n
		s.rebuild()
		fmt.Printf("lives set to %d — round restarted\n", n)

	case "orb":
		if len(args) < 1 {
			fmt.Printf("orb is %v\n", s.cfg.Orb)
			return false
		}
		v := strings.ToLower(args[0])
		on := v == "on" || v == "1" || v == "true"
		s.cfg.Orb = on
		s.rebuild()
		fmt.Printf("orb %s — round restarted\n", map[bool]string{true: "on", false: "off"}[on])

	case "flashlight":
		if len(args) < 1 {
			fmt.Printf("flashlight mode is %v\n", s.cfg.Flashlight)
			return false
		}
		v := strings.ToLower(args[0])
		on := v == "on" || v == "1" || v == "true"
		s.cfg.Flashlight = on
		s.rebuild()
		fmt.Printf("flashlight mode %s — round restarted\n", map[bool]string{true: "on", false: "off"}[on])

	case "darkness":
		if len(args) < 1 {
			fmt.Printf("darkness is %.2f\n", s.cfg.Darkness)
			return false
		}
		f, err := strconv.ParseFloat(args[0], 64)
		if err != nil {
			fmt.Println("usage: darkness <0..1>")
			return false
		}
		if f < 0 {
			f = 0
		}
		if f > 1 {
			f = 1
		}
		s.cfg.Darkness = f
		s.game.Darkness = f
		fmt.Printf("darkness set to %.2f\n", f)

	case "fog":
		if len(args) < 1 {
			fmt.Printf("fog is %.2f\n", s.cfg.Fog)
			return false
		}
		f, err := strconv.ParseFloat(args[0], 64)
		if err != nil {
			fmt.Println("usage: fog <0..1>")
			return false
		}
		if f < 0 {
			f = 0
		}
		if f > 1 {
			f = 1
		}
		s.cfg.Fog = f
		s.game.Fog = f
		fmt.Printf("fog set to %.2f\n", f)

	case "fraglimit":
		if len(args) < 1 {
			fmt.Printf("fraglimit is %d\n", s.game.FragLim)
			return false
		}
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 1 {
			fmt.Println("usage: fraglimit <n>")
			return false
		}
		s.cfg.FragLimit = n
		s.game.FragLim = n
		fmt.Printf("fraglimit set to %d\n", n)

	case "say":
		msg := strings.TrimSpace(strings.TrimPrefix(line, cmd))
		if msg == "" {
			fmt.Println("usage: say <text>")
			return false
		}
		s.game.Say(msg)
		fmt.Println("say:", msg)

	case "configs":
		names := listConfigs()
		if len(names) == 0 {
			fmt.Println("no saved configs (use: config save <name>)")
			return false
		}
		fmt.Printf("saved configs in %s/ (active: %s):\n", configsDir, s.cfgName)
		for _, n := range names {
			mark := "  "
			if n == s.cfgName {
				mark = "* "
			}
			fmt.Printf("  %s%s\n", mark, n)
		}

	case "config":
		if len(args) > 0 {
			s.consoleConfig(args)
			return false
		}
		fmt.Printf("port       = %d\nmode       = %s\nbots       = %d\ndifficulty = %s\nfraglimit  = %d\ntickrate   = %d\nsnaprate   = %d\nhostname   = %s\n",
			s.cfg.Port, s.cfg.Mode, s.cfg.Bots, s.cfg.Difficulty, s.cfg.FragLimit, s.cfg.TickRate, s.cfg.SnapRate, s.cfg.Hostname)
		fmt.Printf("flashlight = %v\ndarkness   = %.2f\nfog        = %.2f\nnametags   = %v\nclassmode  = %v\norb        = %v\nlives      = %d\nregen      = %v\nmap        = %s (now: %s)\ngrenade    = %s\nloadout    = %v\nredbots    = %d\nbluebots   = %d\n", s.cfg.Flashlight, s.cfg.Darkness, s.cfg.Fog, s.cfg.Nametags, s.cfg.ClassMode, s.cfg.Orb, s.cfg.Lives, s.cfg.Regen, s.cfg.Map, s.game.MapName, s.cfg.Grenade, s.cfg.Loadout, s.cfg.RedBots, s.cfg.BlueBots)
		fmt.Printf("name       = %s (%s)\n", s.cfgName, s.cfgPath)

	case "savecfg":
		if err := s.cfg.Save(s.cfgPath); err != nil {
			fmt.Println("save failed:", err)
		} else {
			fmt.Println("saved to", s.cfgPath)
		}

	case "quit", "exit", "stop":
		return true

	default:
		fmt.Printf("unknown command %q — type 'help'\n", cmd)
	}
	return false
}

func (s *Server) clientByID(id int) *client {
	for _, c := range s.clients {
		if c.cid == id {
			return c
		}
	}
	return nil
}

func (s *Server) consoleBots(args []string) {
	if len(args) == 0 {
		fmt.Println("usage: bots add <n> [easy|normal|hard] | del <n> | clear | diff <d> | list")
		return
	}
	switch strings.ToLower(args[0]) {
	case "add":
		n := 1
		if len(args) >= 2 {
			if v, err := strconv.Atoi(args[1]); err == nil {
				n = v
			}
		}
		if len(args) >= 3 {
			d := strings.ToLower(args[2])
			if d == "easy" || d == "normal" || d == "hard" {
				s.cfg.Difficulty = d
				s.game.SetDifficulty(diffFromString(d))
			}
		}
		if n < 1 {
			fmt.Println("usage: bots add <n> [easy|normal|hard]")
			return
		}
		for i := 0; i < n; i++ {
			s.game.AddBot(-1)
		}
		s.cfg.Bots += n
		fmt.Printf("added %d bot(s), now %d (%s)\n", n, s.cfg.Bots, s.cfg.Difficulty)

	case "del", "remove":
		n := 1
		if len(args) >= 2 {
			if v, err := strconv.Atoi(args[1]); err == nil {
				n = v
			}
		}
		removed := s.game.RemoveBots(n)
		s.cfg.Bots -= removed
		if s.cfg.Bots < 0 {
			s.cfg.Bots = 0
		}
		fmt.Printf("removed %d bot(s), now %d\n", removed, s.cfg.Bots)

	case "clear":
		removed := s.game.RemoveBots(-1)
		s.cfg.Bots = 0
		fmt.Printf("removed %d bot(s), now 0\n", removed)

	case "diff", "difficulty":
		if len(args) < 2 {
			fmt.Printf("difficulty is %s\n", diffToString(s.game.Difficulty))
			return
		}
		d := strings.ToLower(args[1])
		if d != "easy" && d != "normal" && d != "hard" {
			fmt.Println("usage: bots diff <easy|normal|hard>")
			return
		}
		s.cfg.Difficulty = d
		s.game.SetDifficulty(diffFromString(d))
		fmt.Printf("difficulty set to %s\n", d)

	case "list":
		n := 0
		for _, a := range s.game.Actors {
			if a.IsBot {
				fmt.Printf("  id=%-4d %-10s frags=%d deaths=%d\n", a.ID, a.Name, a.Frags, a.Deaths)
				n++
			}
		}
		fmt.Printf("%d bot(s), difficulty %s\n", n, diffToString(s.game.Difficulty))

	default:
		fmt.Println("usage: bots add <n> [easy|normal|hard] | del <n> | clear | diff <d> | list")
	}
}

// consoleConfig handles "config load|save|new|del <name>".
func (s *Server) consoleConfig(args []string) {
	sub := strings.ToLower(args[0])
	if sub == "list" || sub == "ls" {
		s.handleConsole("configs")
		return
	}
	if len(args) < 2 {
		fmt.Println("usage: config load <name> | save <name> | new <name> | del <name>")
		return
	}
	name := args[1]
	if !configNameOK(name) {
		fmt.Println("bad name: use letters, digits, - and _")
		return
	}
	switch sub {
	case "load":
		p := configPathFor(name)
		cfg, err := loadConfig(p)
		if err != nil {
			fmt.Printf("no config %q\n", name)
			return
		}
		s.cfg = cfg
		s.cfgPath = p
		s.cfgName = name
		s.rebuild()
		fmt.Printf("loaded config %q — round restarted\n", name)

	case "save":
		if err := s.cfg.Save(configPathFor(name)); err != nil {
			fmt.Println("save failed:", err)
			return
		}
		s.cfgName = name
		s.cfgPath = configPathFor(name)
		fmt.Printf("saved config %q\n", name)

	case "new":
		p := configPathFor(name)
		if _, err := os.Stat(p); err == nil {
			fmt.Printf("config %q already exists (use: config load %s)\n", name, name)
			return
		}
		cfg := defaultConfig()
		os.MkdirAll(configsDir, 0755)
		if err := cfg.Save(p); err != nil {
			fmt.Println("save failed:", err)
			return
		}
		s.cfg = cfg
		s.cfgPath = p
		s.cfgName = name
		s.rebuild()
		fmt.Printf("created config %q with defaults — round restarted\n", name)

	case "del", "delete", "rm":
		if name == s.cfgName {
			fmt.Println("cannot delete the active config")
			return
		}
		if err := os.Remove(configPathFor(name)); err != nil {
			fmt.Printf("no config %q\n", name)
			return
		}
		fmt.Printf("deleted config %q\n", name)

	default:
		fmt.Println("usage: config load <name> | save <name> | new <name> | del <name>")
	}
}
