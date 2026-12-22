package main

import (
	"math"
	"testing"
)

func TestCameraRollTiltsView(t *testing.T) {
	c := &Camera{Pos: V3(0, 0, 0), Yaw: 0, Pitch: 0}
	c.Setup()
	baseRight := c.Right
	baseUp := c.Up
	c.Roll = 0.3
	c.Setup()
	if c.Right == baseRight && c.Up == baseUp {
		t.Fatal("camera roll did nothing")
	}
	// right and up stay perpendicular to fwd and to each other
	if math.Abs(c.Right.Dot(c.Fwd)) > 1e-9 || math.Abs(c.Up.Dot(c.Fwd)) > 1e-9 {
		t.Error("roll broke the camera basis")
	}
	if math.Abs(c.Right.Dot(c.Up)) > 1e-9 {
		t.Error("right/up not perpendicular after roll")
	}
	if math.Abs(c.Right.Len()-1) > 1e-9 || math.Abs(c.Up.Len()-1) > 1e-9 {
		t.Error("roll broke normalisation")
	}
	t.Logf("baseUp=%v rolledUp=%v", baseUp, c.Up)
}

// updateCamRoll should lean the camera away from the wall (opposite sign to
// the model's WallRoll) and relax back to 0 when not wall running.
func TestUpdateCamRoll(t *testing.T) {
	loadSettings()
	camRoll = 0
	p := &Actor{WallRun: true, WallRoll: -1.35}
	dt := 1.0 / 60.0
	for i := 0; i < 30; i++ {
		updateCamRoll(p, dt)
	}
	// the lean follows the model's roll direction (inverted from the first
	// version, per request): negative wall roll -> negative camera roll
	if camRoll >= 0 {
		t.Errorf("camera lean sign wrong: camRoll=%v (wall roll %v)", camRoll, p.WallRoll)
	}
	if math.Abs(camRoll) > 0.6 {
		t.Errorf("camera lean too extreme: %v", camRoll)
	}
	t.Logf("wall-run camera lean = %.3f rad (%.1f deg)", camRoll, camRoll*180/math.Pi)
	p.WallRun = false
	for i := 0; i < 60; i++ {
		updateCamRoll(p, dt)
	}
	if camRoll != 0 {
		t.Errorf("camera lean did not return to 0: %v", camRoll)
	}
}
