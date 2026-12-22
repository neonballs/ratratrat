package main

import (
	"bufio"
	"fmt"
	"os"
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
}

func defaultConfig() Config {
	return Config{
		Port:       27656,
		Mode:       "dm",
		Bots:       7,
		Difficulty: "normal",
		FragLimit:  15,
		TickRate:   60,
		SnapRate:   20,
		Hostname:   "ratratrat server",
		Flashlight: false,
		Darkness:   0,
		Fog:        0,
	}
}

func modeFromString(s string) int {
	switch strings.ToLower(s) {
	case "ctf":
		return rr.MODE_CTF
	case "waves":
		return rr.MODE_WAVES
	}
	return rr.MODE_DM
}

func modeToString(m int) string {
	switch m {
	case rr.MODE_CTF:
		return "ctf"
	case rr.MODE_WAVES:
		return "waves"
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
	fmt.Fprintf(&b, "darkness = %.2f\n", c.Darkness)
	fmt.Fprintf(&b, "fog = %.2f\n", c.Fog)
	return os.WriteFile(path, []byte(b.String()), 0644)
}
