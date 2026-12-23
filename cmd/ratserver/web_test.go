package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	rr "ratratrat"
)

// pumpWeb runs the server-goroutine side of the web channel, the way the
// main select loop does.
func pumpWeb(t *testing.T, s *Server) {
	t.Helper()
	go func() {
		for req := range s.web {
			req.done <- req.fn()
		}
	}()
}

func newWebTest(t *testing.T, mode string) (*Server, *httptest.Server) {
	t.Helper()
	cfg := defaultConfig()
	cfg.Bots = 4
	cfg.Mode = mode
	cfg.FragLimit = 5
	s := newServer(cfg, "")
	pumpWeb(t, s)
	ts := httptest.NewServer(webMux(s))
	t.Cleanup(ts.Close)
	return s, ts
}

func getState(t *testing.T, ts *httptest.Server) webState {
	t.Helper()
	resp, err := http.Get(ts.URL + "/api/state")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var st webState
	if err := json.NewDecoder(resp.Body).Decode(&st); err != nil {
		t.Fatal(err)
	}
	return st
}

func postJSON(t *testing.T, url string, body any) map[string]any {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return out
}

// The panel page must be served and the state endpoint must describe the
// game: mode, map list, settings and every actor.
func TestWebState(t *testing.T) {
	s, ts := newWebTest(t, "tdm")
	a := s.game.AddPlayerID(1000, "tammie", 0)
	// a joined human client, the way the UDP path registers one
	s.clients["127.0.0.1:1"] = &client{cid: 1000, name: "tammie", team: 0, joined: true, actor: a, hasInput: true}

	resp, err := http.Get(ts.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("GET / = %d", resp.StatusCode)
	}
	resp.Body.Close()

	st := getState(t, ts)
	if st.Mode != "tdm" || !st.TeamMode {
		t.Errorf("mode=%q teamMode=%v", st.Mode, st.TeamMode)
	}
	if len(st.Maps) == 0 {
		t.Error("no maps for the mode")
	}
	if st.Map == "" {
		t.Error("no map")
	}
	if st.Bots != 4 {
		t.Errorf("bots = %d", st.Bots)
	}
	humans, bots := 0, 0
	for _, p := range st.Players {
		if p.Bot {
			bots++
		} else {
			humans++
		}
	}
	if humans != 1 || bots != 4 {
		t.Errorf("players: %d humans, %d bots (want 1, 4)", humans, bots)
	}
}

// Dragging a rat onto a team column must actually move that actor.
func TestWebSetTeam(t *testing.T) {
	s, ts := newWebTest(t, "tdm")
	a := s.game.AddPlayerID(1000, "tammie", 0)
	// find a bot to move
	var bot *rr.Actor
	for _, ac := range s.game.Actors {
		if ac.IsBot {
			bot = ac
			break
		}
	}
	if bot == nil {
		t.Fatal("no bot")
	}
	from := bot.Team
	to := 1 - from
	out := postJSON(t, ts.URL+"/api/team", map[string]any{"id": bot.ID, "team": to})
	if out["ok"] != true {
		t.Fatalf("team move failed: %v", out)
	}
	if bot.Team != to {
		t.Errorf("bot team = %d, want %d", bot.Team, to)
	}
	if a.Team != 0 {
		t.Errorf("human team changed: %d", a.Team)
	}
	// a human can be moved too
	out = postJSON(t, ts.URL+"/api/team", map[string]any{"id": a.ID, "team": 1})
	if out["ok"] != true || a.Team != 1 {
		t.Errorf("human move: %v team=%d", out, a.Team)
	}
	// DM has no teams
	s2, ts2 := newWebTest(t, "dm")
	id := s2.game.AddPlayerID(1000, "tammie", -1).ID
	out = postJSON(t, ts2.URL+"/api/team", map[string]any{"id": id, "team": 0})
	if out["ok"] != false {
		t.Errorf("team move accepted in dm: %v", out)
	}
}

// Changing settings must apply them and rebuild the game.
func TestWebSettings(t *testing.T) {
	s, ts := newWebTest(t, "dm")
	postJSON(t, ts.URL+"/api/settings", map[string]any{
		"mode": "ctf", "bots": 2, "difficulty": "hard", "fragLimit": 7,
		"darkness": 0.5, "fog": 0.25, "nametags": false, "regen": false,
		"flashlight": true, "classMode": true, "hostname": "rat den",
	})
	st := getState(t, ts)
	if st.Mode != "ctf" || !st.TeamMode {
		t.Errorf("mode=%q", st.Mode)
	}
	if st.Bots != 2 || st.Difficulty != "hard" || st.FragLimit != 7 {
		t.Errorf("bots=%d diff=%q frag=%d", st.Bots, st.Difficulty, st.FragLimit)
	}
	if st.Darkness != 0.5 || st.Fog != 0.25 || st.Nametags || st.Regen || !st.Flashlight || !st.ClassMode {
		t.Errorf("flags: %+v", st)
	}
	if st.Hostname != "rat den" {
		t.Errorf("hostname = %q", st.Hostname)
	}
	if s.cfg.Mode != "ctf" || s.cfg.Bots != 2 {
		t.Errorf("cfg not updated: %+v", s.cfg)
	}
	// the rebuilt game reflects the settings
	if s.game.Mode != rr.MODE_CTF || s.game.FragLim != 7 {
		t.Errorf("game mode=%d fraglim=%d", s.game.Mode, s.game.FragLim)
	}
}

// The console endpoint must reach the console handler and refuse quit.
func TestWebCommand(t *testing.T) {
	s, ts := newWebTest(t, "dm")
	out := postJSON(t, ts.URL+"/api/command", map[string]any{"line": "mode tdm"})
	if out["ok"] != true {
		t.Fatalf("command rejected: %v", out)
	}
	if s.cfg.Mode != "tdm" {
		t.Errorf("mode after command = %q", s.cfg.Mode)
	}
	out = postJSON(t, ts.URL+"/api/command", map[string]any{"line": "quit"})
	if out["ok"] != false {
		t.Errorf("quit accepted over the web: %v", out)
	}
}

// Defuse team moves: the bomb carrier drops the bomb and the class is reset
// to one legal for the new side.
func TestWebSetTeamDefuse(t *testing.T) {
	s, ts := newWebTest(t, "defuse")
	s.game.Update(1.0 / 60) // opens round 1
	var carrier *rr.Actor
	for _, a := range s.game.Actors {
		if a.ID == s.game.Def.Bomb.Carrier {
			carrier = a
		}
	}
	if carrier == nil {
		t.Fatal("no carrier")
	}
	carrier.Alive = true
	out := postJSON(t, ts.URL+"/api/team", map[string]any{"id": carrier.ID, "team": 1})
	if out["ok"] != true {
		t.Fatalf("defuse team move failed: %v", out)
	}
	if carrier.Team != 1 {
		t.Errorf("carrier team = %d", carrier.Team)
	}
	if s.game.Def.Bomb.State == rr.BOMB_CARRIED && s.game.Def.Bomb.Carrier == carrier.ID {
		t.Error("carrier kept the bomb after switching sides")
	}
	if !s.game.ClassPickable(1, carrier.Class) {
		t.Errorf("carrier kept an illegal class %d for team 1", carrier.Class)
	}
}

// The orb setting must be exposed and toggleable from the panel, default off.
func TestWebOrbSetting(t *testing.T) {
	s, ts := newWebTest(t, "dm")
	if st := getState(t, ts); st.Orb {
		t.Fatal("orb on by default")
	}
	postJSON(t, ts.URL+"/api/settings", map[string]any{"orb": true})
	if st := getState(t, ts); !st.Orb {
		t.Error("orb did not turn on")
	}
	if !s.game.Orb {
		t.Error("game orb flag not set")
	}
	postJSON(t, ts.URL+"/api/settings", map[string]any{"orb": false})
	if st := getState(t, ts); st.Orb {
		t.Error("orb did not turn off")
	}
}

// Lives must be exposed and settable from the panel.
func TestWebLivesSetting(t *testing.T) {
	s, ts := newWebTest(t, "dm")
	if st := getState(t, ts); st.Lives != 0 {
		t.Fatalf("lives default = %d, want 0", st.Lives)
	}
	postJSON(t, ts.URL+"/api/settings", map[string]any{"lives": 3})
	if st := getState(t, ts); st.Lives != 3 {
		t.Errorf("lives = %d, want 3", st.Lives)
	}
	if s.game.Lives != 3 {
		t.Errorf("game lives = %d", s.game.Lives)
	}
}
