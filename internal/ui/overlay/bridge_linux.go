//go:build linux

package overlay

/*
#include <stdlib.h>
void lyrify_overlay_show(void);
void lyrify_overlay_hide(void);
void lyrify_overlay_quit(void);
int lyrify_overlay_is_visible(void);
*/
import "C"

func CShowOverlay() {
	C.lyrify_overlay_show()
}

func CHideOverlay() {
	C.lyrify_overlay_hide()
}

func CQuitOverlay() {
	C.lyrify_overlay_quit()
}

func COverlayIsVisible() bool {
	return C.lyrify_overlay_is_visible() != 0
}
