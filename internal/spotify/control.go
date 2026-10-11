package spotify

import "context"

// Controller is an optional capability for clients that can drive playback.
type Controller interface {
	PlayPause(ctx context.Context) error
	Next(ctx context.Context) error
	Previous(ctx context.Context) error
}

// AsController returns c if it implements Controller.
func AsController(c Client) (Controller, bool) {
	ctrl, ok := c.(Controller)
	return ctrl, ok
}
