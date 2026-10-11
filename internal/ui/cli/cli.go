package cli

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	"github.com/alanjmrt94/lyrify/internal/sync"
	"github.com/alanjmrt94/lyrify/internal/translate"
)

// Options configures the terminal lyrics client.
type Options struct {
	// LyricsLanguage is original|es (empty → original).
	LyricsLanguage string
}

// Run starts the terminal lyrics client.
func Run(client spotify.Client, provider lyrics.Provider) error {
	return RunWithOptions(client, provider, Options{})
}

// RunWithOptions starts the terminal lyrics client with options.
func RunWithOptions(client spotify.Client, provider lyrics.Provider, opts Options) error {
	if client == nil {
		client = spotify.StubClient{}
	}
	if provider == nil {
		provider = lyrics.StubProvider{}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	engine := sync.NewEngine(client, provider)
	lang := translate.NormalizeLang(opts.LyricsLanguage)
	engine.SetLanguage(lang)
	frames := make(chan sync.Frame, 1)

	errCh := make(chan error, 1)
	go func() {
		errCh <- engine.Run(ctx, frames)
		close(frames)
	}()

	fmt.Printf("Lyrify CLI [playback=%s lyrics=%s lang=%s] — Ctrl+C para salir\n",
		client.Name(), provider.Name(), lang)
	if client.Name() == "mpris" {
		fmt.Println("Leyendo Spotify vía MPRIS…")
	}

	var lastTrack, lastLine string
	for frame := range frames {
		if frame.State != nil && frame.State.TrackID != lastTrack {
			lastTrack = frame.State.TrackID
			lastLine = ""
			playing := "pausado"
			if frame.State.IsPlaying {
				playing = "reproduciendo"
			}
			fmt.Printf("\n♪ %s — %s  (%s, %s)\n",
				frame.State.Artist,
				frame.State.Title,
				playing,
				formatMs(frame.State.ProgressMs),
			)
			if frame.LyricsErr != "" {
				fmt.Printf("  (%s)\n", frame.LyricsErr)
			} else if frame.Lyrics != nil {
				kind := "sincronizadas"
				if !frame.Lyrics.Synced {
					kind = "estáticas"
				}
				fmt.Printf("  letras %s vía %s (%d líneas)\n", kind, frame.Lyrics.Source, len(frame.Lyrics.Lines))
				if !frame.Lyrics.Synced {
					// Show a short preview for unsynced lyrics.
					max := 4
					if len(frame.Lyrics.Lines) < max {
						max = len(frame.Lyrics.Lines)
					}
					for i := 0; i < max; i++ {
						fmt.Printf("  · %s\n", frame.Lyrics.Lines[i].Text)
					}
					if len(frame.Lyrics.Lines) > max {
						fmt.Printf("  · …\n")
					}
				}
			}
		}
		if frame.ActiveLine == "" || frame.ActiveLine == lastLine {
			continue
		}
		lastLine = frame.ActiveLine
		fmt.Printf("> %s\n", frame.ActiveLine)
	}

	if err := <-errCh; err != nil && err != context.Canceled {
		return err
	}
	return nil
}

func formatMs(ms int) string {
	if ms < 0 {
		ms = 0
	}
	s := ms / 1000
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}
