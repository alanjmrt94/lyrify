package config

import (
	"os"
	"runtime"
	"testing"

	"github.com/alanjmrt94/lyrify/internal/i18n"
)

func TestNormalize(t *testing.T) {
	o := normalize(Overlay{
		FontSize:     3,
		LyricOpacity: 2,
		BgOpacity:    -1,
		ShowTitle:    "nope",
		SizeMode:     "x",
		UILanguage:   "en",
	})
	if o.FontSize != 14 || o.LyricOpacity != 1 || o.BgOpacity != 0 {
		t.Fatalf("%+v", o)
	}
	if o.ShowTitle != ShowTitleNever || o.SizeMode != SizeAuto {
		t.Fatalf("%+v", o)
	}
	if o.UILanguage != "en" {
		t.Fatalf("ui=%s", o.UILanguage)
	}
}

func TestDefaultInstallAppearance(t *testing.T) {
	cfg := Default()
	o := cfg.Overlay
	if o.FontSize != 25 {
		t.Fatalf("fontSize=%d", o.FontSize)
	}
	if o.LyricColor != "#E7FF00" || o.BgColor != "#4B006B" {
		t.Fatalf("colors lyric=%s bg=%s", o.LyricColor, o.BgColor)
	}
	if o.LyricOpacity != 1.0 || o.BgOpacity != 0.45 {
		t.Fatalf("opacity lyric=%v bg=%v", o.LyricOpacity, o.BgOpacity)
	}
	if o.ShowTitle != ShowTitleNever || o.SizeMode != SizeAuto {
		t.Fatalf("title=%s size=%s", o.ShowTitle, o.SizeMode)
	}
	if o.FixedWidth != 260 || o.FixedHeight != 36 {
		t.Fatalf("fixed %dx%d", o.FixedWidth, o.FixedHeight)
	}
	if o.TrayMode != TrayAuto || o.LyricsLanguage != LyricsLangOriginal {
		t.Fatalf("tray=%s lyrics=%s", o.TrayMode, o.LyricsLanguage)
	}
	if o.LyricsOffsetMs != 350 {
		t.Fatalf("offset=%d", o.LyricsOffsetMs)
	}
	if o.UILanguage != i18n.UILangAuto {
		t.Fatalf("default ui=%s", o.UILanguage)
	}
}

func TestDefaultUILanguageFromOS(t *testing.T) {
	t.Setenv("LC_ALL", "es_AR.UTF-8")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	t.Setenv("LANGUAGE", "")
	if i18n.DetectOSLanguage() != "es" {
		t.Fatalf("detect=%s", i18n.DetectOSLanguage())
	}
	if i18n.ResolveUILang(Default().Overlay.UILanguage) != "es" {
		t.Fatalf("resolve auto → %s", i18n.ResolveUILang(Default().Overlay.UILanguage))
	}
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_MESSAGES", "C")
	t.Setenv("LANG", "C")
	t.Setenv("LANGUAGE", "")
	got := i18n.DetectOSLanguage()
	if runtime.GOOS != "windows" && got != "en" {
		t.Fatalf("fallback want en, got %s", got)
	}
	if got != "en" && got != "es" {
		t.Fatalf("fallback want es|en, got %s", got)
	}
}

func TestSaveAtomicRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	cfg := Default()
	cfg.Overlay.FontSize = 30
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	path, err := Path()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("tmp leftover: %v", err)
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if got.Overlay.FontSize != 30 {
		t.Fatalf("fontSize=%d", got.Overlay.FontSize)
	}
}
