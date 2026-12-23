package main

import (
	"encoding/json"
	"math"
	"math/rand"
	"net"
	"testing"
	"time"

	rr "ratratrat"
)

func randSeed(n int64) *rand.Rand { return rand.New(rand.NewSource(n)) }

// The client applies its view recoil (pitch + a small random yaw kick) to its
// own pitch/yaw the instant it predicts a shot. Those kicked angles are what
// it sends on the following ticks, so a server that fires with the newest
// packet aims above/beside where the crosshair was when the player clicked.
// The server must fire with the previous packet's aim — the angle the client
// itself used for that shot.
func TestRecoilDoesNotShiftServerAim(t *testing.T) {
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
	c.actor.Weapon = rr.W_RAIL
	c.actor.Pos = rr.V3(0, 60, 0)

	cg := rr.NewGameWith(rr.Config{Mode: rr.MODE_DM, Bots: 0}, randSeed(1))
	cg.NoSim = true
	first := s.game.MakeSnapshot(0, nil)
	cg.ApplySnapshot(first, c.cid)
	cg.Player = cg.ActorByID(c.cid)

	const kickPitch, kickYaw = 0.075, 0.012 // rail recoil, as the client applies it
	seq := 0
	fireAimID := 0
	var fireAimP, fireAimY float64
	var clientPitch, clientYaw, serverPitch, serverYaw []float64
	for i := 0; i < 480; i++ { // 4 s at 120 Hz
		p := cg.Player
		in := rr.Input{Weapon: -1, Fire: true, Yaw: p.Yaw, Pitch: p.Pitch}
		if cg.StepPlayer(p, in, 1.0/120.0) {
			clientPitch = append(clientPitch, in.Pitch)
			clientYaw = append(clientYaw, in.Yaw)
			fireAimID++
			fireAimP, fireAimY = in.Pitch, in.Yaw
			// client recoil, exactly as cmd/ratratrat/app.go applies it
			p.Pitch += kickPitch
			if p.Pitch > 1.5 {
				p.Pitch = 1.5
			}
			p.Yaw += kickYaw
		}
		seq++
		b, _ := json.Marshal(map[string]any{
			"t": "input", "seq": seq, "f": true, "yaw": in.Yaw, "pitch": in.Pitch, "w": -1,
			"fai": fireAimID, "fap": fireAimP, "fay": fireAimY,
		})
		s.handlePacket(packet{addr: c.addr, data: b})
		cg.Update(1.0 / 120.0)

		if i%2 == 1 {
			coolBefore := c.actor.Cool[c.actor.Weapon]
			s.step()
			if c.actor.Cool[c.actor.Weapon] > coolBefore {
				serverPitch = append(serverPitch, c.actor.Pitch)
				serverYaw = append(serverYaw, c.actor.Yaw)
			}
			cl.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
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
	if len(serverPitch) == 0 {
		t.Fatal("server never fired")
	}
	if len(serverPitch) != len(clientPitch) {
		t.Fatalf("shot count mismatch: client %d, server %d", len(clientPitch), len(serverPitch))
	}
	for i := range serverPitch {
		if d := math.Abs(serverPitch[i] - clientPitch[i]); d > 1e-6 {
			t.Fatalf("shot %d pitch: server %.4f, client %.4f (off by %.4f rad = %.2f deg)",
				i, serverPitch[i], clientPitch[i], d, d*180/math.Pi)
		}
		if d := math.Abs(serverYaw[i] - clientYaw[i]); d > 1e-6 {
			t.Fatalf("shot %d yaw: server %.4f, client %.4f (off by %.4f rad)", i, serverYaw[i], clientYaw[i], d)
		}
	}
	t.Logf("%d shots, server aim matches the client's to 1e-6 rad", len(serverPitch))
}
