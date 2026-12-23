package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	rr "ratratrat"
)

type Config struct {
	Port       int
	Mode       string
	Bots       int
	Difficulty string
	FragLimit  int
	TickRate   int
	SnapRate   int
	Hostname   string
	Flashlight bool
	Darkness   float64
	Fog        float64
	ClassMode  bool
	Orb        bool // jump orb ability (off by default)
	Lives      int  // limited lives in DM/TDM (0 = unlimited)
	Nametags   bool
	Regen      bool
	Map        string // map id ("random" = pick a random map for the mode)
	RedBots    int    // explicit red-team bot count (team modes); -1 = use bots balanced
	BlueBots   int    // explicit blue-team bot count
	Grenade    string // "any" | "frag" | "sticky" | "molotov"
	Loadout    []int  // custom loadout (weapon ids); empty = standard
}

func defaultConfig() Config {
	return Config{
		Port:       27656,
		Mode:       "dm",
		Bots:       7,
		Difficulty: "normal",
		FragLimit:  15,
		TickRate:   60,
		SnapRate:   60,
		Hostname:   "ratratrat server",
		Flashlight: false,
		Darkness:   0,
		Fog:        0,
		Nametags:   true,
		Regen:      true,
		Map:        "",
		RedBots:    -1,
		BlueBots:   -1,
		Grenade:    "any",
	}
}

func modeFromString(s string) int {
	switch strings.ToLower(s) {
	case "ctf":
		return rr.MODE_CTF
	case "waves":
		return rr.MODE_WAVES
	case "tdm":
		return rr.MODE_TDM
	case "defuse", "bomb", "bombdefuse":
		return rr.MODE_DEFUSE
	}
	return rr.MODE_DM
}

func modeToString(m int) string {
	switch m {
	case rr.MODE_CTF:
		return "ctf"
	case rr.MODE_WAVES:
		return "waves"
	case rr.MODE_TDM:
		return "tdm"
	case rr.MODE_DEFUSE:
		return "defuse"
	}
	return "dm"
}

func diffFromString(s string) int {
	switch strings.ToLower(s) {
	case "easy":
		return rr.DIFF_EASY
	case "hard":
		return rr.DIFF_HARD
	}
	return rr.DIFF_NORMAL
}

func diffToString(d int) string {
	switch d {
	case rr.DIFF_EASY:
		return "easy"
	case rr.DIFF_HARD:
		return "hard"
	}
	return "normal"
}

func loadConfig(path string) (Config, error) {
	cfg := defaultConfig()
	f, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		k := strings.TrimSpace(strings.ToLower(parts[0]))
		v := strings.TrimSpace(parts[1])
		switch k {
		case "port":
			if n, err := strconv.Atoi(v); err == nil {
				cfg.Port = n
			}
		case "mode":
			cfg.Mode = strings.ToLower(v)
		case "bots":
			if n, err := strconv.Atoi(v); err == nil {
				cfg.Bots = n
			}
		case "difficulty":
			cfg.Difficulty = strings.ToLower(v)
		case "fraglimit":
			if n, err := strconv.Atoi(v); err == nil {
				cfg.FragLimit = n
			}
		case "tickrate":
			if n, err := strconv.Atoi(v); err == nil {
				cfg.TickRate = n
			}
		case "snaprate":
			if n, err := strconv.Atoi(v); err == nil {
				cfg.SnapRate = n
			}
		case "hostname":
			cfg.Hostname = v
		case "map":
			cfg.Map = strings.ToLower(v)
		case "redbots":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				cfg.RedBots = n
			}
		case "bluebots":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				cfg.BlueBots = n
			}
		case "grenade":
			g := strings.ToLower(v)
			if g == "frag" || g == "sticky" || g == "molotov" || g == "c4" || g == "flash" || g == "smoke" || g == "any" {
				cfg.Grenade = g
			}
		case "loadout":
			cfg.Loadout = parseLoadout(v)
		case "regen":
			cfg.Regen = !(v == "0" || v == "false" || v == "off" || v == "no")
		case "nametags":
			cfg.Nametags = !(v == "0" || v == "false" || v == "off" || v == "no")
		case "classmode":
			cfg.ClassMode = v == "1" || v == "true" || v == "on"
		case "orb":
			cfg.Orb = v == "1" || v == "true" || v == "on"
		case "lives":
			if n, err := strconv.Atoi(v); err == nil && n >= 0 && n <= 50 {
				cfg.Lives = n
			}
		case "flashlight":
			cfg.Flashlight = v == "1" || v == "true" || v == "on"
		case "darkness":
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				cfg.Darkness = f
			}
		case "fog":
			if f, err := strconv.ParseFloat(v, 64); err == nil {
				cfg.Fog = f
			}
		}
	}
	return cfg, nil
}

func (c Config) Save(path string) error {
	var b strings.Builder
	b.WriteString("# ratratrat server config\n")
	fmt.Fprintf(&b, "port = %d\n", c.Port)
	fmt.Fprintf(&b, "mode = %s\n", c.Mode)
	fmt.Fprintf(&b, "bots = %d\n", c.Bots)
	fmt.Fprintf(&b, "difficulty = %s\n", c.Difficulty)
	fmt.Fprintf(&b, "fraglimit = %d\n", c.FragLimit)
	fmt.Fprintf(&b, "tickrate = %d\n", c.TickRate)
	fmt.Fprintf(&b, "snaprate = %d\n", c.SnapRate)
	fmt.Fprintf(&b, "hostname = %s\n", c.Hostname)
	fl := "off"
	if c.Flashlight {
		fl = "on"
	}
	fmt.Fprintf(&b, "flashlight = %s\n", fl)
	cm := "off"
	if c.ClassMode {
		cm = "on"
	}
	fmt.Fprintf(&b, "classmode = %s\n", cm)
	ob := "off"
	if c.Orb {
		ob = "on"
	}
	fmt.Fprintf(&b, "orb = %s\n", ob)
	fmt.Fprintf(&b, "lives = %d\n", c.Lives)
	nt := "on"
	if !c.Nametags {
		nt = "off"
	}
	fmt.Fprintf(&b, "nametags = %s\n", nt)
	rg := "on"
	if !c.Regen {
		rg = "off"
	}
	fmt.Fprintf(&b, "regen = %s\n", rg)
	fmt.Fprintf(&b, "map = %s\n", c.Map)
	fmt.Fprintf(&b, "grenade = %s\n", c.Grenade)
	if c.RedBots >= 0 || c.BlueBots >= 0 {
		fmt.Fprintf(&b, "redbots = %d\n", c.RedBots)
		fmt.Fprintf(&b, "bluebots = %d\n", c.BlueBots)
	}
	if len(c.Loadout) > 0 {
		parts := make([]string, len(c.Loadout))
		for i, id := range c.Loadout {
			parts[i] = strconv.Itoa(id)
		}
		fmt.Fprintf(&b, "loadout = %s\n", strings.Join(parts, ","))
	} else {
		fmt.Fprintf(&b, "loadout = standard\n")
	}
	fmt.Fprintf(&b, "darkness = %.2f\n", c.Darkness)
	fmt.Fprintf(&b, "fog = %.2f\n", c.Fog)
	return os.WriteFile(path, []byte(b.String()), 0644)
}

// ---- named configs ----

const configsDir = "configs"

func configNameOK(name string) bool {
	if name == "" || len(name) > 32 {
		return false
	}
	for _, r := range name {
		ok := r == '-' || r == '_' ||
			(r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
		if !ok {
			return false
		}
	}
	return true
}

func configPathFor(name string) string {
	return filepath.Join(configsDir, name+".cfg")
}

func listConfigs() []string {
	entries, err := os.ReadDir(configsDir)
	if err != nil {
		return nil
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		n := e.Name()
		if strings.HasSuffix(n, ".cfg") {
			out = append(out, strings.TrimSuffix(n, ".cfg"))
		}
	}
	sort.Strings(out)
	return out
}

// resolveConfig picks the config to start with: an explicit path if it
// exists, else configs/<name>.cfg, else the legacy ratserver.cfg.
func resolveConfig(arg string) (path string, name string) {
	if arg == "" {
		arg = "default"
	}
	if _, err := os.Stat(arg); err == nil {
		base := strings.TrimSuffix(filepath.Base(arg), ".cfg")
		return arg, base
	}
	p := configPathFor(arg)
	if _, err := os.Stat(p); err == nil {
		return p, arg
	}
	// fall back to the old single-file location
	if arg == "default" {
		if _, err := os.Stat("ratserver.cfg"); err == nil {
			return "ratserver.cfg", "default"
		}
	}
	return p, arg
}

// parseLoadout parses "0,1,2,3" (or "standard"/"default" for empty).
func parseLoadout(s string) []int {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" || s == "standard" || s == "default" || s == "none" {
		return nil
	}
	var out []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || n >= 11 { // 11 = NUMW
			return nil
		}
		out = append(out, n)
	}
	if len(out) > 6 {
		out = out[:6]
	}
	return out
}

// grenadeTypeFor maps a config string to a forced grenade type (-1 = any).
func grenadeTypeFor(s string) int {
	switch strings.ToLower(s) {
	case "frag":
		return 0
	case "sticky":
		return 1
	case "molotov":
		return 2
	case "c4":
		return 3
	case "flash":
		return 4
	case "smoke":
		return 5
	}
	return -1
}

// botTeamsFor builds an explicit per-bot team list for team modes, or nil
// (balanced) when neither redbots nor bluebots is set.
func botTeamsFor(red, blue int) []int {
	if red < 0 && blue < 0 {
		return nil
	}
	if red < 0 {
		red = 0
	}
	if blue < 0 {
		blue = 0
	}
	out := make([]int, 0, red+blue)
	for i := 0; i < red; i++ {
		out = append(out, 0)
	}
	for i := 0; i < blue; i++ {
		out = append(out, 1)
	}
	return out
}

// mapForMode resolves a configured map name for a mode: "" = the mode's
// default, "random" = a random map for that mode, otherwise the named map
// (falling back to the default if unknown).
func mapForMode(cfgName string, mode int, rng interface{ Intn(int) int }) string {
	names := rr.MapsForMode(mode)
	if len(names) == 0 {
		return ""
	}
	switch cfgName {
	case "":
		return rr.DefaultMapName(mode)
	case "random":
		return names[rng.Intn(len(names))]
	}
	for _, n := range names {
		if n == cfgName {
			return n
		}
	}
	// a map from another mode is still allowed if it exists
	if mi := rr.MapByName(cfgName); mi != nil {
		return cfgName
	}
	return rr.DefaultMapName(mode)
}
