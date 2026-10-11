package config

import (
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
	if o.ShowTitle != ShowTitleHover || o.SizeMode != SizeAuto {
		t.Fatalf("%+v", o)
	}
	if o.UILanguage != "en" {
		t.Fatalf("ui=%s", o.UILanguage)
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
	cfg := Default()
	if cfg.Overlay.UILanguage != "es" {
		t.Fatalf("default ui=%s", cfg.Overlay.UILanguage)
	}
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_MESSAGES", "C")
	t.Setenv("LANG", "C")
	t.Setenv("LANGUAGE", "")
	if i18n.DetectOSLanguage() != "en" {
		t.Fatalf("fallback want en, got %s", i18n.DetectOSLanguage())
	}
}
