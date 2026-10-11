package i18n

import (
	"os"
	"strings"
)

// DetectOSLanguage returns "es" or "en" from the OS locale.
// If nothing usable is found, defaults to English.
func DetectOSLanguage() string {
	for _, key := range []string{"LC_ALL", "LC_MESSAGES", "LANG", "LANGUAGE"} {
		if code := localeToUI(os.Getenv(key)); code != "" {
			return code
		}
	}
	return "en"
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
