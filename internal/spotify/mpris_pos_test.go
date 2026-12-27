package spotify

import (
	"testing"
	"time"
)

func TestInterpolateProgressMs(t *testing.T) {
	t0 := time.Unix(1_700_000_000, 0)
	got := interpolateProgressMs(1000, t0, t0.Add(450*time.Millisecond), true, 10_000)
	if got != 1450 {
		t.Fatalf("playing got %d", got)
	}
	got = interpolateProgressMs(1000, t0, t0.Add(450*time.Millisecond), false, 10_000)
	if got != 1000 {
		t.Fatalf("paused got %d", got)
	}
	got = interpolateProgressMs(9800, t0, t0.Add(time.Second), true, 10_000)
	if got != 10_000 {
		t.Fatalf("clamp duration got %d", got)
	}
}
