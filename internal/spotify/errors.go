package spotify

import "errors"

// ErrUnavailable means the local player is not reachable (e.g. Spotify closed).
var ErrUnavailable = errors.New("reproductor no disponible")
