package translate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
)

// Language modes persisted in config / CLI.
const (
	LangOriginal = "original"
	LangES       = "es"
)

// Translator turns source-language lines into target-language lines (same length).
type Translator interface {
	Translate(ctx context.Context, texts []string, sourceLang, targetLang string) ([]string, error)
}

// NormalizeLang maps user/config values to a known mode.
func NormalizeLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case LangES, "español", "spanish", "es-es", "es_es":
		return LangES
	default:
		return LangOriginal
	}
}

// LangIndex maps lyricsLanguage to settings combo index (0 original, 1 es).
func LangIndex(lang string) int {
	if NormalizeLang(lang) == LangES {
		return 1
	}
	return 0
}

// LangFromIndex maps settings combo index to lyricsLanguage.
func LangFromIndex(i int) string {
	if i == 1 {
		return LangES
	}
	return LangOriginal
}

// HashLines fingerprints original lyric texts for cache invalidation.
func HashLines(song *lyrics.SongLyrics) string {
	if song == nil {
		return ""
	}
	h := sha256.New()
	for _, line := range song.Lines {
		_, _ = h.Write([]byte(line.Text))
		_, _ = h.Write([]byte{0})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ExtractTexts returns the lyric texts in order.
func ExtractTexts(song *lyrics.SongLyrics) []string {
	if song == nil {
		return nil
	}
	out := make([]string, len(song.Lines))
	for i, line := range song.Lines {
		out[i] = line.Text
	}
	return out
}

// WithTexts returns a copy of song with replaced line texts (timings preserved).
func WithTexts(song *lyrics.SongLyrics, texts []string) (*lyrics.SongLyrics, error) {
	if song == nil {
		return nil, fmt.Errorf("letra nula")
	}
	if len(texts) != len(song.Lines) {
		return nil, fmt.Errorf("traducción: %d textos para %d líneas", len(texts), len(song.Lines))
	}
	out := &lyrics.SongLyrics{
		TrackID: song.TrackID,
		Source:  song.Source + "+es",
		Synced:  song.Synced,
		Lines:   make([]lyrics.Line, len(song.Lines)),
	}
	for i, line := range song.Lines {
		text := strings.TrimSpace(texts[i])
		if text == "" {
			text = line.Text
		}
		out.Lines[i] = lyrics.Line{
			Text:    text,
			StartMs: line.StartMs,
			EndMs:   line.EndMs,
		}
	}
	return out, nil
}

// LikelyEnglish reports whether the lyric block looks primarily English.
// Simple heuristic for MVP (skip translation for clear non-English lyrics).
func LikelyEnglish(texts []string) bool {
	var b strings.Builder
	for _, t := range texts {
		b.WriteString(t)
		b.WriteByte(' ')
	}
	sample := strings.ToLower(b.String())
	if strings.TrimSpace(sample) == "" {
		return false
	}

	// Strong Spanish markers.
	spanishHits := 0
	for _, mark := range []string{"ñ", "¿", "¡", "ción", "aciones", "qué ", "más ", "está", "también", "porque"} {
		if strings.Contains(sample, mark) {
			spanishHits++
		}
	}
	if spanishHits >= 2 {
		return false
	}

	englishHits := 0
	for _, w := range []string{
		" the ", " and ", " you ", " i ", " me ", " my ", " love ", " don't ",
		" can't ", " it's ", " that ", " with ", " your ", " for ", " baby ",
		" yeah ", " oh ",
	} {
		if strings.Contains(" "+sample+" ", w) {
			englishHits++
		}
	}
	return englishHits >= 2 || (englishHits >= 1 && spanishHits == 0)
}
