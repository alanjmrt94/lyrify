package i18n

import "strings"

// Lang is the UI language (es|en).
type Lang string

const (
	ES Lang = "es"
	EN Lang = "en"
)

var current = EN

// SetLanguage sets the active UI language (es|en). Unknown → English.
func SetLanguage(lang string) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "es", "es-es", "es_es", "es-ar", "es_ar", "spanish", "español":
		current = ES
	case "en", "en-us", "en_us", "english":
		current = EN
	default:
		current = EN
	}
}

// NormalizeUILang maps a value to es|en (default English).
func NormalizeUILang(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "es", "es-es", "es_es", "es-ar", "es_ar", "spanish", "español":
		return "es"
	case "en", "en-us", "en_us", "english":
		return "en"
	case "":
		return DetectOSLanguage()
	default:
		return "en"
	}
}

// Language returns the active UI language.
func Language() Lang { return current }

// T returns the translated string for key (falls back to key).
func T(key string) string {
	if m, ok := catalogs[current]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	if m, ok := catalogs[ES]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	return key
}

var catalogs = map[Lang]map[string]string{
	ES: {
		"settings.title": "Lyrify - Configuración",
		"tab.appearance": "Apariencia",
		"tab.behavior":   "Posición",
		"tab.lyrics":     "Letras",
		"tab.system":     "Sistema",
		"font.size":      "Tamaño de letra",
		"color.lyric":    "Color de letra",
		"color.bg":       "Color de fondo",
		"opacity.lyric":  "Opacidad letra %",
		"opacity.bg":     "Opacidad fondo %",
		"opacity.link":   "Vincular opacidades",
		"show.title":     "Mostrar título",
		"size.mode":      "Tamaño del recuadro",
		"tray":           "Icono en bandeja",
		"lyrics.lang":    "Idioma de letra",
		"lyrics.offset":  "Desfase letra (ms)",
		"ui.lang":        "Idioma de la interfaz",
		"apply":          "Aplicar y guardar",
		"close":          "Cerrar",
		"report":         "Reportar un error",
		"reset":          "Restablecer preferencias",
		"deps.warning":   "Avisos del sistema",
		"deps.none":      "Sin avisos pendientes.",
		"window.waiting": "Esperando Spotify…",
		"window.prev":    "Anterior",
		"window.play":    "Reproducir",
		"window.pause":   "Pausa",
		"window.next":    "Siguiente",
	},
	EN: {
		"settings.title": "Lyrify - Settings",
		"tab.appearance": "Appearance",
		"tab.behavior":   "Position",
		"tab.lyrics":     "Lyrics",
		"tab.system":     "System",
		"font.size":      "Font size",
		"color.lyric":    "Lyric color",
		"color.bg":       "Background color",
		"opacity.lyric":  "Lyric opacity %",
		"opacity.bg":     "Background opacity %",
		"opacity.link":   "Link opacities",
		"show.title":     "Show title",
		"size.mode":      "Overlay size",
		"tray":           "Tray icon",
		"lyrics.lang":    "Lyrics language",
		"lyrics.offset":  "Lyrics offset (ms)",
		"ui.lang":        "UI language",
		"apply":          "Apply and save",
		"close":          "Close",
		"report":         "Report a bug",
		"reset":          "Reset preferences",
		"deps.warning":   "System notices",
		"deps.none":      "No pending notices.",
		"window.waiting": "Waiting for Spotify…",
		"window.prev":    "Previous",
		"window.play":    "Play",
		"window.pause":   "Pause",
		"window.next":    "Next",
	},
}
