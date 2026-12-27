package spotify

import "time"

const mprisPositionRefresh = time.Second

// interpolateProgressMs avanza la posición si está reproduciendo.
func interpolateProgressMs(baseMs int, sampledAt, now time.Time, playing bool, durationMs int) int {
	ms := baseMs
	if playing && !sampledAt.IsZero() && now.After(sampledAt) {
		ms += int(now.Sub(sampledAt).Milliseconds())
	}
	if ms < 0 {
		ms = 0
	}
	if durationMs > 0 && ms > durationMs {
		ms = durationMs
	}
	return ms
}
