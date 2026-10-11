package translate

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"unicode"

	"github.com/alanjmrt94/lyrify/internal/lyrics"
)

// Language modes persisted in config / CLI.
const (
	LangOriginal = "original"
	LangES       = "es"
	LangEN       = "en"
	LangZH       = "zh"
	LangIT       = "it"
	LangFR       = "fr"
	LangDE       = "de"
)

// SupportedTargets are Google Translate target codes (display languages).
var SupportedTargets = []string{LangES, LangEN, LangZH, LangIT, LangFR, LangDE}

// Translator turns source-language lines into target-language lines (same length).
type Translator interface {
	Translate(ctx context.Context, texts []string, sourceLang, targetLang string) ([]string, error)
}

// NormalizeLang maps user/config values to a known mode.
func NormalizeLang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case LangES, "español", "spanish", "es-es", "es_es":
		return LangES
	case LangEN, "english", "en-us", "en_us":
		return LangEN
	case LangZH, "zh-cn", "zh_cn", "zh-tw", "chinese", "中文":
		return LangZH
	case LangIT, "italian", "italiano":
		return LangIT
	case LangFR, "french", "français", "francais":
		return LangFR
	case LangDE, "german", "deutsch", "alemán", "aleman":
		return LangDE
	case LangOriginal, "", "orig", "source":
		return LangOriginal
	default:
		return LangOriginal
	}
}

// GoogleCode maps our lang id to a Google Translate language code.
func GoogleCode(lang string) string {
	switch NormalizeLang(lang) {
	case LangES:
		return "es"
	case LangEN:
		return "en"
	case LangZH:
		return "zh-CN"
	case LangIT:
		return "it"
	case LangFR:
		return "fr"
	case LangDE:
		return "de"
	default:
		return "auto"
	}
}

// LangIndex maps lyricsLanguage to settings combo index.
// 0 original, 1 es, 2 en, 3 zh, 4 it, 5 fr, 6 de
func LangIndex(lang string) int {
	switch NormalizeLang(lang) {
	case LangES:
		return 1
	case LangEN:
		return 2
	case LangZH:
		return 3
	case LangIT:
		return 4
	case LangFR:
		return 5
	case LangDE:
		return 6
	default:
		return 0
	}
}

// LangFromIndex maps settings combo index to lyricsLanguage.
func LangFromIndex(i int) string {
	switch i {
	case 1:
		return LangES
	case 2:
		return LangEN
	case 3:
		return LangZH
	case 4:
		return LangIT
	case 5:
		return LangFR
	case 6:
		return LangDE
	default:
		return LangOriginal
	}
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
func WithTexts(song *lyrics.SongLyrics, texts []string, targetLang string) (*lyrics.SongLyrics, error) {
	if song == nil {
		return nil, fmt.Errorf("letra nula")
	}
	if len(texts) != len(song.Lines) {
		return nil, fmt.Errorf("traducción: %d textos para %d líneas", len(texts), len(song.Lines))
	}
	targetLang = NormalizeLang(targetLang)
	suffix := targetLang
	if suffix == LangOriginal {
		suffix = "orig"
	}
	out := &lyrics.SongLyrics{
		TrackID: song.TrackID,
		Source:  song.Source + "+" + suffix,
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

// AlreadyTargetLang reports whether the sample already looks like targetLang.
func AlreadyTargetLang(texts []string, targetLang string) bool {
	targetLang = NormalizeLang(targetLang)
	if targetLang == LangOriginal || len(texts) == 0 {
		return true
	}
	var b strings.Builder
	for _, t := range texts {
		b.WriteString(t)
		b.WriteByte(' ')
	}
	sample := strings.ToLower(b.String())
	switch targetLang {
	case LangES:
		hits := 0
		for _, mark := range []string{"ñ", "¿", "¡", "ción", "qué ", "más ", "también"} {
			if strings.Contains(sample, mark) {
				hits++
			}
		}
		return hits >= 2
	case LangZH:
		for _, r := range sample {
			if unicode.Is(unicode.Han, r) {
				return true
			}
		}
		return false
	case LangFR:
		hits := 0
		for _, mark := range []string{"ç", "œ", " les ", " des ", " une ", " et ", " pour "} {
			if strings.Contains(sample, mark) {
				hits++
			}
		}
		return hits >= 2
	case LangIT:
		hits := 0
		for _, mark := range []string{" che ", " non ", " per ", " una ", " della ", " sono "} {
			if strings.Contains(sample, mark) {
				hits++
			}
		}
		return hits >= 2
	case LangDE:
		hits := 0
		for _, mark := range []string{"ä", "ö", "ü", "ß", " und ", " der ", " die ", " das ", " nicht "} {
			if strings.Contains(sample, mark) {
				hits++
			}
		}
		return hits >= 2
	case LangEN:
		return LikelyEnglish(texts)
	default:
		return false
	}
}

// LikelyEnglish reports whether the lyric block looks primarily English.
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
	if ContainsCJK(sample) {
		return false
	}
	spanishHits := 0
	for _, mark := range []string{"ñ", "¿", "¡", "ción", "qué ", "más ", "está", "también"} {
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
	} {
		if strings.Contains(" "+sample+" ", w) {
			englishHits++
		}
	}
	return englishHits >= 2 || (englishHits >= 1 && spanishHits == 0)
}

// ContainsCJK reports Han/Hiragana/Katakana presence.
func ContainsCJK(s string) bool {
	for _, r := range s {
		if unicode.Is(unicode.Han, r) || unicode.Is(unicode.Hiragana, r) || unicode.Is(unicode.Katakana, r) {
			return true
		}
	}
	return false
}
