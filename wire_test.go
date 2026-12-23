package ratratrat

import (
	"encoding/json"
	"math"
	"testing"
)

// The binary snapshot must carry every field the JSON snapshot carries.
func TestWireSnapshotRoundTrip(t *testing.T) {
	s := Snapshot{
		Tick: 12345, Mode: 2, Time: 98.25, Wave: 3, FragLim: 20,
		Winner: "RED", Over: true, Scores: [2]int{7, 5},
		Actors: []ActorState{{
			ID: 4, Pos: [3]float64{1.5, -2.25, 30.125}, Vel: [3]float64{0.5, 0, -1.5},
			Yaw: 1.25, Pitch: -0.5, Health: 87, Alive: true, Weapon: W_RAIL, Team: 1,
			Frags: 9, Deaths: 4, Carrying: 7, HurtFlash: 0.25, Name: "tammie",
			Color: [3]byte{255, 0, 128}, Collar: [3]byte{1, 2, 3}, Flashlight: true,
			Class: 2, MustPick: true, Sliding: true, Blind: 0.75, GrenadeAmmo: 3,
			GrenadeRegen: 1.25, RailStreak: 2, RailFree: 1, WallRun: true,
			WallRoll: 0.33, MaxHealth: 150, Loadout: []int{W_RAIL, W_SHOTGUN},
			IsBot: true, Cool: [NUMW]float64{0, 0.5, 0, 0, 0, 0, 0, 0, 0, 1.5, 0},
		}},
		Orbs:   []OrbState{{Pos: [3]float64{1, 2, 3}}},
		Gren:   []GrenadeState{{Pos: [3]float64{4, 5, 6}, Fuse: 1.5, Kind: 2, Armed: true, Stuck: true, Radius: 5}},
		Smokes: []SmokeState{{Pos: [3]float64{7, 8, 9}, Radius: 6, Life: 3, Max: 8}},
		Fires:  []FireState{{Pos: [3]float64{10, 11, 12}, Radius: 4, Life: 2, Max: 6}},
		Lights: []LightState{{Pos: [3]float64{13, 14, 15}, Life: 0.4, Max: 0.5, Radius: 20, Strength: 1.5, Col: [3]byte{9, 8, 7}}},
		Flags: [2]FlagState{
			{Pos: [3]float64{20, 21, 22}, AtBase: true, Carrier: 0, Team: 0},
			{Pos: [3]float64{23, 24, 25}, AtBase: false, Carrier: 4, Team: 1},
		},
		Events: []Event{{Kind: "hit", Pos: Vec3{1, 2, 3}, Actor: 4, Count: 2}},
		Msg:    "hello", MsgT: 2.5,
		Feed:       []FeedMsg{{Text: "tammie fragged bot", Life: 3}},
		Flashlight: true, Darkness: 0.5, Fog: 0.25, ClassMode: true,
		MapName: "arena", NoNametags: true, NoRegen: true, ScoreFlash: 0.75, ScoreTeam: 1,
		Defuse: DefuseSnap{
			Active: true, Phase: DEF_LIVE, Round: 4, PhaseT: 1.5, RoundT: 62.25,
			BombPos: [3]float64{11, 22, 0}, BombSite: 1, BombState: BOMB_PLANTED,
			Fuse: 17.5, Arm: 1.25, Defuse: 2.5, Carrier: 4, Defuser: 7, RoundWin: 1,
			Sites: [][3]float64{{-20, 10, 0}, {20, 10, 0}, {40, -10, 0}}, SiteR: 5,
		},
	}
	enc := EncodeSnapPacket(nil, &s, 999)
	got, st, err := DecodeSnapPacket(enc)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if st != 999 {
		t.Errorf("st = %d, want 999", st)
	}
	if got.Tick != s.Tick || got.Mode != s.Mode || got.Time != s.Time || got.Wave != s.Wave ||
		got.FragLim != s.FragLim || got.Winner != s.Winner || got.Over != s.Over || got.Scores != s.Scores {
		t.Errorf("header mismatch: %+v", got)
	}
	if len(got.Actors) != 1 {
		t.Fatalf("actors = %d", len(got.Actors))
	}
	a, b := got.Actors[0], s.Actors[0]
	if a.ID != b.ID || a.Name != b.Name || a.Health != b.Health || a.Weapon != b.Weapon ||
		a.Team != b.Team || a.Frags != b.Frags || a.Deaths != b.Deaths || a.Carrying != b.Carrying ||
		a.Color != b.Color || a.Collar != b.Collar || a.Class != b.Class || a.MaxHealth != b.MaxHealth ||
		a.Alive != b.Alive || a.Flashlight != b.Flashlight || a.MustPick != b.MustPick ||
		a.Sliding != b.Sliding || a.WallRun != b.WallRun || a.IsBot != b.IsBot {
		t.Errorf("actor scalar mismatch:\n got %+v\nwant %+v", a, b)
	}
	if a.Blind != b.Blind || a.GrenadeAmmo != b.GrenadeAmmo || a.RailStreak != b.RailStreak ||
		a.RailFree != b.RailFree || a.GrenadeRegen != b.GrenadeRegen || a.HurtFlash != b.HurtFlash {
		t.Errorf("actor state mismatch: %+v vs %+v", a, b)
	}
	for i := 0; i < 3; i++ {
		if math.Abs(a.Pos[i]-b.Pos[i]) > 1e-4 || math.Abs(a.Vel[i]-b.Vel[i]) > 1e-4 {
			t.Errorf("vec[%d] = %v/%v, want %v/%v", i, a.Pos[i], a.Vel[i], b.Pos[i], b.Vel[i])
		}
	}
	if a.Yaw != b.Yaw || a.Pitch != b.Pitch {
		t.Errorf("angles %v %v", a.Yaw, a.Pitch)
	}
	if len(a.Loadout) != len(b.Loadout) || a.Loadout[0] != W_RAIL || a.Loadout[1] != W_SHOTGUN {
		t.Errorf("loadout %v", a.Loadout)
	}
	for i := range b.Cool {
		if a.Cool[i] != b.Cool[i] {
			t.Errorf("cool[%d] = %v, want %v", i, a.Cool[i], b.Cool[i])
		}
	}
	if len(got.Orbs) != 1 || len(got.Gren) != 1 || len(got.Smokes) != 1 || len(got.Fires) != 1 ||
		len(got.Lights) != 1 || len(got.Events) != 1 || len(got.Feed) != 1 {
		t.Errorf("entity counts: %d %d %d %d %d %d %d",
			len(got.Orbs), len(got.Gren), len(got.Smokes), len(got.Fires), len(got.Lights), len(got.Events), len(got.Feed))
	}
	if got.Gren[0].Kind != 2 || !got.Gren[0].Armed || !got.Gren[0].Stuck || got.Gren[0].Fuse != 1.5 {
		t.Errorf("grenade %+v", got.Gren[0])
	}
	if got.Flags[1].Carrier != 4 || got.Flags[1].AtBase || got.Flags[0].AtBase != true {
		t.Errorf("flags %+v", got.Flags)
	}
	if got.Events[0].Kind != "hit" || got.Events[0].Count != 2 || got.Events[0].Actor != 4 {
		t.Errorf("event %+v", got.Events[0])
	}
	if !got.Defuse.Active || got.Defuse.Phase != DEF_LIVE || got.Defuse.Round != 4 ||
		got.Defuse.RoundT != 62.25 || got.Defuse.BombSite != 1 || got.Defuse.BombState != BOMB_PLANTED ||
		got.Defuse.Fuse != 17.5 || got.Defuse.Carrier != 4 || got.Defuse.Defuser != 7 ||
		got.Defuse.RoundWin != 1 || len(got.Defuse.Sites) != 3 || got.Defuse.Sites[1][0] != 20 ||
		got.Defuse.Sites[2][1] != -10 || got.Defuse.SiteR != 5 {
		t.Errorf("defuse block mismatch: %+v", got.Defuse)
	}
	if got.Msg != "hello" || got.MsgT != 2.5 || got.Feed[0].Text != "tammie fragged bot" ||
		got.MapName != "arena" || !got.NoNametags || !got.NoRegen || !got.ClassMode ||
		!got.Flashlight || got.Darkness != 0.5 || got.Fog != 0.25 || got.ScoreTeam != 1 {
		t.Errorf("tail mismatch: %+v", got)
	}
}

// Input must round-trip exactly, including the float64 aim fields (the
// recoil-aim test compares them to 1e-6) and every pulse id.
func TestWireInputRoundTrip(t *testing.T) {
	in := WireInput{
		Yaw: 1.2345678901234, Pitch: -0.9876543210987, WX: 0.5, WY: -0.25,
		Jump: true, Dash: true, Fire: true, Orb: false, Grenade: true,
		Flashlight: true, Hold: true, Slide: true, JumpPress: true,
		Weapon: 7, Class: 2, GT: 3, Seq: 99, OI: 4, FLI: 5, JPI: 6, WI: 7, WV: 8,
		Echo: 1766400000000, FAI: 12, FAP: 0.3141592653589793, FAY: -1.5,
		Collar: [3]int{11, 22, 33}, HasCollar: true,
	}
	enc := EncodeInputPacket(nil, &in)
	got, err := DecodeInputPacket(enc)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got != in {
		t.Errorf("round trip mismatch:\n got %+v\nwant %+v", got, in)
	}
	// binary must be much smaller than the JSON it replaces
	if len(enc) > 130 {
		t.Errorf("input packet %d bytes, expected <=130", len(enc))
	}
}

func TestWireJoinWelcomeReject(t *testing.T) {
	name, team, collar, err := DecodeJoinPacket(EncodeJoinPacket(nil, "tammie", 1, [3]int{4, 5, 6}))
	if err != nil || name != "tammie" || team != 1 || collar != [3]int{4, 5, 6} {
		t.Errorf("join: %q %d %v %v", name, team, collar, err)
	}
	id, mode, tr, err := DecodeWelcomePacket(EncodeWelcomePacket(nil, 42, 3, 120))
	if err != nil || id != 42 || mode != 3 || tr != 120 {
		t.Errorf("welcome: %d %d %d %v", id, mode, tr, err)
	}
	r, err := DecodeRejectPacket(EncodeRejectPacket(nil, "full"))
	if err != nil || r != "full" {
		t.Errorf("reject: %q %v", r, err)
	}
	if !IsBinary(EncodeInputPacket(nil, &WireInput{})) {
		t.Error("IsBinary rejected a binary packet")
	}
	if IsBinary([]byte(`{"t":"input"}`)) {
		t.Error("IsBinary accepted JSON")
	}
}

// Truncated datagrams must error rather than panic.
func TestWireTruncated(t *testing.T) {
	full := EncodeSnapPacket(nil, &Snapshot{
		Actors: []ActorState{{ID: 1, Name: "x"}},
		Events: []Event{{Kind: "hit"}},
	}, 1)
	for n := 3; n < len(full); n += 7 {
		if _, _, err := DecodeSnapPacket(full[:n]); err == nil {
			t.Errorf("truncated at %d/%d: no error", n, len(full))
		}
	}
	if _, err := DecodeInputPacket([]byte{WireMagic, WireVersion, WireTInput}); err == nil {
		t.Error("short input: no error")
	}
}

// JSON vs binary wire size for a representative 8-actor snapshot.
func TestWireSizeVsJSON(t *testing.T) {
	s := Snapshot{Tick: 4242, Mode: 0, Time: 120.5, FragLim: 15, Scores: [2]int{7, 5},
		MapName: "arena", Darkness: 0.4, Fog: 0.2, MsgT: 0, Flashlight: true}
	for i := 0; i < 8; i++ {
		s.Actors = append(s.Actors, ActorState{
			ID: 1000 + i, Name: "tammie", Pos: [3]float64{float64(i) * 3.5, 1.2, 22.75},
			Vel: [3]float64{1.5, 0, -2.25}, Yaw: 1.23, Pitch: -0.4, Health: 100, Alive: true,
			Weapon: W_RAIL, Team: i % 2, Frags: i, Deaths: i / 2, MaxHealth: 100,
			Color: [3]byte{255, 0, 128}, Cool: [NUMW]float64{}, IsBot: i > 0,
		})
	}
	js, _ := json.Marshal(map[string]any{"t": "snap", "snap": s, "st": 1766400000000})
	bin := EncodeSnapPacket(nil, &s, 1766400000000)
	t.Logf("8 actors: JSON %d bytes, binary %d bytes (%.1fx smaller)", len(js), len(bin), float64(len(js))/float64(len(bin)))
}
