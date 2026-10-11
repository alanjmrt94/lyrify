package i18n

import "strings"

// Lang is the UI language (es|en).
type Lang string

const (
	ES Lang = "es"
	EN Lang = "en"
)

var current = ES

// SetLanguage sets the active UI language.
func SetLanguage(lang string) {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "en", "en-us", "en_us":
		current = EN
	default:
		current = ES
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
		"deps.warning":   "Avisos del sistema",
		"deps.none":      "Sin avisos pendientes.",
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
		"deps.warning":   "System notices",
		"deps.none":      "No pending notices.",
	},
}
