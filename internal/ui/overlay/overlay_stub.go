//go:build !linux

package overlay

import (
	"fmt"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
)

func runNative(client spotify.Client, provider lyrics.Provider, opts Options) error {
	_ = client
	_ = provider
	_ = opts
	return fmt.Errorf("overlay: por ahora solo está implementado en Linux; en Windows llega con SMTC + ventana nativa")
}
