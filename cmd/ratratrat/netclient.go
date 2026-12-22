package main

import (
	"encoding/json"
	"net"
	"sync"
	"time"

	rr "ratratrat"
)

type wireMsg struct {
	T      string       `json:"t"`
	ID     int          `json:"id"`
	Mode   int          `json:"mode"`
	Snap   *rr.Snapshot `json:"snap"`
	Reason string       `json:"reason"`
}

// NetClient is the UDP connection to a ratratrat server.
type NetClient struct {
	conn *net.UDPConn
	name string
	team int

	mu           sync.Mutex
	id           int
	haveID       bool
	latest       *rr.Snapshot
	applied      *rr.Snapshot
	lastSnapTime time.Time
	snapInterval float64
	errMsg       string

	lastJoin time.Time
}

func dialNet(addr, name string, team int) (*NetClient, error) {
	ra, err := net.ResolveUDPAddr("udp", addr)
	if err != nil {
		return nil, err
	}
	conn, err := net.DialUDP("udp", nil, ra)
	if err != nil {
		return nil, err
	}
	c := &NetClient{
		conn:         conn,
		name:         name,
		team:         team,
		snapInterval: 1.0 / 20.0,
	}
	c.lastJoin = time.Now().Add(-time.Second)
	go c.readLoop()
	return c, nil
}

func (c *NetClient) readLoop() {
	buf := make([]byte, 65535)
	for {
		n, err := c.conn.Read(buf)
		if err != nil {
			return
		}
		var m wireMsg
		if err := json.Unmarshal(buf[:n], &m); err != nil {
			continue
		}
		c.mu.Lock()
		switch m.T {
		case "welcome":
			c.id = m.ID
			c.haveID = true
		case "snap":
			if m.Snap != nil {
				c.latest = m.Snap
				c.lastSnapTime = time.Now()
			}
		case "reject":
			c.errMsg = m.Reason
		}
		c.mu.Unlock()
	}
}

func (c *NetClient) Close() {
	if c.conn != nil {
		// tell the server we are leaving so the scoreboard clears at once
		msg, _ := json.Marshal(map[string]any{"t": "leave"})
		c.conn.Write(msg)
		c.conn.Close()
	}
}

func (c *NetClient) ID() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.id
}

func (c *NetClient) Err() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.errMsg
}

func (c *NetClient) Latest() *rr.Snapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.latest
}

// Pump is kept for callers; the reader goroutine does the work.
func (c *NetClient) Pump() {}

// Interp returns 0..1 progress through the current snapshot interval.
func (c *NetClient) Interp() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lastSnapTime.IsZero() {
		return 1
	}
	t := time.Since(c.lastSnapTime).Seconds() / c.snapInterval
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

// Stale reports that no snapshot has arrived for a while (server dropped us).
func (c *NetClient) Stale() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lastSnapTime.IsZero() {
		return false
	}
	return time.Since(c.lastSnapTime) > 1500*time.Millisecond
}

func (c *NetClient) SendInput(in rr.Input) {
	now := time.Now()
	c.mu.Lock()
	haveID := c.haveID
	// if the server went quiet, re-join with the same identity
	if haveID && !c.lastSnapTime.IsZero() && now.Sub(c.lastSnapTime) > 1500*time.Millisecond {
		c.haveID = false
		haveID = false
		c.lastJoin = time.Now().Add(-time.Second)
	}
	c.mu.Unlock()
	if !haveID {
		if now.Sub(c.lastJoin) > 200*time.Millisecond {
			c.lastJoin = now
			msg, _ := json.Marshal(map[string]any{
				"t": "join", "name": c.name, "team": c.team,
				"collar": [3]int{settings.Collar[0], settings.Collar[1], settings.Collar[2]},
			})
			c.conn.Write(msg)
		}
		return
	}
	msg, _ := json.Marshal(map[string]any{
		"t":   "input",
		"yaw": in.Yaw, "pitch": in.Pitch,
		"wx": in.WishX, "wy": in.WishY,
		"j": in.Jump, "d": in.Dash, "f": in.Fire, "o": in.Orb, "g": in.Grenade,
		"w": in.Weapon, "fl": in.Flashlight,
		"collar": [3]int{settings.Collar[0], settings.Collar[1], settings.Collar[2]},
		"class":  netClassPick,
		"hold":   classPickOpen,
		"s":      in.Slide,
		"gt":     in.GrenadeType,
		"jp":     in.JumpPress,
	})
	c.conn.Write(msg)
}
