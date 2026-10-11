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
	"sync/atomic"

	"os/exec"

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
	cfg.Overlay.LyricsOffsetMs = int(lyricsOffsetMs)
	if int(uiLang) == 1 {
		cfg.Overlay.UILanguage = "en"
	} else {
		cfg.Overlay.UILanguage = "es"
	}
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

//export goLyrifyResetPreferences
func goLyrifyResetPreferences() C.int {
	cfg, err := config.Reset()
	if err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: reset preferencias: %v\n", err)
		return 0
	}
	i18n.SetLanguage(cfg.Overlay.UILanguage)
	applySettingsToC(cfg.Overlay)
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
