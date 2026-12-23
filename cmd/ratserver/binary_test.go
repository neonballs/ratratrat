package main

import (
	"net"
	"testing"
	"time"

	rr "ratratrat"
)

// pipePair wires a real client socket to a server socket on loopback.
func pipePair(t *testing.T) (*Server, *net.UDPConn, *net.UDPAddr) {
	t.Helper()
	cfg := defaultConfig()
	cfg.Bots = 0
	cfg.TickRate = 60
	cfg.SnapRate = 60
	s := newServer(cfg, "")
	srv, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	cli, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1), Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { srv.Close(); cli.Close() })
	s.conn = srv
	return s, cli, srv.LocalAddr().(*net.UDPAddr)
}

// drain feeds every datagram currently queued on the server socket through
// handlePacket, the way the real readLoop does.
func drain(t *testing.T, s *Server) {
	t.Helper()
	buf := make([]byte, 65535)
	for {
		s.conn.SetReadDeadline(time.Now().Add(20 * time.Millisecond))
		n, addr, err := s.conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		cp := make([]byte, n)
		copy(cp, buf[:n])
		s.handlePacket(packet{addr: addr, data: cp})
	}
}

func readFrom(t *testing.T, c *net.UDPConn, wait time.Duration) []byte {
	t.Helper()
	buf := make([]byte, 65535)
	c.SetReadDeadline(time.Now().Add(wait))
	n, err := c.Read(buf)
	if err != nil {
		t.Fatalf("client read: %v", err)
	}
	return buf[:n]
}

// A binary join must produce a binary welcome that carries the tick rate,
// and a snapshot broadcast must be decodable on the client side.
func TestBinaryJoinWelcomeSnapshot(t *testing.T) {
	s, cli, srvAddr := pipePair(t)

	join := rr.EncodeJoinPacket(nil, "tammie", 0, [3]int{1, 2, 3})
	if _, err := cli.WriteToUDP(join, srvAddr); err != nil {
		t.Fatal(err)
	}
	drain(t, s)

	var c *client
	for _, cc := range s.clients {
		c = cc
	}
	if c == nil {
		t.Fatal("no client registered")
	}
	if !c.binary {
		t.Error("client not flagged as binary after a binary join")
	}
	if c.name != "tammie" || c.collar != [3]byte{1, 2, 3} {
		t.Errorf("client = %q %v", c.name, c.collar)
	}
	// the fast-lookup map must know this address
	if s.clientFor(c.addr) != c {
		t.Error("clientFor did not resolve the joined client")
	}

	id, mode, tickRate, err := rr.DecodeWelcomePacket(readFrom(t, cli, time.Second))
	if err != nil {
		t.Fatalf("welcome decode: %v", err)
	}
	if id != c.cid || mode != s.game.Mode || tickRate != 60 {
		t.Errorf("welcome id=%d mode=%d tick=%d, want %d %d 60", id, mode, tickRate, c.cid, s.game.Mode)
	}

	// broadcast a snapshot and decode it on the client side
	s.game.MakeSnapshotInto(&s.snapBuf, 77, nil)
	s.broadcast(&s.snapBuf)
	snap, st, err := rr.DecodeSnapPacket(readFrom(t, cli, time.Second))
	if err != nil {
		t.Fatalf("snapshot decode: %v", err)
	}
	if st == 0 {
		t.Error("snapshot carried no server timestamp")
	}
	if snap.Tick != 77 {
		t.Errorf("tick = %d, want 77", snap.Tick)
	}
	found := false
	for _, a := range snap.Actors {
		if a.ID == c.cid {
			found = true
			if a.Name != "tammie" {
				t.Errorf("actor name = %q", a.Name)
			}
		}
	}
	if !found {
		t.Error("joined actor missing from snapshot")
	}
}

// Binary input must latch exactly like the JSON path.
func TestBinaryInputLatches(t *testing.T) {
	s, cli, srvAddr := pipePair(t)
	cli.WriteToUDP(rr.EncodeJoinPacket(nil, "tammie", 0, [3]int{1, 1, 1}), srvAddr)
	drain(t, s)
	var c *client
	for _, cc := range s.clients {
		c = cc
	}
	if c == nil {
		t.Fatal("no client")
	}
	// the welcome is sitting in the client socket; discard it
	readFrom(t, cli, time.Second)

	in := rr.WireInput{
		Yaw: 1.5, Pitch: -0.25, WX: 1, WY: 0, Jump: true, Fire: true,
		Weapon: rr.W_MGUN, Class: -1, GT: -1, Seq: 1, WI: 0, WV: -1,
		Collar: [3]int{9, 9, 9}, HasCollar: true,
	}
	cli.WriteToUDP(rr.EncodeInputPacket(nil, &in), srvAddr)
	drain(t, s)

	if !c.hasInput {
		t.Fatal("binary input not latched")
	}
	if c.input.Yaw != 1.5 || c.input.Pitch != -0.25 || !c.input.Jump || !c.input.Fire {
		t.Errorf("input = %+v", c.input)
	}
	if c.pulseWeapon != rr.W_MGUN {
		t.Errorf("pulseWeapon = %d, want %d", c.pulseWeapon, rr.W_MGUN)
	}
	if c.collar != [3]byte{9, 9, 9} {
		t.Errorf("collar = %v", c.collar)
	}
}

// A legacy JSON client must keep working and still receive JSON snapshots.
func TestLegacyJSONStillWorks(t *testing.T) {
	s, cli, srvAddr := pipePair(t)
	cli.WriteToUDP([]byte(`{"t":"join","name":"legacy","team":0}`), srvAddr)
	drain(t, s)
	var c *client
	for _, cc := range s.clients {
		c = cc
	}
	if c == nil || c.binary {
		t.Fatalf("legacy client: %+v", c)
	}
	readFrom(t, cli, time.Second) // welcome
	s.game.MakeSnapshotInto(&s.snapBuf, 5, nil)
	s.broadcast(&s.snapBuf)
	raw := readFrom(t, cli, time.Second)
	if rr.IsBinary(raw) {
		t.Error("legacy client received a binary snapshot")
	}
	if raw[0] != '{' {
		t.Errorf("legacy snapshot is not JSON: %q", raw[:min(20, len(raw))])
	}
}

// MakeSnapshotInto must reuse the snapshot's slice capacity across calls.
func TestSnapshotBufferReused(t *testing.T) {
	g := rr.NewGameWith(rr.Config{}, randSeed(1))
	g.AddPlayerID(1, "a", 0)
	g.AddPlayerID(2, "b", 1)
	var s rr.Snapshot
	g.MakeSnapshotInto(&s, 1, nil)
	if len(s.Actors) != 2 {
		t.Fatalf("actors = %d", len(s.Actors))
	}
	ptr := &s.Actors[0]
	g.MakeSnapshotInto(&s, 2, nil)
	if len(s.Actors) != 2 {
		t.Fatalf("actors after reuse = %d", len(s.Actors))
	}
	if &s.Actors[0] != ptr {
		t.Error("MakeSnapshotInto allocated a new actor slice")
	}
	// the standalone wrapper must still return an independent snapshot
	a := g.MakeSnapshot(1, nil)
	b := g.MakeSnapshot(2, nil)
	if &a.Actors[0] == &b.Actors[0] {
		t.Error("MakeSnapshot aliases between calls")
	}
}

// InterpActorsFrom must blend between the two supplied position sets.
func TestInterpActorsFrom(t *testing.T) {
	g := rr.NewGameWith(rr.Config{}, randSeed(1))
	g.AddPlayerID(1, "local", 0)
	g.AddPlayerID(2, "remote", 1)
	prev := map[int][3]float64{1: {0, 0, 0}, 2: {0, 0, 0}}
	cur := map[int][3]float64{1: {100, 0, 0}, 2: {10, 0, 0}}
	g.InterpActorsFrom(prev, cur, 0.25, 1)
	for _, a := range g.Actors {
		if a.ID == 2 {
			if a.Pos.X != 2.5 {
				t.Errorf("remote x = %v, want 2.5", a.Pos.X)
			}
		}
		if a.ID == 1 && a.Pos.X == 25 {
			t.Error("local actor was interpolated")
		}
	}
}

// A defuse server must send the bomb/round state in the snapshot.
func TestBinaryDefuseSnapshot(t *testing.T) {
	s, cli, srvAddr := pipePair(t)
	// switch the server's game into defuse mode
	s.game = rr.NewGameWith(rr.Config{Mode: rr.MODE_DEFUSE, Map: "defuse_street", Bots: 0, Difficulty: rr.DIFF_NORMAL, FragLim: 8}, randSeed(3))
	cli.WriteToUDP(rr.EncodeJoinPacket(nil, "tammie", rr.DEF_ATK, [3]int{1, 2, 3}), srvAddr)
	drain(t, s)
	readFrom(t, cli, time.Second) // welcome

	// run a few ticks so round 1 opens and the phase advances
	for i := 0; i < 30; i++ {
		s.game.Update(1.0 / 60)
	}
	s.game.MakeSnapshotInto(&s.snapBuf, 5, nil)
	s.broadcast(&s.snapBuf)
	snap, _, err := rr.DecodeSnapPacket(readFrom(t, cli, time.Second))
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !snap.Defuse.Active {
		t.Fatal("defuse block not active in snapshot")
	}
	if snap.Defuse.Round != 1 {
		t.Errorf("round = %d, want 1", snap.Defuse.Round)
	}
	if snap.Defuse.SiteR <= 0 || snap.Defuse.Sites[0] == [3]float64{} {
		t.Errorf("sites missing: %+v", snap.Defuse)
	}
}
