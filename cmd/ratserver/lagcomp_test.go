package main

import (
	"encoding/json"
	"math"
	"net"
	"testing"
	"time"

	rr "ratratrat"
)

func atan2(y, x float64) float64 { return math.Atan2(y, x) }
func hypot(x, y float64) float64 { return math.Hypot(x, y) }

// newLagServer builds a server with one human client and one bot, both on a
// clean empty strip of the map so no geometry interferes.
func newLagServer(t *testing.T, rtt float64) (*Server, *client, *rr.Actor) {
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

	addr := &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 42000}
	c := &client{
		addr: addr, cid: 1000, name: "LAG", team: 0, joined: true,
		lastSeen: time.Now(), pulseWeapon: -1,
		rtt: rtt, hasRTT: true,
	}
	s.clients[addr.String()] = c
	c.actor = s.game.AddPlayerID(c.cid, c.name, c.team)
	c.actor.Pos = rr.V3(0, 60, 0)
	c.actor.Weapon = rr.W_RAIL
	s.nextCID = 1001

	bot := s.game.AddBot(1)
	bot.IsBot = false // driven manually by the test; no AI, no map needed
	bot.Pos = rr.V3(8, 60, 0)
	bot.Vel = rr.V3(0, 0, 0)
	bot.Alive = true
	bot.Health = 100
	// empty world: no geometry can block the test shot wherever the bot walks
	s.game.World = &rr.World{}
	return s, c, bot
}

// A shot aimed at where the target WAS (rtt/2 + one snapshot ago) must hit,
// even though the target has moved since.
func TestLagCompensationRewindsTarget(t *testing.T) {
	s, c, bot := newLagServer(t, 0.20) // 200 ms RTT

	// Run 30 ticks (~0.5 s) with the bot sliding steadily along +Y at
	// 6 m/s, and the player holding still at the origin.
	for i := 0; i < 30; i++ {
		bot.Pos = bot.Pos.Add(rr.V3(0, 6.0/60.0, 0))
		bot.Vel = rr.V3(0, 6, 0)
		bot.Alive = true
		bot.Health = 100
		s.step()
	}
	if len(s.hist) == 0 || s.hist[0].pos == nil {
		t.Fatal("no history recorded")
	}

	// Aim at where the bot was ~lag/2 ago: rewind target is rtt/2 + 1/snap.
	// Look up the recorded position rather than guessing.
	lag := c.rtt/2 + 1.0/float64(s.cfg.SnapRate)
	back := uint64(lag * float64(s.cfg.TickRate))
	var old [3]float64
	var found bool
	var bestTick uint64
	for i := 0; i < len(s.hist); i++ {
		f := s.hist[i]
		if f.pos == nil || f.tick == 0 {
			continue
		}
		if f.tick <= s.tick-back && (!found || f.tick > bestTick) {
			old = f.pos[bot.ID]
			bestTick = f.tick
			found = true
		}
	}
	if !found {
		t.Fatal("no historical position found")
	}

	// the bot wanders over the map; stand 3 m from it on the same level so
	// the shot is clear of geometry regardless of where it walked
	c.actor.Pos = rr.V3(old[0]-3, old[1], old[2])

	dx := old[0] - c.actor.Pos.X
	dy := old[1] - c.actor.Pos.Y
	dz := (old[2] + 1.0) - (c.actor.Pos.Z + rr.EYE)
	yaw := atan2(dy, dx)
	pitch := atan2(dz, hypot(dx, dy))

	// fire one shot aimed at the stale position
	seq := c.lastSeq + 1
	msg, _ := json.Marshal(map[string]any{
		"t": "input", "seq": seq, "yaw": yaw, "pitch": pitch,
		"f": true, "w": -1, "wi": 1, "wv": 1,
		"fai": 1, "fap": pitch, "fay": yaw,
	})
	s.handlePacket(packet{addr: c.addr, data: msg})
	t.Logf("after packet: hasInput=%v alive=%v fire=%v weapon=%d cool=%.2f",
		c.hasInput, c.actor.Alive, c.input.Fire, c.actor.Weapon, c.actor.Cool[c.actor.Weapon])
	s.step()

	if bot.Alive || bot.Health > 0 {
		t.Fatalf("lag-compensated shot missed: alive=%v health=%d (aimed at %v, bot now at %v)",
			bot.Alive, bot.Health, old, bot.Pos)
	}
}

// Without any RTT estimate the server must not rewind (it fires at present
// positions) — a shot at the stale position should therefore miss.
func TestNoLagCompWithoutRTT(t *testing.T) {
	s, c, bot := newLagServer(t, 0)
	c.hasRTT = false
	for i := 0; i < 30; i++ {
		bot.Pos = bot.Pos.Add(rr.V3(0, 6.0/60.0, 0))
		bot.Vel = rr.V3(0, 6, 0)
		bot.Alive = true
		bot.Health = 100
		s.step()
	}
	// aim far behind the bot
	dx := 0.0
	dy := bot.Pos.Y - 4.0 - c.actor.Pos.Y
	yaw := atan2(dy, dx)
	seq := c.lastSeq + 1
	msg, _ := json.Marshal(map[string]any{
		"t": "input", "seq": seq, "yaw": yaw, "pitch": 0.0,
		"f": true, "w": -1, "wi": 1, "wv": 1,
		"fai": 1, "fap": 0.0, "fay": yaw,
	})
	s.handlePacket(packet{addr: c.addr, data: msg})
	s.step()
	if !bot.Alive {
		t.Fatalf("shot aimed behind the bot still killed it without lag comp")
	}
}
