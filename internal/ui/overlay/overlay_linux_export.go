//go:build linux

package overlay

/*
#include <stdint.h>
void lyrify_overlay_set_position(int x, int y, int user_placed);
*/
import "C"

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"

	"github.com/alanjmrt94/lyrify/internal/config"
	"github.com/alanjmrt94/lyrify/internal/i18n"
	"github.com/alanjmrt94/lyrify/internal/spotify"
	lyrsync "github.com/alanjmrt94/lyrify/internal/sync"
	"github.com/alanjmrt94/lyrify/internal/translate"
	"github.com/alanjmrt94/lyrify/internal/version"
)

var overlayController spotify.Controller
var overlayEngine *lyrsync.Engine

// hideToTray is true only when a usable tray icon can receive the window.
var hideToTray atomic.Bool

func updateHideToTray(trayMode string) {
	backend := CTrayBackendID()
	if backend == "none" || trayMode == config.TrayDisabled {
		hideToTray.Store(false)
		return
	}
	hideToTray.Store(true)
}

func uiLangPrefFromIndex(i int) string {
	switch i {
	case 1:
		return "es"
	case 2:
		return "en"
	default:
		return i18n.UILangAuto
	}
}

//export goLyrifyCloseRequest
func goLyrifyCloseRequest() C.int {
	// Con bandeja usable + Spotify abierto → ocultar (1). Si no → salir (0).
	if hideToTray.Load() && spotifyPresent.Load() {
		overlayVisible.Store(false)
		if daemonProps != nil {
			daemonProps.SetMust(daemonInterface, "Visible", false)
		}
		return 1
	}
	return 0
}

//export goLyrifyTrayAction
func goLyrifyTrayAction(action C.int) {
	switch int(action) {
	case 0:
		setOverlayVisible(true)
	case 1:
		setOverlayVisible(false)
	case 2:
		requestOverlayQuit()
	case 3:
		openOverlaySettings()
	}
}

//export goLyrifyControl
func goLyrifyControl(action C.int) {
	if overlayController == nil {
		return
	}
	ctx := context.Background()
	var err error
	switch int(action) {
	case 0:
		err = overlayController.Previous(ctx)
	case 1:
		err = overlayController.PlayPause(ctx)
	case 2:
		err = overlayController.Next(ctx)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: control: %v\n", err)
	}
}

//export goLyrifySaveSettings
func goLyrifySaveSettings(
	fontSize C.int,
	lyricColor *C.char,
	bgColor *C.char,
	lyricOpacity C.double,
	bgOpacity C.double,
	linkOpacity C.int,
	showTitle C.int,
	sizeMode C.int,
	fixedW C.int,
	fixedH C.int,
	trayMode C.int,
	lyricsLang C.int,
	lyricsOffsetMs C.int,
	uiLang C.int,
	multiline C.int,
	clickThrough C.int,
) {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	cfg.Overlay.FontSize = int(fontSize)
	cfg.Overlay.LyricColor = C.GoString(lyricColor)
	cfg.Overlay.BgColor = C.GoString(bgColor)
	cfg.Overlay.LyricOpacity = float64(lyricOpacity)
	cfg.Overlay.BgOpacity = float64(bgOpacity)
	cfg.Overlay.LinkOpacity = linkOpacity != 0
	cfg.Overlay.FixedWidth = int(fixedW)
	cfg.Overlay.FixedHeight = int(fixedH)
	cfg.Overlay.TrayMode = config.TrayModeFromIndex(int(trayMode))
	cfg.Overlay.LyricsLanguage = translate.LangFromIndex(int(lyricsLang))
	initPreferTranslateFromConfig(cfg.Overlay.LyricsLanguage)
	cfg.Overlay.LyricsOffsetMs = int(lyricsOffsetMs)
	cfg.Overlay.Multiline = multiline != 0
	cfg.Overlay.ClickThrough = clickThrough != 0
	cfg.Overlay.UILanguage = uiLangPrefFromIndex(int(uiLang))
	switch int(showTitle) {
	case 0:
		cfg.Overlay.ShowTitle = config.ShowTitleNever
	case 2:
		cfg.Overlay.ShowTitle = config.ShowTitleAlways
	default:
		cfg.Overlay.ShowTitle = config.ShowTitleHover
	}
	if int(sizeMode) == 1 {
		cfg.Overlay.SizeMode = config.SizeFixed
	} else {
		cfg.Overlay.SizeMode = config.SizeAuto
	}
	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: no se pudo guardar config: %v\n", err)
	}
	i18n.SetLanguage(cfg.Overlay.UILanguage)
	updateHideToTray(cfg.Overlay.TrayMode)
	applyClickThroughToC(cfg.Overlay.ClickThrough)
	if overlayEngine != nil {
		overlayEngine.SetLanguage(cfg.Overlay.LyricsLanguage)
		overlayEngine.SetOffsetMs(cfg.Overlay.LyricsOffsetMs)
	}
}

//export goLyrifyReportBug
func goLyrifyReportBug() {
	body := fmt.Sprintf("lyrify%%20%s%%0A%%0ADescribe%%20el%%20problema:", version.Version)
	issue := version.GitHubURL + "/issues/new?title=Bug%20report&body=" + body
	mail := "mailto:" + version.AuthorEmail + "?subject=Lyrify%20bug%20" + version.Version
	_ = exec.Command("xdg-open", issue).Start()
	_ = exec.Command("xdg-open", mail).Start()
}

// preferTranslateLang remembers the last non-original lyrics language for toggle.
var preferTranslateLang = translate.LangES

func initPreferTranslateFromConfig(lang string) {
	n := translate.NormalizeLang(lang)
	if n != translate.LangOriginal {
		preferTranslateLang = n
	}
}

//export goLyrifyToggleTranslate
func goLyrifyToggleTranslate() C.int {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	cur := translate.NormalizeLang(cfg.Overlay.LyricsLanguage)
	next := translate.LangOriginal
	if cur == translate.LangOriginal {
		next = preferTranslateLang
		if next == "" || next == translate.LangOriginal {
			if i18n.ResolveUILang(cfg.Overlay.UILanguage) == "en" {
				next = translate.LangEN
			} else {
				next = translate.LangES
			}
		}
	} else {
		preferTranslateLang = cur
		next = translate.LangOriginal
	}
	cfg.Overlay.LyricsLanguage = next
	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: toggle translate: %v\n", err)
		return C.int(translate.LangIndex(cur))
	}
	if overlayEngine != nil {
		overlayEngine.SetLanguage(next)
	}
	return C.int(translate.LangIndex(next))
}

//export goLyrifyLaunchWindow
func goLyrifyLaunchWindow() {
	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: no se pudo resolver el ejecutable: %v\n", err)
		return
	}
	dir := filepath.Dir(exe)
	home, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(dir, "lyrify-window"),
		exe, // si el binario se compiló con -tags wails
	}
	if home != "" {
		candidates = append(candidates, filepath.Join(home, ".local", "bin", "lyrify-window"))
	}
	candidates = append(candidates, "/usr/bin/lyrify-window", "/usr/local/bin/lyrify-window")
	var lastErr error
	for _, bin := range candidates {
		if st, err := os.Stat(bin); err != nil || st.IsDir() {
			continue
		}
		cmd := exec.Command(bin, "--window")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Start(); err != nil {
			lastErr = err
			continue
		}
		go func() { _ = cmd.Wait() }()
		return
	}
	if lastErr != nil {
		fmt.Fprintf(os.Stderr, "lyrify: no se pudo abrir modo ventana: %v\n", lastErr)
		return
	}
	fmt.Fprintf(os.Stderr, "lyrify: no se encontró lyrify-window junto al ejecutable ni en ~/.local/bin o /usr/bin (¿compilaste make build-window?)\n")
}

//export goLyrifyResetPreferences
func goLyrifyResetPreferences() C.int {
	cfg, err := config.Reset()
	if err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: reset preferencias: %v\n", err)
		return 0
	}
	i18n.SetLanguage(cfg.Overlay.UILanguage)
	applySettingsToC(cfg.Overlay)
	applyClickThroughToC(cfg.Overlay.ClickThrough)
	C.lyrify_overlay_set_position(0, 0, 0)
	updateHideToTray(cfg.Overlay.TrayMode)
	if overlayEngine != nil {
		overlayEngine.SetLanguage(cfg.Overlay.LyricsLanguage)
		overlayEngine.SetOffsetMs(cfg.Overlay.LyricsOffsetMs)
	}
	return 1
}

//export goLyrifySavePosition
func goLyrifySavePosition(x C.int, y C.int, userPlaced C.int) {
	cfg, err := config.Load()
	if err != nil {
		cfg = config.Default()
	}
	cfg.Overlay.PosX = int(x)
	cfg.Overlay.PosY = int(y)
	cfg.Overlay.UserPlaced = userPlaced != 0
	if err := config.Save(cfg); err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: no se pudo guardar posición: %v\n", err)
	}
}
