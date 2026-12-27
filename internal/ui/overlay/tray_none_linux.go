//go:build linux && tray_none

package overlay

/*
#include <stdio.h>

static int lyrify_tray_wanted = 1;

void lyrify_tray_set_wanted(int wanted) { lyrify_tray_wanted = wanted ? 1 : 0; }

const char *lyrify_tray_backend_id(void) { return "none"; }

void lyrify_setup_tray(void) {
	if (!lyrify_tray_wanted) return;
	fprintf(stderr,
		"lyrify: sin biblioteca de bandeja en este build.\n"
		"lyrify: recomendado según Ubuntu:\n"
		"  20.04–20.10: sudo apt install libappindicator3-1 gir1.2-appindicator3-0.1\n"
		"  21.04+:      sudo apt install libayatana-appindicator3-1\n"
		"  fallback:    sudo apt install libayatana-appindicator-glib2  (TRAY=glib)\n"
		"lyrify: y recompilá con: make build\n"
		"lyrify: fallback activo — cerrar oculta; recuperá con otra ejecución o D-Bus Show.\n");
}
*/
import "C"
