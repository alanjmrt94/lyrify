package i18n

import (
	"os"
	"strings"
)

const (
	// UILangAuto: seguir el locale del SO (fallback inglés).
	UILangAuto = "auto"
)

// DetectOSLanguage devuelve "es" o "en" según el locale del SO.
// Si no hay nada usable, cae a inglés.
func DetectOSLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		if code := localeToUI(os.Getenv(key)); code != "" {
			return code
		}
	}
	if code := detectOSLanguagePlatform(); code != "" {
		return code
	}
	return "en"
}

// NormalizeUIPref mapea la preferencia guardada a auto|es|en.
// Vacío o desconocido → auto.
func NormalizeUIPref(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "es", "es-es", "es_es", "es-ar", "es_ar", "spanish", "español":
		return "es"
	case "en", "en-us", "en_us", "english":
		return "en"
	case UILangAuto, "system", "default", "":
		return UILangAuto
	default:
		return UILangAuto
	}
}

// ResolveUILang convierte la preferencia al idioma de UI (es|en).
func ResolveUILang(pref string) string {
	switch NormalizeUIPref(pref) {
	case "es":
		return "es"
	case "en":
		return "en"
	default:
		return DetectOSLanguage()
	}
}

func localeToUI(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "C" || raw == "POSIX" {
		return ""
	}
	// LANGUAGE can be "es:en:…"
	first := raw
	if i := strings.IndexAny(raw, ":;"); i >= 0 {
		first = raw[:i]
	}
	first = strings.ToLower(first)
	// "es_AR.UTF-8" → "es"
	if i := strings.IndexAny(first, "._@"); i >= 0 {
		first = first[:i]
	}
	switch first {
	case "es", "spa", "spanish":
		return "es"
	case "en", "eng", "english":
		return "en"
	default:
		return ""
	}
}

// langIDToUI mapea un LANGID de Windows (idioma primario) a es|en.
func langIDToUI(id uint16) string {
	switch id & 0x3ff {
	case 0x0a: // LANG_SPANISH
		return "es"
	case 0x09: // LANG_ENGLISH
		return "en"
	default:
		return ""
	}
}
