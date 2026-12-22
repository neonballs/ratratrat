package main

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

// The Kage post shader must compile (if it does not, the game falls back to
// the CPU path, but we want the shader to be valid).
func TestPostShaderCompiles(t *testing.T) {
	initUI()
	initFog()
	buildTextures()
	loadSettings()
	applyResolution()
	screenImg = ebiten.NewImage(SW, SH)
	sh := gpuPostReady()
	if sh == nil {
		t.Fatalf("post shader failed to compile: %v", postShaderErr)
	}
	settings.GPUPost = true
	if gpuPostShader() == nil {
		t.Error("GPU post path not enabled by default setting")
	}
	settings.GPUPost = false
	if gpuPostShader() != nil {
		t.Error("GPU post path still on when disabled")
	}
	settings.GPUPost = true
}
