package main

import (
	"encoding/json"
	"net"
	"testing"
	"time"
)

// newTestServer builds a bare Server with a real loopback socket so step()
// can broadcast without panicking, plus one joined client with a live actor.
func newTestServer(t *testing.T) (*Server, *client) {
	t.Helper()
	cfg := defaultConfig()
	cfg.Bots = 0
	cfg.Orb = true // the orb is off by default; these tests exercise its pulse latch
	s := newServer(cfg, "")
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	s.conn = conn

	addr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 40000}
	c := &client{
		addr:        addr,
		cid:         s.nextCID,
		name:        "TESTER",
		team:        0,
		joined:      true,
		lastSeen:    time.Now(),
		pulseWeapon: -1,
	}
	s.nextCID++
	c.actor = s.game.AddPlayerID(c.cid, c.name, c.team)
	s.clients[addr.String()] = c
	return s, c
}

func sendInput(t *testing.T, s *Server, c *client, orb bool) {
	t.Helper()
	b, err := json.Marshal(map[string]any{
		"t": "input", "o": orb, "w": -1,
		"yaw": 0.0, "pitch": 0.0, "wx": 0.0, "wy": 0.0,
	})
	if err != nil {
		t.Fatal(err)
	}
	s.handlePacket(packet{addr: c.addr, data: b})
}

// A one-frame orb pulse must survive a later packet (orb=false) arriving
// before the tick, and must fire exactly once.
func TestOrbPulseLatchedAcrossPackets(t *testing.T) {
	s, c := newTestServer(t)
	if c.actor == nil || !c.actor.Alive {
		t.Fatal("test client has no live actor")
	}
	sendInput(t, s, c, true)  // press
	sendInput(t, s, c, false) // next packet, same tick: must not clobber
	s.step()
	if len(s.game.Orbs) != 1 {
		t.Fatalf("want 1 orb after latched press, got %d", len(s.game.Orbs))
	}
	// pulse is consumed: the following tick must not spawn another
	sendInput(t, s, c, false)
	s.step()
	if len(s.game.Orbs) != 1 {
		t.Fatalf("orb pulse fired more than once: %d orbs", len(s.game.Orbs))
	}
}

// A press made while the actor is dead must not fire on respawn.
func TestOrbPulseDroppedWhileDead(t *testing.T) {
	s, c := newTestServer(t)
	c.actor.Alive = false
	sendInput(t, s, c, true)
	s.step()
	c.actor.Alive = true
	sendInput(t, s, c, false)
	s.step()
	if len(s.game.Orbs) != 0 {
		t.Fatalf("dead-time orb press leaked after respawn: %d orbs", len(s.game.Orbs))
	}
}

// Weapon selection is also a pulse: last one wins, applied once.
func TestWeaponPulseAppliedOnce(t *testing.T) {
	s, c := newTestServer(t)
	b, _ := json.Marshal(map[string]any{"t": "input", "w": 2, "yaw": 0.0, "pitch": 0.0})
	s.handlePacket(packet{addr: c.addr, data: b})
	b2, _ := json.Marshal(map[string]any{"t": "input", "w": -1, "yaw": 0.0, "pitch": 0.0})
	s.handlePacket(packet{addr: c.addr, data: b2})
	s.step()
	if got := c.actor.Weapon; got != 2 {
		t.Fatalf("want weapon 2 from latched pulse, got %d", got)
	}
	// a subsequent no-switch tick must not reset the weapon to 0
	s.step()
	if got := c.actor.Weapon; got != 2 {
		t.Fatalf("weapon reset on idle tick: %d", got)
	}
}

// The client repeats its latest pulse id in every packet. Repeats must not
// re-trigger, and a new id must trigger again.
func TestPulseIDsIdempotent(t *testing.T) {
	s, c := newTestServer(t)
	orb := func(id int) {
		b, _ := json.Marshal(map[string]any{"t": "input", "oi": id, "w": -1})
		s.handlePacket(packet{addr: c.addr, data: b})
	}
	fired := func() int {
		s.game.Orbs = s.game.Orbs[:0]
		s.step()
		return len(s.game.Orbs)
	}
	orb(1)
	if n := fired(); n != 1 {
		t.Fatalf("first press fired %d orbs, want 1", n)
	}
	for i := 0; i < 8; i++ { // same id repeated across many packets
		orb(1)
		if n := fired(); n != 0 {
			t.Fatalf("repeated pulse id fired %d orbs on repeat %d", n, i)
		}
	}
	for i := 0; i < 40; i++ { // let the 0.55 s orb cooldown expire
		s.step()
	}
	orb(2) // new press
	if n := fired(); n != 1 {
		t.Fatalf("new pulse id fired %d orbs, want 1", n)
	}
}

// A reordered (older seq) packet must not rewind continuous input.
func TestStaleSeqIgnored(t *testing.T) {
	s, c := newTestServer(t)
	send := func(seq int, wx float64) {
		b, _ := json.Marshal(map[string]any{"t": "input", "seq": seq, "wx": wx, "w": -1})
		s.handlePacket(packet{addr: c.addr, data: b})
	}
	send(5, 1)
	send(4, -1) // arrives late, older
	if c.input.WishX != 1 {
		t.Fatalf("stale seq overwrote input: wx=%v", c.input.WishX)
	}
	send(6, 0.5)
	if c.input.WishX != 0.5 {
		t.Fatalf("newer seq not applied: wx=%v", c.input.WishX)
	}
}
