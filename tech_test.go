package main

import "testing"

func TestTechOffsetRoundTrip(t *testing.T) {
	for offset, level := range techLevels {
		if got := techToOffset(level); got != offset {
			t.Errorf("techToOffset(%q) = %d, want %d", level, got, offset)
		}
		if got := offsetToTech(offset); got != level {
			t.Errorf("offsetToTech(%d) = %q, want %q", offset, got, level)
		}
	}
}

func TestUnknownTechFallsBackToA(t *testing.T) {
	// I is not a Traveller tech level
	if got := techToOffset("I"); got != tlA {
		t.Errorf("techToOffset(I) = %d, want %d", got, tlA)
	}
	for _, offset := range []int{-1, len(techLevels)} {
		if got := offsetToTech(offset); got != "A" {
			t.Errorf("offsetToTech(%d) = %q, want A", offset, got)
		}
	}
}
