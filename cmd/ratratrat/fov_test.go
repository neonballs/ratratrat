package main

import (
	"math"
	"testing"

	rr "ratratrat"
)

func TestMoveFOVDirection(t *testing.T) {
	loadSettings()
	settings.FOV = 90
	settings.ZoomFOV = 45
	settings.ZoomSpeed = 12
	settings.MoveFOV = 10
	curFOV = 90
	zoomAmount = 0
	moveFovCur = 0
	p := &rr.Actor{Alive: true, Yaw: 0} // facing +X
	dt := 1.0 / 60.0
	// moving forward
	p.Vel = rr.V3(7.4, 0, 0)
	for i := 0; i < 60; i++ {
		updateFOV(p, false, dt)
	}
	fwd := curFOV
	// moving backward
	p.Vel = rr.V3(-7.4, 0, 0)
	for i := 0; i < 60; i++ {
		updateFOV(p, false, dt)
	}
	back := curFOV
	// strafing only
	p.Vel = rr.V3(0, 7.4, 0)
	for i := 0; i < 60; i++ {
		updateFOV(p, false, dt)
	}
	strafe := curFOV
	t.Logf("fwd=%.1f back=%.1f strafe=%.1f", fwd, back, strafe)
	if !(fwd > 90 && back < 90) {
		t.Errorf("move FOV should widen forward and narrow backward: fwd=%.1f back=%.1f", fwd, back)
	}
	if math.Abs(strafe-90) > 0.5 {
		t.Errorf("strafe should not change FOV much: %.1f", strafe)
	}
}
