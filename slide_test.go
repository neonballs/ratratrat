package ratratrat

import (
	"math"
	"math/rand"
	"testing"
)

func TestSlideSquashesAndSlides(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(1)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-8, -20, 0.05)
	p.Yaw = 0
	p.OnGround = true
	// get moving
	p.Vel = V3(7.0, 0, 0)
	dt := 1.0 / 60.0
	if !p.startSlide(V3(1, 0, 0)) {
		t.Fatal("slide did not start")
	}
	if !p.Sliding || p.BodyH != SLIDE_HEIGHT || p.BodyR != SLIDE_RADIUS {
		t.Fatalf("slide state wrong: sliding=%v h=%v r=%v", p.Sliding, p.BodyH, p.BodyR)
	}
	if p.BodyH >= PH {
		t.Error("slide did not squash the body")
	}
	// slide boosts speed
	if math.Hypot(p.Vel.X, p.Vel.Y) <= 7.0 {
		t.Errorf("slide did not boost speed: %v", p.Vel)
	}
	// it should decay much slower than normal friction
	start := math.Hypot(p.Vel.X, p.Vel.Y)
	for i := 0; i < 20; i++ {
		StepActor(p, g.World, V3(1, 0, 0), false, dt)
	}
	mid := math.Hypot(p.Vel.X, p.Vel.Y)
	t.Logf("speed start=%.2f after 0.33s=%.2f (sliding=%v)", start, mid, p.Sliding)
	if mid < start*0.5 {
		t.Errorf("friction while sliding too high: %.2f -> %.2f", start, mid)
	}
	// releasing the slide restores the standing body and sets the cooldown
	p.ReleaseSlide(g.World)
	if p.Sliding {
		t.Error("slide did not end on release")
	}
	if p.BodyH != PH || p.BodyR != PR {
		t.Errorf("body not restored: h=%v r=%v", p.BodyH, p.BodyR)
	}
	// the cooldown starts when the slide begins and keeps running after
	// release, so slide spam can't stack boosts
	if p.SlideCD <= 0 {
		t.Errorf("slide cooldown not set: %v", p.SlideCD)
	}
}

func TestSlideHitboxShrinks(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(2)))
	p := g.AddPlayerID(1, "P", -1)
	_, mx := p.aabb()
	standH := mx.Z - p.Pos.Z
	p.Sliding = true
	p.BodyH = SLIDE_HEIGHT
	p.BodyR = SLIDE_RADIUS
	_, mx2 := p.aabb()
	slideH := mx2.Z - p.Pos.Z
	t.Logf("hitbox height standing=%.2f sliding=%.2f", standH, slideH)
	if slideH >= standH {
		t.Errorf("hitbox did not shrink: %.2f -> %.2f", standH, slideH)
	}
	// a shot at head height should miss the slider
	o := V3(p.Pos.X-6, p.Pos.Y, p.Pos.Z+1.5)
	dir := V3(1, 0, 0)
	mn, mx3 := p.aabb()
	if _, _, hit := rayBox(o, dir, &Box{Min: mn, Max: mx3}, 10); hit {
		t.Error("standing-height shot still hit the flattened hitbox")
	}
}

func TestSlideNeedsGround(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(3)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-8, -20, 0.05)
	p.OnGround = false
	p.Vel = V3(7, 0, 0)
	if p.startSlide(V3(1, 0, 0)) {
		t.Error("slid while airborne")
	}
	p.OnGround = true
	p.Vel = V3(7, 0, 0)
	if !p.startSlide(V3(1, 0, 0)) {
		t.Error("could not slide on the ground")
	}
	// slide spam is limited: an immediate re-slide is blocked by the cooldown
	p.ReleaseSlide(g.World)
	if p.startSlide(V3(1, 0, 0)) {
		t.Error("cooldown did not block an immediate re-slide")
	}
	// once the cooldown has run out, sliding from a standstill squashes you
	// (just no speed boost)
	p.SlideCD = 0
	p.Vel = V3(0, 0, 0)
	if !p.startSlide(V3(1, 0, 0)) {
		t.Error("could not slide from a standstill")
	}
	if p.BodyH != SLIDE_HEIGHT {
		t.Errorf("standstill slide did not squash: %v", p.BodyH)
	}
}

func TestSlideLowersEye(t *testing.T) {
	g := NewGameWith(Config{Mode: MODE_DM, Bots: 0}, rand.New(rand.NewSource(4)))
	p := g.AddPlayerID(1, "P", -1)
	p.Pos = V3(-8, -20, 0.05)
	stand := p.eyePos().Z - p.Pos.Z
	p.Sliding = true
	p.BodyH = SLIDE_HEIGHT
	p.BodyR = SLIDE_RADIUS
	duck := p.eyePos().Z - p.Pos.Z
	t.Logf("eye height standing=%.2f sliding=%.2f", stand, duck)
	if duck >= stand {
		t.Errorf("eye did not drop while sliding: %.2f -> %.2f", stand, duck)
	}
}
