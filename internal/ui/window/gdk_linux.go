//go:build wails && linux

package window

/*
#cgo pkg-config: gtk+-3.0
#include <glib.h>
#include <string.h>

static void lyrify_window_gdk_log(const gchar *log_domain, GLogLevelFlags log_level,
                                  const gchar *message, gpointer user_data) {
	(void)log_domain;
	(void)user_data;
	if (message != NULL && strstr(message, "gdk_wayland_window_set_dbus_properties_libgtk_only") != NULL) {
		return;
	}
	g_log_default_handler(log_domain, log_level, message, user_data);
}

static void lyrify_window_install_gdk_handler(void) {
	g_log_set_handler(
		"Gdk",
		(GLogLevelFlags)(G_LOG_LEVEL_CRITICAL | G_LOG_FLAG_FATAL | G_LOG_FLAG_RECURSION),
		lyrify_window_gdk_log,
		NULL
	);
}
*/
import "C"

func init() {
	C.lyrify_window_install_gdk_handler()
}
