//go:build !wails

package window

import (
	"fmt"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
)

// Run is the stub when the binary was built without -tags wails.
func Run(client spotify.Client, provider lyrics.Provider, opts Options) error {
	_ = client
	_ = provider
	_ = opts
	return fmt.Errorf("modo ventana: compilá con 'make build-window' (-tags wails)")
}
