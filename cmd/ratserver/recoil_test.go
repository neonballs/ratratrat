package main

import (
	"encoding/json"
	"math/rand"
	"net"
	"testing"
	"time"

	rr "ratratrat"
)

func randN(seed int64) *rand.Rand { return rand.New(rand.NewSource(seed)) }

// The client predicts its own firing from the snapshot cooldown, and applies
// view recoil on every predicted shot. If the server sends its raw cooldown,
// the client's cooldown reaches zero before the server's and the following
// snapshot (still ~0) lets it fire again — two predicted shots per real one,
// i.e. double recoil. The server must bias the local player's cooldown so
// the client always fires just after it does.
func TestClientRecoilMatchesServerShots(t *testing.T) {
	cfg := defaultConfig()
	cfg.Bots = 0
	cfg.TickRate = 60
	cfg.SnapRate = 60
	s := newServer(cfg, "")
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	s.conn = conn

	cl, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	defer cl.Close()

	c := &client{
		addr: cl.LocalAddr().(*net.UDPAddr), cid: 1000, name: "REC", team: 0,
		joined: true, lastSeen: time.Now(), pulseWeapon: -1,
	}
	s.clients[c.addr.String()] = c
	c.actor = s.game.AddPlayerID(c.cid, c.name, c.team)
	c.actor.Weapon = rr.W_MGUN
	c.actor.Pos = rr.V3(0, 60, 0)

	// client-side mirror: 120 Hz prediction, snapshots from the wire
	cg := rr.NewGameWith(rr.Config{Mode: rr.MODE_DM, Bots: 0}, randN(1))
	cg.NoSim = true
	first := s.game.MakeSnapshot(0, nil)
	cg.ApplySnapshot(first, c.cid)
	cg.Player = cg.ActorByID(c.cid)

	clientFires, serverShots, seq := 0, 0, 0
	fireAimID := 0
	var fireAimP, fireAimY float64
	for i := 0; i < 240; i++ { // 2 s at 120 Hz
		p := cg.Player
		in := rr.Input{Weapon: -1, Fire: true, Yaw: p.Yaw, Pitch: p.Pitch}
		if cg.StepPlayer(p, in, 1.0/120.0) {
			clientFires++
			fireAimID++
			fireAimP, fireAimY = in.Pitch, in.Yaw
		}
		seq++
		b, _ := json.Marshal(map[string]any{
			"t": "input", "seq": seq, "f": true, "yaw": in.Yaw, "pitch": in.Pitch, "w": -1,
			"fai": fireAimID, "fap": fireAimP, "fay": fireAimY,
		})
		s.handlePacket(packet{addr: c.addr, data: b})
		cg.Update(1.0 / 120.0)

		if i%2 == 1 {
			before := c.actor.Cool[c.actor.Weapon]
			s.step()
			if c.actor.Cool[c.actor.Weapon] > before {
				serverShots++
			}
			cl.SetReadDeadline(time.Now().Add(30 * time.Millisecond))
			buf := make([]byte, 65535)
			for {
				n, err := cl.Read(buf)
				if err != nil {
					break
				}
				var wm struct {
					T    string       `json:"t"`
					Snap *rr.Snapshot `json:"snap"`
				}
				if json.Unmarshal(buf[:n], &wm) == nil && wm.Snap != nil {
					cg.ApplySnapshot(*wm.Snap, c.cid)
					break
				}
			}
		}
	}
	t.Logf("client predicted fires=%d | server shots=%d", clientFires, serverShots)
	if serverShots == 0 {
		t.Fatal("server never fired")
	}
	if clientFires > serverShots {
		t.Fatalf("client predicted %d shots for %d real ones — recoil is multiplied %.1fx",
			clientFires, serverShots, float64(clientFires)/float64(serverShots))
	}
	if clientFires < serverShots-2 {
		t.Fatalf("client predicted only %d shots for %d real ones", clientFires, serverShots)
	}
}
