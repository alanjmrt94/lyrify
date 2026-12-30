//go:build linux

package overlay

/*
#include <stdlib.h>

void lyrify_overlay_set_os_ui_lang(int os_lang);
void lyrify_overlay_set_settings(
	int font_size,
	const char *lyric_color,
	const char *bg_color,
	double lyric_opacity,
	double bg_opacity,
	int link_opacity,
	int show_title,
	int size_mode,
	int fixed_w,
	int fixed_h,
	int tray_mode,
	int lyrics_lang,
	int lyrics_offset_ms,
	int ui_pref,
	int multiline
);
void lyrify_overlay_set_click_through(int on);
void lyrify_overlay_set_position(int x, int y, int user_placed);
void lyrify_overlay_set_deps_notice(const char *notice);
int lyrify_overlay_show_deps_dialog(const char *text, int allow_hide);
void lyrify_overlay_init(void);
void lyrify_overlay_set_text(const char *track, const char *lyric, int playing);
void lyrify_overlay_run(void);
void lyrify_overlay_quit(void);
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"unsafe"

	"github.com/alanjmrt94/lyrify/internal/appicon"
	"github.com/alanjmrt94/lyrify/internal/config"
	"github.com/alanjmrt94/lyrify/internal/deps"
	"github.com/alanjmrt94/lyrify/internal/i18n"
	"github.com/alanjmrt94/lyrify/internal/lyrics"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	lyrsync "github.com/alanjmrt94/lyrify/internal/sync"
	"github.com/alanjmrt94/lyrify/internal/translate"
)

func runNative(client spotify.Client, provider lyrics.Provider, opts Options) error {
	if client == nil {
		client = spotify.StubClient{}
	}
	if provider == nil {
		provider = lyrics.StubProvider{}
	}
	if ctrl, ok := spotify.AsController(client); ok {
		overlayController = ctrl
	}

	// Overlay = XWayland por defecto en sesiones Wayland (PiP / always-on-top).
	// Ver display_linux.go y .cursor/docs/overlay-linux.md.
	configureDisplayBackend()

	daemonConn, err := claimDaemonBus()
	if err != nil {
		if errors.Is(err, ErrAlreadyRunning) {
			fmt.Fprintln(os.Stderr, "lyrify: instancia existente — pidiendo Show")
			return nil
		}
		return err
	}
	defer daemonConn.Close()

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: config: %v (usando defaults)\n", err)
		cfg = config.Default()
	}
	if opts.ShowControls {
		cfg.Overlay.ShowTitle = config.ShowTitleAlways
	}
	if opts.LyricsLanguage != "" {
		cfg.Overlay.LyricsLanguage = translate.NormalizeLang(opts.LyricsLanguage)
	}
	i18n.SetLanguage(cfg.Overlay.UILanguage)
	initPreferTranslateFromConfig(cfg.Overlay.LyricsLanguage)
	applySettingsToC(cfg.Overlay)
	applyClickThroughToC(cfg.Overlay.ClickThrough)
	updateHideToTray(cfg.Overlay.TrayMode)
	placed := C.int(0)
	if cfg.Overlay.UserPlaced {
		placed = 1
	}
	C.lyrify_overlay_set_position(C.int(cfg.Overlay.PosX), C.int(cfg.Overlay.PosY), placed)

	if p := appicon.MustTrayPath(); p != "" {
		_ = os.Setenv("LYRIFY_TRAY_ICON", p)
	}

	C.lyrify_overlay_init()
	logTrayBackend()
	updateHideToTray(cfg.Overlay.TrayMode)
	runDepsCheck(cfg)
	if opts.OpenSettings {
		openOverlaySettings()
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if client.Name() == "stub" {
		// Demo local: siempre visible (no hay Spotify real).
		setSpotifyPresent(true)
		setOverlayVisible(true)
	} else if err := spotify.WatchSpotifyPresence(ctx, func(present bool) {
		setSpotifyPresent(present)
		if present {
			setOverlayVisible(true)
		} else {
			// Spotify cerrado → overlay al tray (proceso sigue).
			setOverlayVisible(false)
		}
	}); err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: watch Spotify: %v\n", err)
	}

	engine := lyrsync.NewEngine(client, provider)
	engine.SetLanguage(cfg.Overlay.LyricsLanguage)
	engine.SetOffsetMs(cfg.Overlay.LyricsOffsetMs)
	overlayEngine = engine
	defer func() { overlayEngine = nil }()
	frames := make(chan lyrsync.Frame, 8)

	go func() {
		_ = engine.Run(ctx, frames)
		close(frames)
		C.lyrify_overlay_quit()
	}()

	go func() {
		var lastTrack, lastLine string
		var lastPlaying bool
		var havePlaying bool
		for frame := range frames {
			state := frame.State
			track := ""
			playing := false
			if state != nil {
				track = fmt.Sprintf("%s — %s", state.Artist, state.Title)
				playing = state.IsPlaying
			}
			line := frame.ActiveLine
			if line == "" {
				switch {
				case frame.LyricsErr != "":
					line = frame.LyricsErr
				case frame.Lyrics != nil && !frame.Lyrics.Synced && len(frame.Lyrics.Lines) > 0:
					line = frame.Lyrics.Lines[0].Text
				default:
					line = "—"
				}
			}

			trackChanged := state != nil && state.TrackID != lastTrack
			playingChanged := !havePlaying || playing != lastPlaying
			if !trackChanged && line == lastLine && !playingChanged {
				continue
			}
			if trackChanged {
				lastTrack = state.TrackID
			}
			lastLine = line
			lastPlaying = playing
			havePlaying = true
			setOverlayText(track, line, playing)
		}
	}()

	C.lyrify_overlay_run()
	return nil
}

func applyClickThroughToC(on bool) {
	v := C.int(0)
	if on {
		v = 1
	}
	C.lyrify_overlay_set_click_through(v)
}

func applySettingsToC(o config.Overlay) {
	showTitle := C.int(0) // never = default de instalación
	switch o.ShowTitle {
	case config.ShowTitleHover:
		showTitle = 1
	case config.ShowTitleAlways:
		showTitle = 2
	}
	sizeMode := C.int(0)
	if o.SizeMode == config.SizeFixed {
		sizeMode = 1
	}
	link := C.int(0)
	if o.LinkOpacity {
		link = 1
	}
	lc := C.CString(o.LyricColor)
	bc := C.CString(o.BgColor)
	defer C.free(unsafe.Pointer(lc))
	defer C.free(unsafe.Pointer(bc))
	multi := C.int(0)
	if o.Multiline {
		multi = 1
	}
	C.lyrify_overlay_set_os_ui_lang(C.int(uiOSIndex()))
	C.lyrify_overlay_set_settings(
		C.int(o.FontSize),
		lc,
		bc,
		C.double(o.LyricOpacity),
		C.double(o.BgOpacity),
		link,
		showTitle,
		sizeMode,
		C.int(o.FixedWidth),
		C.int(o.FixedHeight),
		C.int(config.TrayModeIndex(o.TrayMode)),
		C.int(translate.LangIndex(o.LyricsLanguage)),
		C.int(o.LyricsOffsetMs),
		C.int(uiLangPrefIndex(o.UILanguage)),
		multi,
	)
}

// uiLangPrefIndex: 0 auto, 1 es, 2 en.
func uiLangPrefIndex(pref string) int {
	switch i18n.NormalizeUIPref(pref) {
	case "es":
		return 1
	case "en":
		return 2
	default:
		return 0
	}
}

func uiOSIndex() int {
	if i18n.DetectOSLanguage() == "es" {
		return 0
	}
	return 1
}

func runDepsCheck(cfg config.File) {
	findings := deps.CheckUbuntu()
	if len(findings) == 0 {
		return
	}
	summary := deps.SummaryText(findings)
	cs := C.CString(summary)
	defer C.free(unsafe.Pointer(cs))
	C.lyrify_overlay_set_deps_notice(cs)

	critical := false
	for _, f := range findings {
		if f.Critical {
			critical = true
			break
		}
	}
	if !critical && cfg.Overlay.HideDepHints {
		return
	}
	fmt.Fprintf(os.Stderr, "lyrify: dependencias:\n%s\n", summary)
	allowHide := 0
	if !critical {
		allowHide = 1
	}
	if C.lyrify_overlay_show_deps_dialog(cs, C.int(allowHide)) != 0 && !critical {
		cfg.Overlay.HideDepHints = true
		if err := config.Save(cfg); err != nil {
			fmt.Fprintf(os.Stderr, "lyrify: no se pudo guardar hideDepHints: %v\n", err)
		}
	}
}

func setOverlayText(track, lyric string, playing bool) {
	ct := C.CString(track)
	cl := C.CString(lyric)
	defer C.free(unsafe.Pointer(ct))
	defer C.free(unsafe.Pointer(cl))
	p := C.int(0)
	if playing {
		p = 1
	}
	C.lyrify_overlay_set_text(ct, cl, p)
}
