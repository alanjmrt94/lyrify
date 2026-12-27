package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"runtime"

	"github.com/alanjmrt94/lyrify/internal/config"
	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	"github.com/alanjmrt94/lyrify/internal/translate"
	"github.com/alanjmrt94/lyrify/internal/ui/cli"
	"github.com/alanjmrt94/lyrify/internal/ui/overlay"
	"github.com/alanjmrt94/lyrify/internal/ui/window"
	"github.com/alanjmrt94/lyrify/internal/version"
)

func main() {
	modeCLI := flag.Bool("cli", false, "Mostrar letras en la terminal")
	modeOverlay := flag.Bool("overlay", false, "Widget flotante siempre visible (above)")
	modeWindow := flag.Bool("window", false, "Ventana dedicada (Wails; requiere build -tags wails)")
	showControls := flag.Bool("controls", false, "Overlay: mostrar siempre artista/tema y botones de reproducción")
	showVersion := flag.Bool("version", false, "Mostrar versión y salir")
	source := flag.String("source", string(spotify.SourceAuto), "Fuente de playback: auto|mpris|smtc|webapi|stub")
	lyricsSrc := flag.String("lyrics", string(lyrics.SourceAuto), "Proveedor de letras: auto|lrclib|stub|bltest")
	lyricsLang := flag.String("lyrics-lang", "", "Idioma de letra: original|es|en|zh|it|fr|de (vacío = config)")
	flag.Parse()

	if *showVersion {
		fmt.Printf("lyrify %s\n", version.Version)
		fmt.Printf("Autor: %s <%s>\n", version.AuthorName, version.AuthorEmail)
		fmt.Printf("%s\n", version.GitHubURL)
		return
	}

	client, err := spotify.NewClient(spotify.Source(*source))
	if err != nil {
		fatal(err)
	}
	provider, err := lyrics.NewProvider(lyrics.Source(*lyricsSrc))
	if err != nil {
		fatal(err)
	}

	lang := resolveLyricsLang(*lyricsLang)

	switch {
	case *modeCLI:
		if err := cli.RunWithOptions(client, provider, cli.Options{LyricsLanguage: lang}); err != nil {
			fatal(err)
		}
	case *modeWindow:
		if err := window.Run(client, provider, window.Options{LyricsLanguage: lang}); err != nil {
			fatal(err)
		}
	case *modeOverlay:
		if err := overlay.Run(client, provider, overlay.Options{
			ShowControls:   *showControls,
			LyricsLanguage: lang,
		}); err != nil {
			if errors.Is(err, overlay.ErrAlreadyRunning) {
				return
			}
			fatal(err)
		}
	default:
		// Windows: el overlay GTK no está; el .exe publicado usa CLI/SMTC.
		if runtime.GOOS == "windows" {
			if err := cli.RunWithOptions(client, provider, cli.Options{LyricsLanguage: lang}); err != nil {
				fatal(err)
			}
			return
		}
		if err := overlay.Run(client, provider, overlay.Options{
			ShowControls:   *showControls,
			LyricsLanguage: lang,
		}); err != nil {
			if errors.Is(err, overlay.ErrAlreadyRunning) {
				return
			}
			fatal(err)
		}
	}
}

func resolveLyricsLang(flagVal string) string {
	if flagVal != "" {
		return translate.NormalizeLang(flagVal)
	}
	cfg, err := config.Load()
	if err != nil {
		return translate.LangOriginal
	}
	return translate.NormalizeLang(cfg.Overlay.LyricsLanguage)
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "lyrify: %v\n", err)
	os.Exit(1)
}
