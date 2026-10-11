package spotify

import "testing"

func TestPlaybackFromMPRIS(t *testing.T) {
	state, err := playbackFromMPRIS(mprisRaw{
		Title:      "Bohemian Rhapsody",
		Artists:    []string{"Queen"},
		TrackID:    "/com/spotify/track/3z8h0TU7ReDPLIbEnYhWXD",
		LengthUs:   354_000_000,
		PositionUs: 12_500_000,
		Status:     "Playing",
	})
	if err != nil {
		t.Fatal(err)
	}
	if state.TrackID != "3z8h0TU7ReDPLIbEnYhWXD" {
		t.Fatalf("TrackID=%q", state.TrackID)
	}
	if state.Title != "Bohemian Rhapsody" || state.Artist != "Queen" {
		t.Fatalf("title/artist = %q / %q", state.Title, state.Artist)
	}
	if state.ProgressMs != 12_500 || state.DurationMs != 354_000 {
		t.Fatalf("progress/duration = %d / %d", state.ProgressMs, state.DurationMs)
	}
	if !state.IsPlaying {
		t.Fatal("expected playing")
	}
}

func TestPlaybackFromMPRISMissingTitle(t *testing.T) {
	_, err := playbackFromMPRIS(mprisRaw{Status: "Playing"})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestVariantHelpers(t *testing.T) {
	if variantString("a") != "a" {
		t.Fatal()
	}
	artists := variantStrings([]string{"A", "B"})
	if len(artists) != 2 {
		t.Fatalf("%v", artists)
	}
	if variantInt64(int64(42)) != 42 {
		t.Fatal()
	}
}
