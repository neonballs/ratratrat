package main

import (
	"encoding/json"
	"math"
	"net"
	"testing"
	"time"

	rr "ratratrat"
)

func newAimServer(t *testing.T) (*Server, *client) {
	t.Helper()
	cfg := defaultConfig()
	cfg.Bots = 0
	cfg.TickRate = 60
	cfg.SnapRate = 60
	s := newServer(cfg, "")
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	s.conn = conn
	c := &client{
		addr: &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 45000},
		cid:  1000, name: "AIM", team: 0, joined: true,
		lastSeen: time.Now(), pulseWeapon: -1,
	}
	s.clients[c.addr.String()] = c
	c.actor = s.game.AddPlayerID(c.cid, c.name, c.team)
	c.actor.Weapon = rr.W_MGUN
	c.actor.Pos = rr.V3(0, 60, 0)
	return s, c
}

func sendAim(t *testing.T, s *Server, c *client, seq int, fire bool, pitch, yaw float64, fai int, fap, fay float64) {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"t": "input", "seq": seq, "f": fire, "yaw": yaw, "pitch": pitch, "w": -1,
		"fai": fai, "fap": fap, "fay": fay,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.handlePacket(packet{addr: c.addr, data: b})
}

// The server fires with the aim the client used for its shot (fai/fap/fay),
// not the recoil-kicked angle in the newest packet.
func TestFireAimUsedForShot(t *testing.T) {
	s, c := newAimServer(t)
	// client fired its shot at pitch 0.10 and then recoil kicked it to 0.12
	sendAim(t, s, c, 1, true, 0.12, 0.02, 1, 0.10, 0.00)
	s.step()
	if math.Abs(c.actor.Pitch-0.10) > 1e-9 {
		t.Fatalf("server fired at pitch %.4f, want the client's fire aim 0.10", c.actor.Pitch)
	}
}

// The same fire-aim id repeated across many packets fires exactly once: the
// server uses the client's shot report as the edge, so holding the mouse
// button can never make the server fire on its own.
func TestFireAimIDIsAnEdge(t *testing.T) {
	s, c := newAimServer(t)
	shots := 0
	fire := func(seq int, pitch float64) {
		before := c.actor.Cool[c.actor.Weapon]
		sendAim(t, s, c, seq, true, pitch, 0.0, 1, pitch, 0.0)
		s.step()
		if c.actor.Cool[c.actor.Weapon] > before {
			shots++
		}
	}
	seq := 0
	fire(seq, 0.10)
	for i := 0; i < 20; i++ {
		seq++
		fire(seq, 0.30)
	}
	if shots != 1 {
		t.Fatalf("one fire-aim id produced %d shots, want exactly 1", shots)
	}
	// a new id is a new shot (after the cooldown has expired)
	for i := 0; i < 12; i++ {
		seq++
		sendAim(t, s, c, seq, true, 0.30, 0.0, 1, 0.30, 0.0)
		s.step()
	}
	before := c.actor.Cool[c.actor.Weapon]
	sendAim(t, s, c, seq+1, true, 0.50, 0.0, 2, 0.50, 0.0)
	s.step()
	if c.actor.Cool[c.actor.Weapon] <= before {
		t.Fatal("a new fire-aim id did not fire")
	}
	if math.Abs(c.actor.Pitch-0.50) > 1e-9 {
		t.Fatalf("second shot fired at pitch %.4f, want the client's fire aim 0.50", c.actor.Pitch)
	}
}
