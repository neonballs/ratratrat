package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

// Slide is hold-to-slide: it persists while held and ends when released.
func TestSlideIsHoldToSlide(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-8, -20, 0.05)
	p.OnGround = true
	p.Vel = V3(7, 0, 0)
	dt := 1.0 / 60.0
	in := Input{Weapon: -1, Slide: true, Yaw: 0}
	for i := 0; i < 90; i++ { // 1.5s held
		g.StepPlayer(p, in, dt)
	}
	if !p.Sliding {
		t.Errorf("slide ended while the key was still held (after 1.5s)")
	}
	// release -> immediately back up
	in.Slide = false
	for i := 0; i < 3; i++ {
		g.StepPlayer(p, in, dt)
	}
	if p.Sliding {
		t.Error("slide continued after releasing the key")
	}
	if p.BodyH != PH {
		t.Errorf("body not restored on release: %v", p.BodyH)
	}
}

// Pressing slide in the air slams you down and lands with a hard shake event.
func TestAirSlam(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-8, -20, 3.0)
	p.OnGround = false
	p.Vel = V3(0, 0, 2)
	dt := 1.0 / 60.0
	in := Input{Weapon: -1, Slide: true}
	g.StepPlayer(p, in, dt)
	if !p.Slamming {
		t.Fatal("air slide did not start a slam")
	}
	if p.Vel.Z > -20 {
		t.Errorf("slam did not drive downward: vz=%v", p.Vel.Z)
	}
	slammed := false
	for i := 0; i < 120; i++ {
		g.StepPlayer(p, in, dt)
		for _, e := range g.DrainEvents() {
			if e.Kind == "slam" {
				slammed = true
			}
		}
		if p.OnGround && !p.Slamming {
			break
		}
	}
	if !slammed {
		t.Error("no slam event emitted on landing")
	}
	if !p.OnGround {
		t.Error("did not land")
	}
	t.Logf("slam landed, z=%.2f, cooldown=%.2f", p.Pos.Z, p.SlideCD)
}

// No jumping and no dashing while sliding.
func TestNoJumpOrDashWhileSliding(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(5)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-8, -20, 0.05)
	p.OnGround = true
	p.Vel = V3(7, 0, 0)
	dt := 1.0 / 60.0
	g.StepPlayer(p, Input{Weapon: -1, Slide: true}, dt)
	if !p.Sliding {
		t.Fatal("did not slide")
	}
	// jump: ignored while sliding
	g.StepPlayer(p, Input{Weapon: -1, Slide: true, Jump: true}, dt)
	if p.Vel.Z > JUMPVEL*0.5 || !p.OnGround {
		t.Errorf("jumped while sliding: vz=%v onGround=%v", p.Vel.Z, p.OnGround)
	}
	if !p.Sliding {
		t.Error("sliding ended by trying to jump")
	}
	// dash: ignored while sliding
	before := p.DashCD
	sp := math.Hypot(p.Vel.X, p.Vel.Y)
	g.StepPlayer(p, Input{Weapon: -1, Slide: true, Dash: true}, dt)
	if p.DashCD > before {
		t.Error("dashed while sliding (cooldown was set)")
	}
	if math.Hypot(p.Vel.X, p.Vel.Y) > sp+0.5 {
		t.Errorf("dash boosted speed while sliding: %.2f -> %.2f", sp, math.Hypot(p.Vel.X, p.Vel.Y))
	}
	// once released, jumping and dashing work again
	g.StepPlayer(p, Input{Weapon: -1, Slide: false}, dt)
	g.StepPlayer(p, Input{Weapon: -1, Jump: true}, dt)
	if p.Vel.Z <= 0 {
		t.Error("could not jump after releasing the slide")
	}
}
