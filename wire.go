package ratratrat

// Binary wire protocol.
//
// Every datagram starts with a 3-byte header: magic (0x52 'R'), version, type.
// A receiver that sees anything else (no magic byte) falls back to the legacy
// JSON encoding, so old clients and the JSON round-trip tests keep working.
//
// Layout is little-endian. Positions/angles/velocities are float32 on the wire
// (sub-millimetre at arena scale); clock and aim values stay float64 because
// they are compared for equality or fed to the hit test.

import (
	"encoding/binary"
	"errors"
	"math"
)

const (
	// WireMagic is the first byte of every binary datagram.
	WireMagic = 0x52
	// WireVersion is the current binary protocol version.
	WireVersion = 1
)

// Binary message types.
const (
	WireTInput   = 1
	WireTJoin    = 2
	WireTLeave   = 3
	WireTSnap    = 10
	WireTWelcome = 11
	WireTReject  = 12
)

var errWireShort = errors.New("wire: truncated packet")

// ---------------------------------------------------------------- primitives

type wireBuf struct{ b []byte }

func (w *wireBuf) u8(v uint8)   { w.b = append(w.b, v) }
func (w *wireBuf) u16(v uint16) { w.b = binary.LittleEndian.AppendUint16(w.b, v) }
func (w *wireBuf) u32(v uint32) { w.b = binary.LittleEndian.AppendUint32(w.b, v) }
func (w *wireBuf) u64(v uint64) { w.b = binary.LittleEndian.AppendUint64(w.b, v) }
func (w *wireBuf) i32(v int32)  { w.u32(uint32(v)) }
func (w *wireBuf) f32(v float64) {
	w.u32(math.Float32bits(float32(v)))
}
func (w *wireBuf) f64(v float64) { w.u64(math.Float64bits(v)) }
func (w *wireBuf) str(s string) {
	if len(s) > 0xffff {
		s = s[:0xffff]
	}
	w.u16(uint16(len(s)))
	w.b = append(w.b, s...)
}

type wireReader struct {
	b   []byte
	i   int
	err error
}

func (r *wireReader) need(n int) bool {
	if r.err != nil {
		return false
	}
	if r.i+n > len(r.b) {
		r.err = errWireShort
		return false
	}
	return true
}
func (r *wireReader) u8() uint8 {
	if !r.need(1) {
		return 0
	}
	v := r.b[r.i]
	r.i++
	return v
}
func (r *wireReader) u16() uint16 {
	if !r.need(2) {
		return 0
	}
	v := binary.LittleEndian.Uint16(r.b[r.i:])
	r.i += 2
	return v
}
func (r *wireReader) u32() uint32 {
	if !r.need(4) {
		return 0
	}
	v := binary.LittleEndian.Uint32(r.b[r.i:])
	r.i += 4
	return v
}
func (r *wireReader) u64() uint64 {
	if !r.need(8) {
		return 0
	}
	v := binary.LittleEndian.Uint64(r.b[r.i:])
	r.i += 8
	return v
}
func (r *wireReader) i32() int32 { return int32(r.u32()) }
func (r *wireReader) f32() float64 {
	return float64(math.Float32frombits(r.u32()))
}
func (r *wireReader) f64() float64 { return math.Float64frombits(r.u64()) }
func (r *wireReader) str() string {
	n := int(r.u16())
	if r.err != nil || n < 0 {
		return ""
	}
	if !r.need(n) {
		return ""
	}
	s := string(r.b[r.i : r.i+n])
	r.i += n
	return s
}

func header(dst []byte, typ uint8) []byte {
	return append(dst, WireMagic, WireVersion, typ)
}

// IsBinary reports whether a datagram uses the binary protocol.
func IsBinary(b []byte) bool {
	return len(b) >= 3 && b[0] == WireMagic
}

// --------------------------------------------------------------- input packet

// WireInput is the decoded form of an input datagram.
type WireInput struct {
	Yaw, Pitch  float64
	WX, WY      float64
	Jump, Dash  bool
	Fire, Orb   bool
	Grenade     bool
	Flashlight  bool
	Hold, Slide bool
	JumpPress   bool
	Use         bool
	Drop        bool
	Build       bool
	Weapon      int
	Class       int
	GT          int
	Seq         int
	OI, FLI     int
	JPI, WI, WV int
	Echo        int64
	FAI         int
	DI, BI      int
	FAP, FAY    float64
	Collar      [3]int
	HasCollar   bool
}

const (
	wfJump = 1 << iota
	wfDash
	wfFire
	wfOrb
	wfGrenade
	wfFlashlight
	wfHold
	wfSlide
	wfJumpPress
	wfCollar
	wfUse
	wfDrop
	wfBuild
)

// EncodeInputPacket appends a binary input datagram to dst.
func EncodeInputPacket(dst []byte, in *WireInput) []byte {
	dst = header(dst, WireTInput)
	w := wireBuf{b: dst}
	w.f64(in.Yaw)
	w.f64(in.Pitch)
	w.f64(in.WX)
	w.f64(in.WY)
	var fl uint16
	if in.Jump {
		fl |= wfJump
	}
	if in.Dash {
		fl |= wfDash
	}
	if in.Fire {
		fl |= wfFire
	}
	if in.Orb {
		fl |= wfOrb
	}
	if in.Grenade {
		fl |= wfGrenade
	}
	if in.Flashlight {
		fl |= wfFlashlight
	}
	if in.Hold {
		fl |= wfHold
	}
	if in.Slide {
		fl |= wfSlide
	}
	if in.JumpPress {
		fl |= wfJumpPress
	}
	if in.HasCollar {
		fl |= wfCollar
	}
	if in.Use {
		fl |= wfUse
	}
	if in.Drop {
		fl |= wfDrop
	}
	if in.Build {
		fl |= wfBuild
	}
	w.u16(fl)
	w.i32(int32(in.Weapon))
	w.i32(int32(in.Class))
	w.i32(int32(in.GT))
	w.u32(uint32(in.Seq))
	w.u32(uint32(in.OI))
	w.u32(uint32(in.FLI))
	w.u32(uint32(in.JPI))
	w.u32(uint32(in.WI))
	w.u32(uint32(in.WV))
	w.u64(uint64(in.Echo))
	w.u32(uint32(in.FAI))
	w.u32(uint32(in.DI))
	w.u32(uint32(in.BI))
	w.f64(in.FAP)
	w.f64(in.FAY)
	w.u8(uint8(in.Collar[0]))
	w.u8(uint8(in.Collar[1]))
	w.u8(uint8(in.Collar[2]))
	return w.b
}

// DecodeInputPacket parses a binary input datagram.
func DecodeInputPacket(src []byte) (WireInput, error) {
	var in WireInput
	if len(src) < 3 || src[0] != WireMagic || src[1] != WireVersion || src[2] != WireTInput {
		return in, errors.New("wire: not an input packet")
	}
	r := wireReader{b: src, i: 3}
	in.Yaw = r.f64()
	in.Pitch = r.f64()
	in.WX = r.f64()
	in.WY = r.f64()
	fl := r.u16()
	in.Jump = fl&wfJump != 0
	in.Dash = fl&wfDash != 0
	in.Fire = fl&wfFire != 0
	in.Orb = fl&wfOrb != 0
	in.Grenade = fl&wfGrenade != 0
	in.Flashlight = fl&wfFlashlight != 0
	in.Hold = fl&wfHold != 0
	in.Slide = fl&wfSlide != 0
	in.JumpPress = fl&wfJumpPress != 0
	in.HasCollar = fl&wfCollar != 0
	in.Use = fl&wfUse != 0
	in.Drop = fl&wfDrop != 0
	in.Build = fl&wfBuild != 0
	in.Weapon = int(r.i32())
	in.Class = int(r.i32())
	in.GT = int(r.i32())
	in.Seq = int(r.u32())
	in.OI = int(r.u32())
	in.FLI = int(r.u32())
	in.JPI = int(r.u32())
	in.WI = int(r.u32())
	in.WV = int(r.u32())
	in.Echo = int64(r.u64())
	in.FAI = int(r.u32())
	in.DI = int(r.u32())
	in.BI = int(r.u32())
	in.FAP = r.f64()
	in.FAY = r.f64()
	in.Collar[0] = int(r.u8())
	in.Collar[1] = int(r.u8())
	in.Collar[2] = int(r.u8())
	return in, r.err
}

// ----------------------------------------------------------------- join/leave

// EncodeJoinPacket appends a binary join datagram to dst.
func EncodeJoinPacket(dst []byte, name string, team int, collar [3]int) []byte {
	dst = header(dst, WireTJoin)
	w := wireBuf{b: dst}
	w.str(name)
	w.i32(int32(team))
	w.u8(uint8(collar[0]))
	w.u8(uint8(collar[1]))
	w.u8(uint8(collar[2]))
	return w.b
}

// DecodeJoinPacket parses a binary join datagram.
func DecodeJoinPacket(src []byte) (name string, team int, collar [3]int, err error) {
	if len(src) < 3 || src[0] != WireMagic || src[1] != WireVersion || src[2] != WireTJoin {
		return "", 0, collar, errors.New("wire: not a join packet")
	}
	r := wireReader{b: src, i: 3}
	name = r.str()
	team = int(r.i32())
	collar[0] = int(r.u8())
	collar[1] = int(r.u8())
	collar[2] = int(r.u8())
	return name, team, collar, r.err
}

// EncodeLeavePacket appends a binary leave datagram to dst.
func EncodeLeavePacket(dst []byte) []byte {
	return header(dst, WireTLeave)
}

// ---------------------------------------------------------- control messages

// EncodeWelcomePacket appends a binary welcome datagram to dst.
// tickRate tells the client how often to send input.
func EncodeWelcomePacket(dst []byte, id, mode, tickRate int) []byte {
	dst = header(dst, WireTWelcome)
	w := wireBuf{b: dst}
	w.i32(int32(id))
	w.i32(int32(mode))
	w.i32(int32(tickRate))
	return w.b
}

// DecodeWelcomePacket parses a binary welcome datagram.
func DecodeWelcomePacket(src []byte) (id, mode, tickRate int, err error) {
	if len(src) < 3 || src[0] != WireMagic || src[1] != WireVersion || src[2] != WireTWelcome {
		return 0, 0, 0, errors.New("wire: not a welcome packet")
	}
	r := wireReader{b: src, i: 3}
	id = int(r.i32())
	mode = int(r.i32())
	tickRate = int(r.i32())
	return id, mode, tickRate, r.err
}

// EncodeRejectPacket appends a binary reject datagram to dst.
func EncodeRejectPacket(dst []byte, reason string) []byte {
	dst = header(dst, WireTReject)
	w := wireBuf{b: dst}
	w.str(reason)
	return w.b
}

// DecodeRejectPacket parses a binary reject datagram.
func DecodeRejectPacket(src []byte) (string, error) {
	if len(src) < 3 || src[0] != WireMagic || src[1] != WireVersion || src[2] != WireTReject {
		return "", errors.New("wire: not a reject packet")
	}
	r := wireReader{b: src, i: 3}
	s := r.str()
	return s, r.err
}

// ------------------------------------------------------------ snapshot packet

// actor flag bits
const (
	afAlive = 1 << iota
	afFlashlight
	afMustPick
	afSliding
	afWallRun
	afIsBot
)

// EncodeSnapPacket appends a binary snapshot datagram to dst.
// st is the server timestamp (ms) the client echoes back for RTT estimation.
func EncodeSnapPacket(dst []byte, s *Snapshot, st int64) []byte {
	dst = header(dst, WireTSnap)
	w := wireBuf{b: dst}
	w.u64(uint64(st))
	w.u64(s.Tick)
	w.i32(int32(s.Mode))
	w.f64(s.Time)
	w.i32(int32(s.Wave))
	w.i32(int32(s.FragLim))
	w.i32(int32(s.DefFragLim))
	w.str(s.Winner)
	if s.Over {
		w.u8(1)
	} else {
		w.u8(0)
	}
	w.i32(int32(s.Scores[0]))
	w.i32(int32(s.Scores[1]))

	w.u16(uint16(len(s.Actors)))
	for i := range s.Actors {
		a := &s.Actors[i]
		w.i32(int32(a.ID))
		w.f32(a.Pos[0])
		w.f32(a.Pos[1])
		w.f32(a.Pos[2])
		w.f32(a.Vel[0])
		w.f32(a.Vel[1])
		w.f32(a.Vel[2])
		w.f32(a.Yaw)
		w.f32(a.Pitch)
		w.i32(int32(a.Health))
		var fl uint8
		if a.Alive {
			fl |= afAlive
		}
		if a.Flashlight {
			fl |= afFlashlight
		}
		if a.MustPick {
			fl |= afMustPick
		}
		if a.Sliding {
			fl |= afSliding
		}
		if a.WallRun {
			fl |= afWallRun
		}
		if a.IsBot {
			fl |= afIsBot
		}
		w.u8(fl)
		w.u8(uint8(a.Weapon))
		w.u8(uint8(a.Team))
		w.i32(int32(a.Frags))
		w.i32(int32(a.Deaths))
		w.i32(int32(a.Carrying))
		w.f32(a.HurtFlash)
		w.str(a.Name)
		w.u8(a.Color[0])
		w.u8(a.Color[1])
		w.u8(a.Color[2])
		w.u8(a.Collar[0])
		w.u8(a.Collar[1])
		w.u8(a.Collar[2])
		w.u8(uint8(a.Class))
		w.f32(a.Blind)
		w.i32(int32(a.GrenadeAmmo))
		w.f32(a.GrenadeRegen)
		w.i32(int32(a.RailStreak))
		w.i32(int32(a.RailFree))
		w.f32(a.WallRoll)
		w.i32(int32(a.MaxHealth))
		w.u8(uint8(len(a.Loadout)))
		for _, lw := range a.Loadout {
			w.u8(uint8(lw))
		}
		// Cool is sparse: a 16-bit mask of non-zero slots, then a float32 per
		// set bit. Most weapons are on cooldown 0, so this is usually 2 bytes
		// instead of NUMW*8 = 88.
		var mask uint16
		for k, cd := range a.Cool {
			if cd != 0 {
				mask |= 1 << uint(k)
			}
		}
		w.u16(mask)
		for k, cd := range a.Cool {
			if mask&(1<<uint(k)) != 0 {
				w.f32(cd)
			}
		}
	}

	w.u16(uint16(len(s.Orbs)))
	for _, o := range s.Orbs {
		w.f32(o.Pos[0])
		w.f32(o.Pos[1])
		w.f32(o.Pos[2])
	}
	w.u16(uint16(len(s.Gren)))
	for _, g := range s.Gren {
		w.f32(g.Pos[0])
		w.f32(g.Pos[1])
		w.f32(g.Pos[2])
		w.f32(g.Fuse)
		w.i32(int32(g.Kind))
		var fl uint8
		if g.Armed {
			fl |= 1
		}
		if g.Stuck {
			fl |= 2
		}
		w.u8(fl)
		w.f32(g.Radius)
	}
	w.u16(uint16(len(s.Smokes)))
	for _, sm := range s.Smokes {
		w.f32(sm.Pos[0])
		w.f32(sm.Pos[1])
		w.f32(sm.Pos[2])
		w.f32(sm.Radius)
		w.f32(sm.Life)
		w.f32(sm.Max)
	}
	w.u16(uint16(len(s.Fires)))
	for _, f := range s.Fires {
		w.f32(f.Pos[0])
		w.f32(f.Pos[1])
		w.f32(f.Pos[2])
		w.f32(f.Radius)
		w.f32(f.Life)
		w.f32(f.Max)
	}
	w.u16(uint16(len(s.Lights)))
	for _, L := range s.Lights {
		w.f32(L.Pos[0])
		w.f32(L.Pos[1])
		w.f32(L.Pos[2])
		w.f32(L.Life)
		w.f32(L.Max)
		w.f32(L.Radius)
		w.f32(L.Strength)
		w.u8(L.Col[0])
		w.u8(L.Col[1])
		w.u8(L.Col[2])
	}
	for i := 0; i < 2; i++ {
		f := s.Flags[i]
		w.f32(f.Pos[0])
		w.f32(f.Pos[1])
		w.f32(f.Pos[2])
		if f.AtBase {
			w.u8(1)
		} else {
			w.u8(0)
		}
		w.i32(int32(f.Carrier))
		w.i32(int32(f.Team))
	}
	w.u16(uint16(len(s.Events)))
	for _, e := range s.Events {
		w.str(e.Kind)
		w.f32(e.Pos.X)
		w.f32(e.Pos.Y)
		w.f32(e.Pos.Z)
		w.i32(int32(e.Actor))
		w.i32(int32(e.Count))
	}
	w.str(s.Msg)
	w.f32(s.MsgT)
	w.u16(uint16(len(s.Feed)))
	for _, f := range s.Feed {
		w.str(f.Text)
		w.f32(f.Life)
	}
	if s.Flashlight {
		w.u8(1)
	} else {
		w.u8(0)
	}
	w.f32(s.Darkness)
	w.f32(s.Fog)
	if s.ClassMode {
		w.u8(1)
	} else {
		w.u8(0)
	}
	w.str(s.MapName)
	if s.NoNametags {
		w.u8(1)
	} else {
		w.u8(0)
	}
	if s.NoRegen {
		w.u8(1)
	} else {
		w.u8(0)
	}
	w.f32(s.ScoreFlash)
	w.i32(int32(s.ScoreTeam))

	// defuse mode state
	d := &s.Defuse
	if d.Active {
		w.u8(1)
	} else {
		w.u8(0)
	}
	if d.Active {
		w.u8(uint8(d.Phase))
		w.i32(int32(d.Round))
		w.f32(d.PhaseT)
		w.f32(d.RoundT)
		w.f32(d.BombPos[0])
		w.f32(d.BombPos[1])
		w.f32(d.BombPos[2])
		w.f32(d.BombVel[0])
		w.f32(d.BombVel[1])
		w.f32(d.BombVel[2])
		w.i32(int32(d.BombSite))
		w.u8(uint8(d.BombState))
		w.f32(d.Fuse)
		w.f32(d.Arm)
		w.f32(d.Defuse)
		w.i32(int32(d.Carrier))
		w.i32(int32(d.Defuser))
		w.i32(int32(d.RoundWin))
		w.u8(uint8(len(d.Sites)))
		for _, s := range d.Sites {
			w.f32(s[0])
			w.f32(s[1])
			w.f32(s[2])
		}
		w.f32(d.SiteR)
	}
	return w.b
}

// DecodeSnapPacket parses a binary snapshot datagram.
// Returns the snapshot and the server timestamp it carried.
func DecodeSnapPacket(src []byte) (Snapshot, int64, error) {
	var s Snapshot
	if len(src) < 3 || src[0] != WireMagic || src[1] != WireVersion || src[2] != WireTSnap {
		return s, 0, errors.New("wire: not a snapshot packet")
	}
	r := wireReader{b: src, i: 3}
	st := int64(r.u64())
	s.Tick = r.u64()
	s.Mode = int(r.i32())
	s.Time = r.f64()
	s.Wave = int(r.i32())
	s.FragLim = int(r.i32())
	s.DefFragLim = int(r.i32())
	s.Winner = r.str()
	s.Over = r.u8() != 0
	s.Scores[0] = int(r.i32())
	s.Scores[1] = int(r.i32())

	na := int(r.u16())
	if na > 0 {
		s.Actors = make([]ActorState, na)
	}
	for i := 0; i < na && r.err == nil; i++ {
		a := &s.Actors[i]
		a.ID = int(r.i32())
		a.Pos[0] = r.f32()
		a.Pos[1] = r.f32()
		a.Pos[2] = r.f32()
		a.Vel[0] = r.f32()
		a.Vel[1] = r.f32()
		a.Vel[2] = r.f32()
		a.Yaw = r.f32()
		a.Pitch = r.f32()
		a.Health = int(r.i32())
		fl := r.u8()
		a.Alive = fl&afAlive != 0
		a.Flashlight = fl&afFlashlight != 0
		a.MustPick = fl&afMustPick != 0
		a.Sliding = fl&afSliding != 0
		a.WallRun = fl&afWallRun != 0
		a.IsBot = fl&afIsBot != 0
		a.Weapon = int(r.u8())
		a.Team = int(r.u8())
		a.Frags = int(r.i32())
		a.Deaths = int(r.i32())
		a.Carrying = int(r.i32())
		a.HurtFlash = r.f32()
		a.Name = r.str()
		a.Color[0] = r.u8()
		a.Color[1] = r.u8()
		a.Color[2] = r.u8()
		a.Collar[0] = r.u8()
		a.Collar[1] = r.u8()
		a.Collar[2] = r.u8()
		a.Class = int(r.u8())
		a.Blind = r.f32()
		a.GrenadeAmmo = int(r.i32())
		a.GrenadeRegen = r.f32()
		a.RailStreak = int(r.i32())
		a.RailFree = int(r.i32())
		a.WallRoll = r.f32()
		a.MaxHealth = int(r.i32())
		nl := int(r.u8())
		if nl > 0 {
			a.Loadout = make([]int, nl)
			for k := 0; k < nl; k++ {
				a.Loadout[k] = int(r.u8())
			}
		}
		mask := r.u16()
		for k := 0; k < NUMW; k++ {
			if mask&(1<<uint(k)) != 0 {
				a.Cool[k] = r.f32()
			}
		}
	}

	no := int(r.u16())
	if no > 0 {
		s.Orbs = make([]OrbState, no)
	}
	for i := 0; i < no && r.err == nil; i++ {
		s.Orbs[i].Pos[0] = r.f32()
		s.Orbs[i].Pos[1] = r.f32()
		s.Orbs[i].Pos[2] = r.f32()
	}
	ng := int(r.u16())
	if ng > 0 {
		s.Gren = make([]GrenadeState, ng)
	}
	for i := 0; i < ng && r.err == nil; i++ {
		g := &s.Gren[i]
		g.Pos[0] = r.f32()
		g.Pos[1] = r.f32()
		g.Pos[2] = r.f32()
		g.Fuse = r.f32()
		g.Kind = int(r.i32())
		fl := r.u8()
		g.Armed = fl&1 != 0
		g.Stuck = fl&2 != 0
		g.Radius = r.f32()
	}
	nsm := int(r.u16())
	if nsm > 0 {
		s.Smokes = make([]SmokeState, nsm)
	}
	for i := 0; i < nsm && r.err == nil; i++ {
		sm := &s.Smokes[i]
		sm.Pos[0] = r.f32()
		sm.Pos[1] = r.f32()
		sm.Pos[2] = r.f32()
		sm.Radius = r.f32()
		sm.Life = r.f32()
		sm.Max = r.f32()
	}
	nf := int(r.u16())
	if nf > 0 {
		s.Fires = make([]FireState, nf)
	}
	for i := 0; i < nf && r.err == nil; i++ {
		f := &s.Fires[i]
		f.Pos[0] = r.f32()
		f.Pos[1] = r.f32()
		f.Pos[2] = r.f32()
		f.Radius = r.f32()
		f.Life = r.f32()
		f.Max = r.f32()
	}
	nl := int(r.u16())
	if nl > 0 {
		s.Lights = make([]LightState, nl)
	}
	for i := 0; i < nl && r.err == nil; i++ {
		L := &s.Lights[i]
		L.Pos[0] = r.f32()
		L.Pos[1] = r.f32()
		L.Pos[2] = r.f32()
		L.Life = r.f32()
		L.Max = r.f32()
		L.Radius = r.f32()
		L.Strength = r.f32()
		L.Col[0] = r.u8()
		L.Col[1] = r.u8()
		L.Col[2] = r.u8()
	}
	for i := 0; i < 2; i++ {
		f := &s.Flags[i]
		f.Pos[0] = r.f32()
		f.Pos[1] = r.f32()
		f.Pos[2] = r.f32()
		f.AtBase = r.u8() != 0
		f.Carrier = int(r.i32())
		f.Team = int(r.i32())
	}
	ne := int(r.u16())
	if ne > 0 {
		s.Events = make([]Event, ne)
	}
	for i := 0; i < ne && r.err == nil; i++ {
		e := &s.Events[i]
		e.Kind = r.str()
		e.Pos.X = r.f32()
		e.Pos.Y = r.f32()
		e.Pos.Z = r.f32()
		e.Actor = int(r.i32())
		e.Count = int(r.i32())
	}
	s.Msg = r.str()
	s.MsgT = r.f32()
	nfeed := int(r.u16())
	if nfeed > 0 {
		s.Feed = make([]FeedMsg, nfeed)
	}
	for i := 0; i < nfeed && r.err == nil; i++ {
		s.Feed[i].Text = r.str()
		s.Feed[i].Life = r.f32()
	}
	s.Flashlight = r.u8() != 0
	s.Darkness = r.f32()
	s.Fog = r.f32()
	s.ClassMode = r.u8() != 0
	s.MapName = r.str()
	s.NoNametags = r.u8() != 0
	s.NoRegen = r.u8() != 0
	s.ScoreFlash = r.f32()
	s.ScoreTeam = int(r.i32())

	s.Defuse.Active = r.u8() != 0
	if s.Defuse.Active {
		d := &s.Defuse
		d.Phase = int(r.u8())
		d.Round = int(r.i32())
		d.PhaseT = r.f32()
		d.RoundT = r.f32()
		d.BombPos[0] = r.f32()
		d.BombPos[1] = r.f32()
		d.BombPos[2] = r.f32()
		d.BombVel[0] = r.f32()
		d.BombVel[1] = r.f32()
		d.BombVel[2] = r.f32()
		d.BombSite = int(r.i32())
		d.BombState = int(r.u8())
		d.Fuse = r.f32()
		d.Arm = r.f32()
		d.Defuse = r.f32()
		d.Carrier = int(r.i32())
		d.Defuser = int(r.i32())
		d.RoundWin = int(r.i32())
		ns := int(r.u8())
		if ns > 0 {
			d.Sites = make([][3]float64, ns)
		}
		for i := 0; i < ns && r.err == nil; i++ {
			d.Sites[i][0] = r.f32()
			d.Sites[i][1] = r.f32()
			d.Sites[i][2] = r.f32()
		}
		d.SiteR = r.f32()
	}
	return s, st, r.err
}
