package main

import (
	"testing"

	"github.com/alanjmrt94/lyrify/internal/translate"
)

func TestResolveLyricsLangFlagWins(t *testing.T) {
	if got := resolveLyricsLang("es"); got != translate.NormalizeLang("es") {
		t.Fatalf("flag es → %q", got)
	}
	if got := resolveLyricsLang(""); got == "" {
		t.Fatal("sin flag debe devolver un idioma")
	}
}
