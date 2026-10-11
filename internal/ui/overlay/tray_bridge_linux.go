//go:build linux

package overlay

/*
const char *lyrify_tray_backend_id(void);
*/
import "C"

func CTrayBackendID() string {
	return C.GoString(C.lyrify_tray_backend_id())
}
