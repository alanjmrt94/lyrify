package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/alanjmrt94/lyrify/internal/fsutil"
	"github.com/alanjmrt94/lyrify/internal/i18n"
	"github.com/alanjmrt94/lyrify/internal/translate"
)

// ShowTitle modes for the overlay chrome (artist — title + transport).
const (
	ShowTitleNever  = "never"
	ShowTitleHover  = "hover"
	ShowTitleAlways = "always"
)

// Size modes for the overlay box.
const (
	SizeAuto  = "auto"
	SizeFixed = "fixed"
)

// Tray modes for the status-area icon.
const (
	TrayAuto     = "auto"     // use compiled backend if present
	TrayEnabled  = "enabled"  // force tray on
	TrayDisabled = "disabled" // no tray icon (D-Bus Show still works)
)

// Lyrics language modes (re-exported for convenience).
const (
	LyricsLangOriginal = translate.LangOriginal
	LyricsLangES       = translate.LangES
)

// Overlay holds persisted overlay appearance / behavior.
type Overlay struct {
	FontSize       int     `json:"fontSize"`
	LyricColor     string  `json:"lyricColor"`   // #RRGGBB
	BgColor        string  `json:"bgColor"`      // #RRGGBB
	LyricOpacity   float64 `json:"lyricOpacity"` // 0..1
	BgOpacity      float64 `json:"bgOpacity"`    // 0..1
	LinkOpacity    bool    `json:"linkOpacity"`
	ShowTitle      string  `json:"showTitle"` // never|hover|always
	SizeMode       string  `json:"sizeMode"`  // auto|fixed
	FixedWidth     int     `json:"fixedWidth"`
	FixedHeight    int     `json:"fixedHeight"`
	TrayMode       string  `json:"trayMode"`       // auto|enabled|disabled
	LyricsLanguage string  `json:"lyricsLanguage"` // original|es|en|zh|it|fr|de
	PosX           int     `json:"posX"`
	PosY           int     `json:"posY"`
	UserPlaced     bool    `json:"userPlaced"`
	LyricsOffsetMs int     `json:"lyricsOffsetMs"` // negativo = mostrar antes
	UILanguage     string  `json:"uiLanguage"`     // auto|es|en
	Multiline      bool    `json:"multiline"`      // false = una sola línea (default)
	HideDepHints   bool    `json:"hideDepHints"`   // no volver a mostrar avisos no críticos
	ClickThrough   bool    `json:"clickThrough"`   // overlay ignora clics (juegos)
}

// File is the on-disk document.
type File struct {
	Overlay Overlay `json:"overlay"`
}

// Default returns sensible defaults.
func Default() File {
	return File{
		Overlay: Overlay{
			FontSize:       25,
			LyricColor:     "#E7FF00",
			BgColor:        "#4B006B",
			LyricOpacity:   1.0,
			BgOpacity:      0.45,
			LinkOpacity:    false,
			ShowTitle:      ShowTitleNever,
			SizeMode:       SizeAuto,
			FixedWidth:     260,
			FixedHeight:    36,
			TrayMode:       TrayAuto,
			LyricsLanguage: LyricsLangOriginal,
			PosX:           0,
			PosY:           0,
			UserPlaced:     false,
			LyricsOffsetMs: 350,
			UILanguage:     i18n.UILangAuto,
			Multiline:      false,
			HideDepHints:   false,
			ClickThrough:   false,
		},
	}
}

// Reset escribe los defaults de fábrica (idioma de UI: auto).
func Reset() (File, error) {
	cfg := Default()
	if err := Save(cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// Path returns ~/.config/lyrify/config.json (or OS equivalent).
func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lyrify", "config.json"), nil
}

// Load reads config from disk, or defaults if missing.
func Load() (File, error) {
	path, err := Path()
	if err != nil {
		return Default(), err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Default(), nil
		}
		return Default(), err
	}
	cfg := Default()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Default(), err
	}
	cfg.Overlay = normalize(cfg.Overlay)
	return cfg, nil
}

// Save writes config to disk.
func Save(cfg File) error {
	cfg.Overlay = normalize(cfg.Overlay)
	path, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, data, 0o600)
}

func normalize(o Overlay) Overlay {
	if o.FontSize < 14 {
		o.FontSize = 14
	}
	if o.FontSize > 72 {
		o.FontSize = 72
	}
	o.LyricOpacity = clamp01(o.LyricOpacity)
	o.BgOpacity = clamp01(o.BgOpacity)
	if o.LyricColor == "" {
		o.LyricColor = "#E7FF00"
	}
	if o.BgColor == "" {
		o.BgColor = "#4B006B"
	}
	switch o.ShowTitle {
	case ShowTitleNever, ShowTitleHover, ShowTitleAlways:
	default:
		o.ShowTitle = ShowTitleNever
	}
	switch o.SizeMode {
	case SizeAuto, SizeFixed:
	default:
		o.SizeMode = SizeAuto
	}
	switch o.TrayMode {
	case TrayAuto, TrayEnabled, TrayDisabled:
	default:
		o.TrayMode = TrayAuto
	}
	o.LyricsLanguage = translate.NormalizeLang(o.LyricsLanguage)
	o.UILanguage = i18n.NormalizeUILang(o.UILanguage)
	if o.LyricsOffsetMs < -10_000 {
		o.LyricsOffsetMs = -10_000
	}
	if o.LyricsOffsetMs > 10_000 {
		o.LyricsOffsetMs = 10_000
	}
	if o.FixedWidth < 120 {
		o.FixedWidth = 120
	}
	if o.FixedHeight < 36 {
		o.FixedHeight = 36
	}
	return o
}

// TrayModeIndex maps trayMode string to dialog combo index.
func TrayModeIndex(mode string) int {
	switch mode {
	case TrayEnabled:
		return 1
	case TrayDisabled:
		return 2
	default:
		return 0
	}
}

// TrayModeFromIndex maps dialog combo index to trayMode string.
func TrayModeFromIndex(i int) string {
	switch i {
	case 1:
		return TrayEnabled
	case 2:
		return TrayDisabled
	default:
		return TrayAuto
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
