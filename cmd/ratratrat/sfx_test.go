package main

import (
	"encoding/binary"
	"testing"
)

func TestSFXNonSilent(t *testing.T) {
	initSFX()
	for name, b := range sfx {
		var peak int16
		for i := 0; i+4 <= len(b); i += 4 {
			v := int16(binary.LittleEndian.Uint16(b[i:]))
			if v < 0 {
				v = -v
			}
			if v > peak {
				peak = v
			}
		}
		if peak < 3000 {
			t.Errorf("%s too quiet: peak=%d len=%d", name, peak, len(b))
		}
		t.Logf("%s: %d bytes, peak %d", name, len(b), peak)
	}
	if len(sfx) < 10 {
		t.Errorf("expected >=10 sounds, got %d", len(sfx))
	}
}
