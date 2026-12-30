package spotify

import "testing"

func TestIsSpotifyAppID(t *testing.T) {
	cases := map[string]bool{
		"Spotify.exe":                          true,
		"SpotifyAB.SpotifyMusic_zpdnekdrzrea0": true,
		"chrome.exe":                           false,
		"notspotifyhelper.exe":                 false,
		"myspotify":                            false,
		"":                                     false,
	}
	for in, want := range cases {
		if got := isSpotifyAppID(in); got != want {
			t.Fatalf("%q → %v, want %v", in, got, want)
		}
	}
}
