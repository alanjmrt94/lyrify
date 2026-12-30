package spotify

import (
	"testing"
	"time"
)

func TestParseWebAPIPlayer(t *testing.T) {
	body := []byte(`{
		"progress_ms": 1500,
		"is_playing": true,
		"item": {
			"id": "abc",
			"name": "Tema",
			"duration_ms": 180000,
			"album": {"name": "Disco"},
			"artists": [{"name": "Artista"}]
		}
	}`)
	got, err := parseWebAPIPlayer(body)
	if err != nil {
		t.Fatal(err)
	}
	if got.TrackID != "spotify:track:abc" || got.Title != "Tema" || got.Artist != "Artista" {
		t.Fatalf("%+v", got)
	}
	if got.ProgressMs != 1500 || !got.IsPlaying || got.DurationMs != 180000 {
		t.Fatalf("%+v", got)
	}
}

func TestInterpolateWebAPI(t *testing.T) {
	st := &PlaybackState{ProgressMs: 1000, DurationMs: 5000, IsPlaying: true}
	sampled := time.Now().Add(-400 * time.Millisecond)
	got := interpolateWebAPI(st, sampled, time.Now())
	if got.ProgressMs < 1300 || got.ProgressMs > 1600 {
		t.Fatalf("progress=%d", got.ProgressMs)
	}
}
