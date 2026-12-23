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
	St     int64        `json:"st"`
}

// snapPos is one snapshot's actor positions, stamped with its arrival time.
// The ring of these is the jitter buffer: rendering happens at
// (now - 1.5 snapshot intervals) and interpolates between the two entries
// that bracket that time, so a late packet stalls nothing.
type snapPos struct {
	at  time.Time
	pos map[int][3]float64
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
	lastSt   int64 // server stamp of the newest snapshot (echoed back for RTT)

	// tickRate is the server's tick rate, learned from the welcome packet.
	// Input is sent at this rate (with edges sent immediately) instead of
	// every render tick.
	tickRate int
	lastSend time.Time
	edgeSig  int
	sendBuf  []byte

	// jitter buffer: last few snapshots' actor positions, oldest first
	hist []snapPos

	// fire aim: the exact pitch/yaw the client used for its most recent
	// predicted shot. Recoil is applied to the view right after the shot, so
	// the packets that follow carry the kicked angle — the server must fire
	// with this aim, not the newest packet's.
	fireAimP  float64
	fireAimY  float64
	fireAimID int

	// input sequencing / idempotent pulses (see ratserver inputMsg)
	seq       int
	orbID     int
	flashID   int
	jumpID    int
	dropID    int
	buildID   int
	weaponID  int
	weaponSel int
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
		snapInterval: 1.0 / 60.0,
		tickRate:     60,
	}
	c.lastJoin = time.Now().Add(-time.Second)
	go c.readLoop()
	return c, nil
}

// noteSnapLocked records a freshly decoded snapshot: cadence estimate,
// jitter-buffer entry, latest pointer. Caller holds c.mu.
func (c *NetClient) noteSnapLocked(s *rr.Snapshot, now time.Time) {
	if !c.lastSnapTime.IsZero() {
		// track the real arrival cadence so interpolation matches
		// whatever rate the server is actually running at
		d := now.Sub(c.lastSnapTime).Seconds()
		if d > 0.002 && d < 0.5 {
			c.snapInterval = c.snapInterval*0.85 + d*0.15
		}
	}
	pos := make(map[int][3]float64, len(s.Actors))
	for _, a := range s.Actors {
		pos[a.ID] = a.Pos
	}
	c.hist = append(c.hist, snapPos{at: now, pos: pos})
	if len(c.hist) > 6 {
		// keep the newest four, copying down in place
		n := len(c.hist)
		copy(c.hist, c.hist[n-4:])
		c.hist = c.hist[:4]
	}
	c.latest = s
	c.lastSnapTime = now
}

func (c *NetClient) readLoop() {
	buf := make([]byte, 65535)
	for {
		n, err := c.conn.Read(buf)
		if err != nil {
			return
		}
		if rr.IsBinary(buf[:n]) {
			c.readBinary(buf[:n])
			continue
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
			if m.St > 0 {
				c.lastSt = m.St
			}
			if m.Snap != nil {
				c.noteSnapLocked(m.Snap, time.Now())
			}
		case "reject":
			c.errMsg = m.Reason
		}
		c.mu.Unlock()
	}
}

// readBinary handles one binary (v1) datagram.
func (c *NetClient) readBinary(b []byte) {
	switch b[2] {
	case rr.WireTWelcome:
		id, _, tr, err := rr.DecodeWelcomePacket(b)
		if err != nil {
			return
		}
		c.mu.Lock()
		c.id = id
		c.haveID = true
		if tr > 0 {
			c.tickRate = tr
		}
		c.mu.Unlock()
	case rr.WireTSnap:
		snap, st, err := rr.DecodeSnapPacket(b)
		if err != nil {
			return
		}
		c.mu.Lock()
		if st > 0 {
			c.lastSt = st
		}
		c.noteSnapLocked(&snap, time.Now())
		c.mu.Unlock()
	case rr.WireTReject:
		if reason, err := rr.DecodeRejectPacket(b); err == nil {
			c.mu.Lock()
			c.errMsg = reason
			c.mu.Unlock()
		}
	}
}

func (c *NetClient) Close() {
	if c.conn != nil {
		// tell the server we are leaving so the scoreboard clears at once
		c.conn.Write(rr.EncodeLeavePacket(nil))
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

// InterpPair returns the two snapshot position sets that bracket the render
// time (now minus 1.5 snapshot intervals) and the blend factor between them.
// Rendering slightly in the past is what absorbs arrival jitter: a late
// packet leaves the previous pair on screen instead of freezing an actor.
func (c *NetClient) InterpPair() (prev, cur map[int][3]float64, t float64, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := len(c.hist)
	if n == 0 {
		return nil, nil, 0, false
	}
	if n == 1 {
		return c.hist[0].pos, c.hist[0].pos, 1, true
	}
	rt := time.Now().Add(-time.Duration(c.snapInterval * 1.5 * float64(time.Second)))
	for i := 0; i < n-1; i++ {
		if !rt.After(c.hist[i+1].at) {
			span := c.hist[i+1].at.Sub(c.hist[i].at).Seconds()
			if span <= 0 {
				return c.hist[i].pos, c.hist[i+1].pos, 1, true
			}
			tt := rt.Sub(c.hist[i].at).Seconds() / span
			if tt < 0 {
				tt = 0
			}
			if tt > 1 {
				tt = 1
			}
			return c.hist[i].pos, c.hist[i+1].pos, tt, true
		}
	}
	// render time is past the newest snapshot: hold the last pair
	return c.hist[n-2].pos, c.hist[n-1].pos, 1, true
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

// NoteFire records the aim the client fired with this tick. Called before
// the recoil kick is applied, so the value is the crosshair angle at click
// time. The server fires with this aim instead of the recoiled one.
func (c *NetClient) NoteFire(pitch, yaw float64) {
	c.fireAimID++
	c.fireAimP = pitch
	c.fireAimY = yaw
}

func (c *NetClient) SendInput(in rr.Input) {
	now := time.Now()
	// bump a pulse id on every edge; the latest id is repeated in every
	// packet so a lost or reordered datagram can never eat a keypress
	if in.Orb {
		c.orbID++
	}
	if in.Flashlight {
		c.flashID++
	}
	if in.JumpPress {
		c.jumpID++
	}
	if in.Drop {
		c.dropID++
	}
	if in.Build {
		c.buildID++
	}
	if in.Weapon >= 0 && in.Weapon != c.weaponSel {
		c.weaponSel = in.Weapon
		c.weaponID++
	}
	// Steady-state input goes out at the server's tick rate: anything faster
	// is decoded and thrown away. Edge events (a press, a shot, a weapon
	// switch) bypass the rate limit so they are never delayed a tick.
	edgeSig := c.orbID*73856093 ^ c.flashID*19349663 ^ c.jumpID*83492791 ^
		c.weaponID*2654435761 ^ c.fireAimID*40503 ^ c.dropID*99991 ^ c.buildID*7919

	// snapshot the fields the reader goroutine owns
	c.mu.Lock()
	tickRate := c.tickRate
	echo := c.lastSt
	haveID := c.haveID
	// if the server went quiet, re-join with the same identity
	if haveID && !c.lastSnapTime.IsZero() && now.Sub(c.lastSnapTime) > 1500*time.Millisecond {
		c.haveID = false
		haveID = false
		c.lastJoin = time.Now().Add(-time.Second)
	}
	c.mu.Unlock()

	interval := time.Second / time.Duration(tickRate)
	if interval <= 0 {
		interval = time.Second / 60
	}
	if !c.lastSend.IsZero() && now.Sub(c.lastSend) < interval && edgeSig == c.edgeSig {
		return
	}
	c.lastSend = now
	c.edgeSig = edgeSig

	c.seq++
	seq, orbID, flashID, jumpID, weaponID, weaponSel :=
		c.seq, c.orbID, c.flashID, c.jumpID, c.weaponID, c.weaponSel
	fireAimID, fireAimP, fireAimY := c.fireAimID, c.fireAimP, c.fireAimY
	if !haveID {
		if now.Sub(c.lastJoin) > 200*time.Millisecond {
			c.lastJoin = now
			c.sendBuf = rr.EncodeJoinPacket(c.sendBuf[:0], c.name, c.team,
				[3]int{int(settings.Collar[0]), int(settings.Collar[1]), int(settings.Collar[2])})
			c.conn.Write(c.sendBuf)
		}
		return
	}
	wi := rr.WireInput{
		Yaw: in.Yaw, Pitch: in.Pitch, WX: in.WishX, WY: in.WishY,
		Jump: in.Jump, Dash: in.Dash, Fire: in.Fire, Orb: in.Orb,
		Grenade: in.Grenade, Flashlight: in.Flashlight,
		Hold: classPickOpen, Slide: in.Slide, JumpPress: in.JumpPress, Use: in.Use,
		Drop: in.Drop, Build: in.Build,
		Weapon: in.Weapon, Class: netClassPick, GT: in.GrenadeType,
		Seq: seq, OI: orbID, FLI: flashID, JPI: jumpID, WI: weaponID, WV: weaponSel,
		Echo: echo, FAI: fireAimID, FAP: fireAimP, FAY: fireAimY,
		DI: c.dropID, BI: c.buildID,
		Collar:    [3]int{int(settings.Collar[0]), int(settings.Collar[1]), int(settings.Collar[2])},
		HasCollar: true,
	}
	c.sendBuf = rr.EncodeInputPacket(c.sendBuf[:0], &wi)
	c.conn.Write(c.sendBuf)
}
