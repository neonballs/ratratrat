package main

import (
	"encoding/binary"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sfxRate = 44100

var (
	audioCtx *audio.Context
	sfx      = map[string][]byte{}
	players  []*audio.Player
	sfxRng   = rand.New(rand.NewSource(99))
)

// synth builds a mono float buffer and encodes it as 16-bit stereo PCM.
func synth(dur float64, fn func(t float64, i int) float64) []byte {
	n := int(dur * sfxRate)
	buf := make([]byte, n*4)
	for i := 0; i < n; i++ {
		t := float64(i) / sfxRate
		s := fn(t, i)
		if s > 1 {
			s = 1
		}
		if s < -1 {
			s = -1
		}
		v := int16(s * 32000)
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(v))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(v))
	}
	return buf
}

// env is a simple linear decay envelope.
func env(t, dur, attack float64) float64 {
	if t < attack {
		return t / attack
	}
	x := (t - attack) / (dur - attack)
	if x < 0 {
		x = 0
	}
	if x > 1 {
		x = 1
	}
	return 1 - x
}

func initSFX() {
	audioCtx = audio.NewContext(sfxRate)

	// --- instagib rail: sharp descending zap ---
	sfx["rail"] = synth(0.32, func(t float64, i int) float64 {
		f := 1800 - 1400*t/0.32
		s := math.Sin(2*math.Pi*f*t) * 0.6
		s += math.Sin(2*math.Pi*f*2.01*t) * 0.25
		s += (sfxRng.Float64()*2 - 1) * 0.35 * math.Exp(-t*30)
		return s * env(t, 0.32, 0.002)
	})

	// --- shotgun: noise boom + low thump ---
	sfx["shotgun"] = synth(0.42, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * math.Exp(-t*13)
		th := math.Sin(2*math.Pi*(90-60*t)*t) * math.Exp(-t*9)
		return (n*0.75 + th*0.7) * env(t, 0.42, 0.001)
	})

	// --- machinegun: short click ---
	sfx["mgun"] = synth(0.11, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * math.Exp(-t*55)
		th := math.Sin(2*math.Pi*150*t) * math.Exp(-t*40)
		return (n*0.55 + th*0.5) * env(t, 0.11, 0.001)
	})

	// --- orb launch: rising whoosh ---
	sfx["orb"] = synth(0.3, func(t float64, i int) float64 {
		f := 220 + 700*t/0.3
		s := math.Sin(2*math.Pi*f*t) * 0.5
		s += (sfxRng.Float64()*2 - 1) * 0.2
		return s * env(t, 0.3, 0.02)
	})

	// --- orb impact: soft boom ---
	sfx["orbhit"] = synth(0.4, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * math.Exp(-t*11)
		th := math.Sin(2*math.Pi*(70-40*t)*t) * math.Exp(-t*7)
		return (n*0.4 + th*0.8) * env(t, 0.4, 0.004)
	})

	// --- dash: airy sweep ---
	sfx["dash"] = synth(0.22, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * 0.45 * math.Exp(-t*14)
		f := 500 + 300*t/0.22
		return (n + math.Sin(2*math.Pi*f*t)*0.25) * env(t, 0.22, 0.01)
	})

	// --- jump: short upward blip ---
	sfx["jump"] = synth(0.13, func(t float64, i int) float64 {
		f := 320 + 380*t/0.13
		return math.Sin(2*math.Pi*f*t) * 0.5 * env(t, 0.13, 0.004)
	})

	// --- land: low thud ---
	sfx["land"] = synth(0.16, func(t float64, i int) float64 {
		th := math.Sin(2*math.Pi*90*t) * math.Exp(-t*26)
		n := (sfxRng.Float64()*2 - 1) * 0.25 * math.Exp(-t*40)
		return (th*0.7 + n) * env(t, 0.16, 0.002)
	})

	// --- player hurt: harsh buzz ---
	sfx["hurt"] = synth(0.2, func(t float64, i int) float64 {
		s := math.Sin(2*math.Pi*110*t)*0.5 + math.Sin(2*math.Pi*113*t)*0.5
		n := (sfxRng.Float64()*2 - 1) * 0.4 * math.Exp(-t*25)
		return (s*0.6 + n) * env(t, 0.2, 0.002)
	})

	// --- death: falling tone ---
	sfx["death"] = synth(0.6, func(t float64, i int) float64 {
		f := 420 - 320*t/0.6
		s := math.Sin(2*math.Pi*f*t) * 0.6
		s += math.Sin(2*math.Pi*f*0.5*t) * 0.3
		return s * env(t, 0.6, 0.01)
	})

	// --- pickup / flag: two-note chime ---
	sfx["pickup"] = synth(0.35, func(t float64, i int) float64 {
		f := 660.0
		if t > 0.16 {
			f = 880.0
		}
		return math.Sin(2*math.Pi*f*t) * 0.5 * env(t, 0.35, 0.005)
	})

	// --- grenade throw: short whoosh ---
	sfx["throw"] = synth(0.2, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * 0.4 * math.Exp(-t*16)
		f := 260 + 500*t/0.2
		return (n + math.Sin(2*math.Pi*f*t)*0.3) * env(t, 0.2, 0.01)
	})

	// --- grenade explosion: big low boom + noise tail ---
	sfx["explode"] = synth(0.85, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * math.Exp(-t*6)
		th := math.Sin(2*math.Pi*(70-55*t)*t) * math.Exp(-t*4.5)
		cr := (sfxRng.Float64()*2 - 1) * math.Exp(-t*40) * 0.5
		return (n*0.55 + th*0.85 + cr) * env(t, 0.85, 0.002)
	})

	// --- knife swing: short airy swish ---
	sfx["knife"] = synth(0.18, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * 0.5 * math.Exp(-t*22)
		f := 700 + 900*t/0.18
		return (n + math.Sin(2*math.Pi*f*t)*0.18) * env(t, 0.18, 0.01)
	})

	// --- melee hit: wet thwack ---
	sfx["thwack"] = synth(0.16, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * 0.6 * math.Exp(-t*35)
		th := math.Sin(2*math.Pi*150*t) * math.Exp(-t*30)
		return (n*0.5 + th*0.8) * env(t, 0.16, 0.001)
	})

	// --- rocket launch: low whoosh ---
	sfx["launch"] = synth(0.34, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * 0.55 * math.Exp(-t*8)
		th := math.Sin(2*math.Pi*(120-60*t)*t) * math.Exp(-t*7)
		return (n*0.5 + th*0.7) * env(t, 0.34, 0.004)
	})

	// --- bow / knife throw: taut twang ---
	sfx["bow"] = synth(0.2, func(t float64, i int) float64 {
		f := 520 - 260*t/0.2
		s := math.Sin(2*math.Pi*f*t) * 0.5 * math.Exp(-t*14)
		n := (sfxRng.Float64()*2 - 1) * 0.25 * math.Exp(-t*30)
		return (s + n) * env(t, 0.2, 0.004)
	})

	// --- CTF score: bright two-tone fanfare ---
	sfx["score"] = synth(0.7, func(t float64, i int) float64 {
		f := 520.0
		switch {
		case t > 0.18 && t < 0.36:
			f = 660
		case t >= 0.36 && t < 0.54:
			f = 784
		case t >= 0.54:
			f = 1040
		}
		s := math.Sin(2*math.Pi*f*t)*0.45 + math.Sin(2*math.Pi*f*2*t)*0.2
		return s * env(t, 0.7, 0.01)
	})

	// --- wall jump: short springy whoosh ---
	sfx["walljump"] = synth(0.22, func(t float64, i int) float64 {
		f := 420 + 500*t/0.22
		n := (sfxRng.Float64()*2 - 1) * 0.3 * math.Exp(-t*14)
		return (math.Sin(2*math.Pi*f*t)*0.35 + n) * env(t, 0.22, 0.008)
	})

	// --- kill confirm: bright two-note ping ---
	sfx["kill"] = synth(0.16, func(t float64, i int) float64 {
		f := 880.0
		if t > 0.07 {
			f = 1320.0
		}
		return (math.Sin(2*math.Pi*f*t)*0.5 + math.Sin(2*math.Pi*f*2*t)*0.2) * env(t, 0.16, 0.002)
	})

	// --- flashbang: sharp bang + high ring ---
	sfx["flash"] = synth(0.6, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * math.Exp(-t*22)
		ring := math.Sin(2*math.Pi*2600*t) * 0.35 * math.Exp(-t*3.5)
		th := math.Sin(2*math.Pi*120*t) * math.Exp(-t*16)
		return (n*0.6 + th*0.5 + ring) * env(t, 0.6, 0.001)
	})

	// --- smoke: soft hiss ---
	sfx["smoke"] = synth(0.5, func(t float64, i int) float64 {
		n := (sfxRng.Float64()*2 - 1) * 0.35 * math.Exp(-t*4)
		return n * env(t, 0.5, 0.03)
	})

	// --- hit marker: short high tick ---
	sfx["hit"] = synth(0.07, func(t float64, i int) float64 {
		f := 1500.0
		return math.Sin(2*math.Pi*f*t) * 0.5 * math.Exp(-t*70)
	})

	// --- kill streak milestone: rising fanfare ---
	sfx["streak"] = synth(0.5, func(t float64, i int) float64 {
		f := 660.0
		switch {
		case t > 0.12 && t < 0.24:
			f = 880
		case t >= 0.24:
			f = 1320
		}
		return (math.Sin(2*math.Pi*f*t)*0.4 + math.Sin(2*math.Pi*f*1.5*t)*0.2) * env(t, 0.5, 0.005)
	})

	// --- wave start: low horn ---
	sfx["wave"] = synth(0.75, func(t float64, i int) float64 {
		s := math.Sin(2*math.Pi*130*t)*0.5 + math.Sin(2*math.Pi*196*t)*0.35
		s += math.Sin(2*math.Pi*260*t) * 0.2
		return s * env(t, 0.75, 0.03)
	})
}

// playSFX starts a one-shot sound at the given volume (0..1).
func playSFX(name string, vol float64) {
	if audioCtx == nil {
		return
	}
	data, ok := sfx[name]
	if !ok {
		return
	}
	p := audio.NewPlayerFromBytes(audioCtx, data)
	p.SetVolume(vol)
	p.Play()
	players = append(players, p)
}

// sfxCleanup drops finished players so the list doesn't grow forever.
func sfxCleanup() {
	n := players[:0]
	for _, p := range players {
		if p.IsPlaying() {
			n = append(n, p)
		} else {
			p.Close()
		}
	}
	players = n
}
