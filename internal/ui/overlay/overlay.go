package overlay

import (
	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
)

// Options configures the floating overlay startup.
type Options struct {
	// ShowControls forces title + transport always visible (overrides saved ShowTitle).
	ShowControls bool
	// LyricsLanguage overrides config when non-empty (original|es).
	LyricsLanguage string
}

// Run starts the always-on-top floating lyrics overlay.
func Run(client spotify.Client, provider lyrics.Provider, opts Options) error {
	return runNative(client, provider, opts)
}
