package main

import (
	"fmt"
	"math/rand"
	"os"
	"runtime"
	"runtime/pprof"
	"time"

	rr "ratratrat"
)

// benchRender measures render + post-process cost per frame.
func benchRender(frames int) {
	initFog()
	buildTextures()
	rng := rand.New(rand.NewSource(7))
	g := rr.NewSoloGame(rr.Config{Mode: rr.MODE_DM, Bots: 7, Difficulty: 1, FragLim: 15}, rng)
	for i := 0; i < 60; i++ {
		g.Update(1.0 / 60.0)
	}
	g.Player.Pos = rr.V3(-10, -14, 0.2)
	g.Player.Yaw = 0.6
	// warm up
	for i := 0; i < 20; i++ {
		renderGame(g)
		postProcess()
	}
	if os.Getenv("RRPROF") != "" {
		f, _ := os.Create("/tmp/rr_cpu.prof")
		pprof.StartCPUProfile(f)
		defer pprof.StopCPUProfile()
	}
	start := time.Now()
	for i := 0; i < frames; i++ {
		renderGame(g)
		postProcess()
	}
	d := time.Since(start)
	fmt.Printf("res=%dx%d procs=%d threads=%d frames=%d total=%v per-frame=%.3fms\n",
		SW, SH, runtime.GOMAXPROCS(0), poolSize(), frames, d.Round(time.Microsecond),
		float64(d.Microseconds())/float64(frames)/1000.0)
}
