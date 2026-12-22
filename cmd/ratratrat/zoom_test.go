package main

import (
	"testing"

	rr "ratratrat"
)

func TestZoomSmoothsFOV(t *testing.T) {
	loadSettings()
	settings.FOV = 90
	settings.ZoomFOV = 45
	settings.ZoomSpeed = 12
	settings.MoveFOV = 0
	curFOV = 90
	zoomAmount = 0
	p := &rr.Actor{Alive: true}
	dt := 1.0 / 60.0

	// zoom in for 0.5s
	for i := 0; i < 30; i++ {
		updateFOV(p, true, dt)
	}
	if zoomAmount < 0.9 {
		t.Errorf("zoom did not reach near-full after 0.5s: %v", zoomAmount)
	}
	if curFOV > 50 {
		t.Errorf("FOV did not narrow enough: %v", curFOV)
	}
	// release: should return to base
	for i := 0; i < 30; i++ {
		updateFOV(p, false, dt)
	}
	if curFOV < 88 {
		t.Errorf("FOV did not return: %v", curFOV)
	}
	t.Logf("after release curFOV=%.1f zoom=%.3f", curFOV, zoomAmount)

	// move FOV widens with speed
	settings.MoveFOV = 10
	p.Vel = rr.V3(7.4, 0, 0)
	updateFOV(p, false, dt)
	if curFOV <= 90 {
		t.Errorf("move FOV did not widen: %v", curFOV)
	}
	t.Logf("at full speed curFOV=%.1f", curFOV)
}
