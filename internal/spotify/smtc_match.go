package spotify

import "strings"

func isSpotifyAppID(id string) bool {
	id = strings.ToLower(strings.TrimSpace(id))
	if id == "" {
		return false
	}
	if i := strings.LastIndexAny(id, `\/`); i >= 0 {
		id = id[i+1:]
	}
	if id == "spotify.exe" || id == "spotify" {
		return true
	}
	// Microsoft Store: SpotifyAB.SpotifyMusic_…
	return strings.HasPrefix(id, "spotifyab.spotifymusic")
}
