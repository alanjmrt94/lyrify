package i18n

// Lang is the UI language (es|en).
type Lang string

const (
	ES Lang = "es"
	EN Lang = "en"
)

var current = EN

// SetLanguage sets the active UI language (es|en|auto). Auto follows the OS.
func SetLanguage(lang string) {
	if ResolveUILang(lang) == "es" {
		current = ES
		return
	}
	current = EN
}

// NormalizeUILang maps a stored preference to auto|es|en.
func NormalizeUILang(lang string) string {
	return NormalizeUIPref(lang)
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
		"settings.title":           "Lyrify - Configuración",
		"tab.appearance":           "Apariencia",
		"tab.behavior":             "Posición",
		"tab.lyrics":               "Letras",
		"tab.system":               "Sistema",
		"font.size":                "Tamaño de letra",
		"color.lyric":              "Color de letra",
		"color.bg":                 "Color de fondo",
		"opacity.lyric":            "Opacidad letra %",
		"opacity.bg":               "Opacidad fondo %",
		"opacity.link":             "Vincular opacidades",
		"show.title":               "Mostrar título",
		"size.mode":                "Tamaño del recuadro",
		"tray":                     "Icono en bandeja",
		"tray.options":             "Opciones",
		"tray.quit":                "Salir",
		"lyrics.lang":              "Idioma de letra",
		"lyrics.offset":            "Desfase letra (ms)",
		"lyrics.multiline":         "Letra en varias líneas",
		"ui.lang":                  "Idioma de la interfaz",
		"ui.lang.auto":             "Autodetectar sistema",
		"apply":                    "Aplicar y guardar",
		"close":                    "Cerrar",
		"report":                   "Reportar un error",
		"reset":                    "Restablecer preferencias",
		"deps.warning":             "Avisos del sistema",
		"deps.none":                "Sin avisos pendientes.",
		"window.waiting":           "Esperando Spotify…",
		"window.prev":              "Anterior",
		"window.play":              "Reproducir",
		"window.pause":             "Pausa",
		"window.next":              "Siguiente",
		"window.settings":          "Configuración",
		"window.translate":         "Autotraducir",
		"window.translate.on":      "Autotraducir activado",
		"window.translate.off":     "Autotraducir desactivado",
		"window.launchOverlay":     "Abrir overlay flotante",
		"window.tip.prev":          "Anterior (F9 / ←)",
		"window.tip.play":          "Reproducir (F10 / Espacio)",
		"window.tip.pause":         "Pausar (F10 / Espacio)",
		"window.tip.next":          "Siguiente (F11 / →)",
		"window.tip.settings":      "Configuración",
		"window.tip.translate.on":  "Activar autotraducir",
		"window.tip.translate.off": "Desactivar autotraducir (mostrar original)",
		"window.tip.overlay":       "Abrir el overlay flotante (GTK)",
	},
	EN: {
		"settings.title":           "Lyrify - Settings",
		"tab.appearance":           "Appearance",
		"tab.behavior":             "Position",
		"tab.lyrics":               "Lyrics",
		"tab.system":               "System",
		"font.size":                "Font size",
		"color.lyric":              "Lyric color",
		"color.bg":                 "Background color",
		"opacity.lyric":            "Lyric opacity %",
		"opacity.bg":               "Background opacity %",
		"opacity.link":             "Link opacities",
		"show.title":               "Show title",
		"size.mode":                "Overlay size",
		"tray":                     "Tray icon",
		"tray.options":             "Options",
		"tray.quit":                "Quit",
		"lyrics.lang":              "Lyrics language",
		"lyrics.offset":            "Lyrics offset (ms)",
		"lyrics.multiline":         "Multi-line lyrics",
		"ui.lang":                  "UI language",
		"ui.lang.auto":             "Detect system language",
		"apply":                    "Apply and save",
		"close":                    "Close",
		"report":                   "Report a bug",
		"reset":                    "Reset preferences",
		"deps.warning":             "System notices",
		"deps.none":                "No pending notices.",
		"window.waiting":           "Waiting for Spotify…",
		"window.prev":              "Previous",
		"window.play":              "Play",
		"window.pause":             "Pause",
		"window.next":              "Next",
		"window.settings":          "Settings",
		"window.translate":         "Auto-translate",
		"window.translate.on":      "Auto-translate on",
		"window.translate.off":     "Auto-translate off",
		"window.launchOverlay":     "Open floating overlay",
		"window.tip.prev":          "Previous (F9 / ←)",
		"window.tip.play":          "Play (F10 / Space)",
		"window.tip.pause":         "Pause (F10 / Space)",
		"window.tip.next":          "Next (F11 / →)",
		"window.tip.settings":      "Settings",
		"window.tip.translate.on":  "Enable auto-translate",
		"window.tip.translate.off": "Disable auto-translate (show original)",
		"window.tip.overlay":       "Open the floating overlay (GTK)",
	},
}
