package spotify

import "strings"

func isSpotifyAppID(id string) bool {
	id = strings.ToLower(strings.TrimSpace(id))
	return strings.Contains(id, "spotify")
}
