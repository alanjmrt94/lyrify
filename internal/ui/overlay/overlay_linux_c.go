//go:build linux

package overlay

/*
#cgo pkg-config: gtk+-3.0 x11
#cgo LDFLAGS: -lm
#include <gtk/gtk.h>
#include <gdk/gdkx.h>
#include <X11/Xatom.h>
#include <X11/Xlib.h>
#include <cairo.h>
#include <math.h>
#include <stddef.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// Tray: implementado en tray_*_linux.go (glib | ayatana3 | legacy | none).
void lyrify_setup_tray(void);
void lyrify_tray_set_wanted(int wanted);
const char *lyrify_tray_backend_id(void);

// Resuelve icono de bandeja desde LYRIFY_TRAY_ICON (ruta a .png).
// Devuelve 1 si hay ruta propia (theme_dir + nombre sin extensión); 0 → icono de tema.
int lyrify_tray_resolve_icon(char *theme_dir, size_t theme_n, char *icon_name, size_t name_n) {
	const char *path = g_getenv("LYRIFY_TRAY_ICON");
	if (theme_dir != NULL && theme_n > 0) theme_dir[0] = 0;
	if (icon_name == NULL || name_n == 0) return 0;
	if (path == NULL || path[0] == 0) {
		snprintf(icon_name, name_n, "multimedia-player");
		return 0;
	}
	gchar *dir = g_path_get_dirname(path);
	gchar *base = g_path_get_basename(path);
	if (theme_dir != NULL && theme_n > 0 && dir != NULL) {
		snprintf(theme_dir, theme_n, "%s", dir);
	}
	if (base != NULL) {
		gchar *dot = strrchr(base, '.');
		if (dot != NULL) *dot = 0;
		snprintf(icon_name, name_n, "%s", base);
	} else {
		snprintf(icon_name, name_n, "lyrify");
	}
	g_free(dir);
	g_free(base);
	return 1;
}

extern void goLyrifyControl(int action);
extern int goLyrifyCloseRequest(void);
extern void goLyrifyTrayAction(int action);
extern void goLyrifySaveSettings(
	int font_size,
	const char *lyric_color,
	const char *bg_color,
	double lyric_opacity,
	double bg_opacity,
	int link_opacity,
	int show_title,
	int size_mode,
	int fixed_w,
	int fixed_h,
	int tray_mode,
	int lyrics_lang,
	int lyrics_offset_ms,
	int ui_pref,
	int multiline,
	int click_through
);
extern void goLyrifySavePosition(int x, int y, int user_placed);
extern void goLyrifyReportBug(void);
extern int goLyrifyResetPreferences(void);
extern void goLyrifyLaunchWindow(void);
extern int goLyrifyToggleTranslate(void); // returns new lyrics_lang index

typedef struct {
	double bg_r, bg_g, bg_b, bg_a;
	double fg_r, fg_g, fg_b, fg_a;
	int font_size;
	int show_title; // 0 never, 1 hover, 2 always
	int size_mode;  // 0 auto, 1 fixed
	int fixed_w, fixed_h;
	int link_opacity;
	int multiline; // 0 single line (default), 1 wrap
	char lyric_color[16];
	char bg_color[16];
} LyrifySettings;

static LyrifySettings lyrify_settings;
static LyrifySettings lyrify_settings_saved; // último estado aplicado/guardado
static int lyrify_tray_mode_saved = 0;
static int lyrify_lyrics_lang_saved = 0;
static int lyrify_settings_dirty = 0;
static GtkWidget* lyrify_window = NULL;
static volatile int lyrify_visible_flag = 0;
static GtkWidget* lyrify_chrome = NULL;
static GtkWidget* lyrify_top = NULL;
static GtkWidget* lyrify_btn_translate = NULL;
static GtkWidget* lyrify_track = NULL;
static GtkWidget* lyrify_lyric = NULL;
static GtkWidget* lyrify_btn_play = NULL;
static GtkWidget* lyrify_settings_dialog = NULL;
static int lyrify_pointer_inside = 0;

// Auto-size horizontal anchor: 0 = center, 1 = left edge, 2 = right edge.
#define LYRIFY_EDGE_CENTER 0
#define LYRIFY_EDGE_LEFT   1
#define LYRIFY_EDGE_RIGHT  2
#define LYRIFY_EDGE_SNAP_PX 32

static int lyrify_edge_mode = LYRIFY_EDGE_CENTER;
static int lyrify_user_placed = 0;
static int lyrify_have_saved_pos = 0;
static int lyrify_saved_x = 0;
static int lyrify_saved_y = 0;
static int lyrify_resizing = 0;
static int lyrify_hints_applied = 0;
static guint lyrify_pip_timer = 0;
static guint lyrify_pos_save_timer = 0;

// Settings dialog widgets
static GtkWidget* dlg_font = NULL;
static GtkWidget* dlg_lyric_op = NULL;
static GtkWidget* dlg_bg_op = NULL;
static GtkWidget* dlg_both_op = NULL;
static GtkWidget* dlg_link = NULL;
static GtkWidget* dlg_show = NULL;
static GtkWidget* dlg_size = NULL;
static GtkWidget* dlg_tray = NULL;
static GtkWidget* dlg_lyrics_lang = NULL;
static GtkWidget* dlg_lyrics_offset = NULL;
static GtkWidget* dlg_multiline = NULL;
static GtkWidget* dlg_click_through = NULL;
static GtkWidget* dlg_ui_lang = NULL;
static GtkWidget* dlg_deps_label = NULL;
static GtkWidget* dlg_fixed_w = NULL;
static GtkWidget* dlg_fixed_h = NULL;
static GtkWidget* dlg_lyric_color = NULL;
static GtkWidget* dlg_bg_color = NULL;
static GtkWidget* dlg_lyric_swatch = NULL;
static GtkWidget* dlg_bg_swatch = NULL;
static int lyrify_tray_mode = 0; // 0 auto, 1 on, 2 off
static int lyrify_lyrics_lang = 0; // 0 original, 1..6 targets
static int lyrify_lyrics_offset_ms = 0;
static int lyrify_lyrics_offset_saved = 0;
static int lyrify_ui_pref = 0; // 0 auto, 1 es, 2 en
static int lyrify_ui_pref_saved = 0;
static int lyrify_ui_os = 1; // 0 es, 1 en
static int lyrify_ui_lang = 1; // resuelto: 0 es, 1 en
static int lyrify_ui_lang_saved = 1;
static int lyrify_click_through = 0;
static int lyrify_click_through_saved = 0;
static char lyrify_deps_notice[512] = "";

static void lyrify_apply_click_through(void);

static void lyrify_resolve_ui_lang(void) {
	if (lyrify_ui_pref == 1) {
		lyrify_ui_lang = 0;
	} else if (lyrify_ui_pref == 2) {
		lyrify_ui_lang = 1;
	} else {
		lyrify_ui_lang = lyrify_ui_os;
	}
}

static const char *tr(const char *es, const char *en) {
	return lyrify_ui_lang == 1 ? en : es;
}

static GtkWidget *lyrify_new_settings_grid(void) {
	GtkWidget *grid = gtk_grid_new();
	gtk_grid_set_row_spacing(GTK_GRID(grid), 10);
	gtk_grid_set_column_spacing(GTK_GRID(grid), 12);
	gtk_widget_set_margin_top(grid, 8);
	gtk_widget_set_margin_bottom(grid, 8);
	gtk_widget_set_margin_start(grid, 4);
	gtk_widget_set_margin_end(grid, 4);
	return grid;
}

#define LYRIFY_DEFAULT_LYRIC_COLOR "#E7FF00"
#define LYRIFY_DEFAULT_BG_COLOR    "#4B006B"
static gulong dlg_lyric_op_handler = 0;
static gulong dlg_bg_op_handler = 0;
static double link_anchor_lyric = 1.0;
static double link_anchor_bg = 0.45;
static double link_master = 0.0;

static double clamp01(double v) {
	if (v < 0) return 0;
	if (v > 1) return 1;
	return v;
}

static int parse_hex_color(const char *hex, double *r, double *g, double *b) {
	unsigned int rv = 0, gv = 0, bv = 0;
	if (hex == NULL || hex[0] != '#') return 0;
	if (strlen(hex) == 7 && sscanf(hex, "#%02x%02x%02x", &rv, &gv, &bv) == 3) {
		*r = rv / 255.0; *g = gv / 255.0; *b = bv / 255.0;
		return 1;
	}
	return 0;
}

static void color_to_hex(double r, double g, double b, char *out, size_t n) {
	snprintf(out, n, "#%02X%02X%02X",
		(int)lround(clamp01(r) * 255.0),
		(int)lround(clamp01(g) * 255.0),
		(int)lround(clamp01(b) * 255.0));
}

static int lyrify_native_surface_ok(GtkWidget *widget) {
	if (widget == NULL || !gtk_widget_get_mapped(widget)) return 0;
	GdkWindow *gw = gtk_widget_get_window(widget);
	if (gw == NULL || !GDK_IS_WINDOW(gw)) return 0;
	const char *tn = G_OBJECT_TYPE_NAME(gw);
	if (tn == NULL) return 0;
	if (g_str_has_prefix(tn, "GdkWaylandWindow")) return 1;
	if (g_str_has_prefix(tn, "GdkX11Window")) return 1;
	return 0;
}

// Firefox-style PiP on X11/GNOME: ask the WM for ABOVE + STICKY via EWMH.
static void lyrify_x11_force_pip(GtkWidget *widget) {
	if (widget == NULL) return;
	GdkDisplay *display = gtk_widget_get_display(widget);
	if (display == NULL || !GDK_IS_X11_DISPLAY(display)) return;
	GdkWindow *gw = gtk_widget_get_window(widget);
	if (gw == NULL || !GDK_IS_X11_WINDOW(gw)) return;

	Display *dpy = GDK_DISPLAY_XDISPLAY(display);
	Window xid = GDK_WINDOW_XID(gw);
	Atom wm_state = XInternAtom(dpy, "_NET_WM_STATE", False);
	Atom above = XInternAtom(dpy, "_NET_WM_STATE_ABOVE", False);
	Atom sticky = XInternAtom(dpy, "_NET_WM_STATE_STICKY", False);
	Atom skip_task = XInternAtom(dpy, "_NET_WM_STATE_SKIP_TASKBAR", False);
	Atom skip_pager = XInternAtom(dpy, "_NET_WM_STATE_SKIP_PAGER", False);
	Atom wm_type = XInternAtom(dpy, "_NET_WM_WINDOW_TYPE", False);
	Atom type_util = XInternAtom(dpy, "_NET_WM_WINDOW_TYPE_UTILITY", False);

	Atom states[4] = { above, sticky, skip_task, skip_pager };
	XChangeProperty(dpy, xid, wm_state, XA_ATOM, 32, PropModeReplace,
		(unsigned char *)states, 4);
	XChangeProperty(dpy, xid, wm_type, XA_ATOM, 32, PropModeReplace,
		(unsigned char *)&type_util, 1);

	// Also notify the WM with ClientMessage (_NET_WM_STATE_ADD = 1).
	Atom add_atoms[4] = { above, sticky, skip_task, skip_pager };
	for (int i = 0; i < 4; i++) {
		XEvent ev;
		memset(&ev, 0, sizeof(ev));
		ev.xclient.type = ClientMessage;
		ev.xclient.window = xid;
		ev.xclient.message_type = wm_state;
		ev.xclient.format = 32;
		ev.xclient.data.l[0] = 1; // ADD
		ev.xclient.data.l[1] = (long)add_atoms[i];
		ev.xclient.data.l[2] = 0;
		ev.xclient.data.l[3] = 1; // application
		ev.xclient.data.l[4] = 0;
		XSendEvent(dpy, DefaultRootWindow(dpy), False,
			SubstructureRedirectMask | SubstructureNotifyMask, &ev);
	}
	XRaiseWindow(dpy, xid);
	XFlush(dpy);
}

// Keep overlay in "picture-in-picture" / top-view stacking, like Firefox PiP.
static void lyrify_force_pip(void) {
	if (!lyrify_native_surface_ok(lyrify_window)) return;
	gtk_window_set_keep_above(GTK_WINDOW(lyrify_window), TRUE);
	lyrify_x11_force_pip(lyrify_window);
}

static gboolean lyrify_on_focus_out(GtkWidget *widget, GdkEvent *event, gpointer data) {
	(void)widget; (void)event; (void)data;
	// Re-assert immediately when another window takes focus.
	lyrify_force_pip();
	return FALSE;
}

static gboolean lyrify_on_window_state(GtkWidget *widget, GdkEventWindowState *event, gpointer data) {
	(void)widget; (void)data;
	if (event != NULL && (event->changed_mask & (GDK_WINDOW_STATE_ABOVE | GDK_WINDOW_STATE_FOCUSED)) != 0) {
		if (!(event->new_window_state & GDK_WINDOW_STATE_ABOVE)) {
			lyrify_force_pip();
		}
	}
	return FALSE;
}

static gboolean lyrify_pip_tick(gpointer data) {
	(void)data;
	lyrify_force_pip();
	return G_SOURCE_CONTINUE;
}

static gboolean lyrify_apply_hints_later(gpointer data) {
	(void)data;
	if (!lyrify_native_surface_ok(lyrify_window)) {
		return G_SOURCE_CONTINUE;
	}
	lyrify_hints_applied = 1;
	lyrify_force_pip();
	if (lyrify_pip_timer == 0) {
		// Light watchdog: GNOME sometimes drops ABOVE after focus changes.
		lyrify_pip_timer = g_timeout_add(1200, lyrify_pip_tick, NULL);
	}
	return G_SOURCE_REMOVE;
}

static gboolean lyrify_on_map_event(GtkWidget *widget, GdkEventAny *event, gpointer data) {
	(void)widget; (void)event; (void)data;
	g_timeout_add(50, lyrify_apply_hints_later, NULL);
	lyrify_apply_click_through();
	return FALSE;
}

static void lyrify_apply_click_through(void) {
	if (lyrify_window == NULL) return;
	GdkWindow *gw = gtk_widget_get_window(lyrify_window);
	if (gw == NULL) return;
	if (lyrify_click_through) {
		cairo_region_t *empty = cairo_region_create();
		gdk_window_input_shape_combine_region(gw, empty, 0, 0);
		cairo_region_destroy(empty);
		gtk_window_set_accept_focus(GTK_WINDOW(lyrify_window), FALSE);
	} else {
		gdk_window_input_shape_combine_region(gw, NULL, 0, 0);
		gtk_window_set_accept_focus(GTK_WINDOW(lyrify_window), TRUE);
	}
}

void lyrify_overlay_set_click_through(int on) {
	lyrify_click_through = on ? 1 : 0;
	lyrify_apply_click_through();
}

static void lyrify_overlay_show_win(void) {
	if (lyrify_window == NULL) return;
	gtk_widget_show(lyrify_window);
	gtk_window_present(GTK_WINDOW(lyrify_window));
	lyrify_visible_flag = 1;
	lyrify_force_pip();
	lyrify_apply_click_through();
}

static void lyrify_overlay_hide_win(void) {
	if (lyrify_settings_dialog != NULL) {
		gtk_widget_hide(lyrify_settings_dialog);
	}
	if (lyrify_window != NULL) {
		gtk_widget_hide(lyrify_window);
	}
	lyrify_visible_flag = 0;
}

static gboolean lyrify_idle_show(gpointer data) {
	(void)data;
	lyrify_overlay_show_win();
	return G_SOURCE_REMOVE;
}

static gboolean lyrify_idle_hide(gpointer data) {
	(void)data;
	lyrify_overlay_hide_win();
	return G_SOURCE_REMOVE;
}

void lyrify_overlay_show(void) { g_idle_add(lyrify_idle_show, NULL); }
void lyrify_overlay_hide(void) { g_idle_add(lyrify_idle_hide, NULL); }

int lyrify_overlay_is_visible(void) {
	return lyrify_visible_flag ? 1 : 0;
}

static void lyrify_on_destroy(GtkWidget *widget, gpointer data) {
	(void)widget; (void)data;
	lyrify_window = NULL;
	lyrify_chrome = NULL;
	lyrify_top = NULL;
	lyrify_btn_translate = NULL;
	lyrify_track = NULL;
	lyrify_lyric = NULL;
	lyrify_btn_play = NULL;
	lyrify_visible_flag = 0;
	if (lyrify_pip_timer != 0) {
		g_source_remove(lyrify_pip_timer);
		lyrify_pip_timer = 0;
	}
	gtk_main_quit();
}

static gboolean lyrify_on_delete(GtkWidget *widget, GdkEvent *event, gpointer data) {
	(void)widget; (void)event; (void)data;
	// 1 = ocultar al tray; 0 = salir del todo.
	if (goLyrifyCloseRequest()) {
		lyrify_overlay_hide_win();
		return TRUE;
	}
	gtk_main_quit();
	return FALSE;
}

static void lyrify_on_close_clicked(GtkButton *b, gpointer data) {
	(void)b; (void)data;
	if (goLyrifyCloseRequest()) {
		lyrify_overlay_hide_win();
		return;
	}
	gtk_main_quit();
}

static void lyrify_apply_css(void) {
	static GtkCssProvider *provider = NULL;
	if (provider == NULL) {
		provider = gtk_css_provider_new();
		gtk_style_context_add_provider_for_screen(
			gdk_screen_get_default(),
			GTK_STYLE_PROVIDER(provider),
			GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);
	}
	char css[1536];
	snprintf(css, sizeof(css),
		"label.lyrify-track { color: rgba(190,198,208,0.95); font-size: 12px; }"
		"label.lyrify-lyric { color: rgba(%d,%d,%d,%.3f); font-size: %dpx; font-weight: 600; }"
		"button.lyrify-btn {"
		"  background: rgba(255,255,255,0.10); color: #f4f6f8; border: none;"
		"  border-radius: 999px; min-width: 28px; min-height: 24px; padding: 0 6px;"
		"  font-size: 12px;"
		"}"
		"button.lyrify-gear, button.lyrify-close, button.lyrify-translate {"
		"  background: transparent; color: #9aa3ad; border: none;"
		"  border-radius: 0; min-width: 22px; min-height: 22px;"
		"  padding: 0; margin: 0;"
		"  outline: none;"
		"  font-size: 13px; font-weight: 600;"
		"  box-shadow: none;"
		"}"
		"button.lyrify-gear image, button.lyrify-close image { margin: 0; padding: 0; }"
		"button.lyrify-translate-on {"
		"  background: transparent; color: #1db954;"
		"}"
		"button.lyrify-btn:hover {"
		"  background: rgba(29,185,84,0.40);"
		"}"
		"button.lyrify-gear:hover, button.lyrify-close:hover,"
		"button.lyrify-translate:hover {"
		"  background: transparent; color: #f4f6f8;"
		"}"
		"button.lyrify-translate-on:hover {"
		"  background: transparent; color: #1ed760;"
		"}"
		"button.lyrify-dialog-close {"
		"  padding: 2px 10px; min-height: 0; font-size: 12px;"
		"}",
		(int)lround(lyrify_settings.fg_r * 255.0),
		(int)lround(lyrify_settings.fg_g * 255.0),
		(int)lround(lyrify_settings.fg_b * 255.0),
		lyrify_settings.fg_a,
		lyrify_settings.font_size);
	gtk_css_provider_load_from_data(provider, css, -1, NULL);
}

static int lyrify_monitor_geo(GdkRectangle *geo) {
	if (lyrify_window == NULL || geo == NULL) return 0;
	GdkDisplay *display = gtk_widget_get_display(lyrify_window);
	if (display == NULL) return 0;
	gint wx = 0, wy = 0;
	gtk_window_get_position(GTK_WINDOW(lyrify_window), &wx, &wy);
	GdkMonitor *monitor = gdk_display_get_monitor_at_point(display, wx, wy);
	if (monitor == NULL) monitor = gdk_display_get_primary_monitor(display);
	if (monitor == NULL) return 0;
	gdk_monitor_get_geometry(monitor, geo);
	return 1;
}

static void lyrify_detect_edge_mode(void) {
	if (lyrify_window == NULL) return;
	GdkRectangle geo;
	if (!lyrify_monitor_geo(&geo)) return;
	gint x = 0, y = 0, w = 0, h = 0;
	gtk_window_get_position(GTK_WINDOW(lyrify_window), &x, &y);
	gtk_window_get_size(GTK_WINDOW(lyrify_window), &w, &h);
	if (w < 2) return;
	int dist_l = x - geo.x;
	int dist_r = (geo.x + geo.width) - (x + w);
	if (dist_l < 0) dist_l = -dist_l;
	if (dist_r < 0) dist_r = -dist_r;
	if (dist_l <= LYRIFY_EDGE_SNAP_PX && dist_l <= dist_r) {
		lyrify_edge_mode = LYRIFY_EDGE_LEFT;
	} else if (dist_r <= LYRIFY_EDGE_SNAP_PX) {
		lyrify_edge_mode = LYRIFY_EDGE_RIGHT;
	} else {
		lyrify_edge_mode = LYRIFY_EDGE_CENTER;
	}
}

static void lyrify_snap_to_edge_if_needed(void) {
	if (lyrify_window == NULL || !lyrify_user_placed) return;
	lyrify_detect_edge_mode();
	GdkRectangle geo;
	if (!lyrify_monitor_geo(&geo)) return;
	gint x = 0, y = 0, w = 0, h = 0;
	gtk_window_get_position(GTK_WINDOW(lyrify_window), &x, &y);
	gtk_window_get_size(GTK_WINDOW(lyrify_window), &w, &h);
	if (lyrify_edge_mode == LYRIFY_EDGE_LEFT && x != geo.x) {
		gtk_window_move(GTK_WINDOW(lyrify_window), geo.x, y);
	} else if (lyrify_edge_mode == LYRIFY_EDGE_RIGHT) {
		int want = geo.x + geo.width - w;
		if (x != want) gtk_window_move(GTK_WINDOW(lyrify_window), want, y);
	}
}

static void lyrify_move_anchored(int new_w, int new_h) {
	if (lyrify_window == NULL) return;
	if (new_w < 120) new_w = 120;
	if (new_h < 56) new_h = 56;

	GdkRectangle geo;
	if (!lyrify_monitor_geo(&geo)) {
		gtk_window_resize(GTK_WINDOW(lyrify_window), new_w, new_h);
		return;
	}
	if (new_w > geo.width - 8) new_w = geo.width - 8;

	gint old_x = 0, old_y = 0, old_w = 0, old_h = 0;
	gtk_window_get_position(GTK_WINDOW(lyrify_window), &old_x, &old_y);
	gtk_window_get_size(GTK_WINDOW(lyrify_window), &old_w, &old_h);
	if (old_w < 2) old_w = new_w;
	if (old_h < 2) old_h = new_h;

	if (lyrify_user_placed) {
		lyrify_detect_edge_mode();
	}

	int new_x;
	// Con posición de usuario: anclar por el TOPE (evita creep hacia abajo
	// al cambiar alto por hover/letra). Sin colocar: abajo centrado una vez.
	int new_y = old_y;

	if (!lyrify_user_placed) {
		new_x = geo.x + (geo.width - new_w) / 2;
		new_y = geo.y + geo.height - new_h - 48;
		lyrify_edge_mode = LYRIFY_EDGE_CENTER;
	} else if (lyrify_edge_mode == LYRIFY_EDGE_LEFT) {
		new_x = geo.x;
	} else if (lyrify_edge_mode == LYRIFY_EDGE_RIGHT) {
		new_x = geo.x + geo.width - new_w;
	} else {
		new_x = old_x + (old_w - new_w) / 2;
	}

	if (new_x < geo.x) new_x = geo.x;
	if (new_x + new_w > geo.x + geo.width) new_x = geo.x + geo.width - new_w;
	if (new_y < geo.y) new_y = geo.y;
	if (new_y + new_h > geo.y + geo.height) new_y = geo.y + geo.height - new_h;

	lyrify_resizing = 1;
	gtk_window_resize(GTK_WINDOW(lyrify_window), new_w, new_h);
	gtk_window_move(GTK_WINDOW(lyrify_window), new_x, new_y);
	lyrify_resizing = 0;
}

static void lyrify_compute_auto_size(int *out_w, int *out_h) {
	// Márgenes mínimos; los iconos van en overlay y no suman alto.
	int pad_x = 8;
	int pad_y = 4;
	int chrome_h = 0;
	if (lyrify_chrome != NULL && gtk_widget_get_visible(lyrify_chrome)) {
		chrome_h = 26;
	}

	int lyric_w = 200;
	int lyric_h = lyrify_settings.font_size + 6;
	if (lyrify_lyric != NULL) {
		gtk_label_set_ellipsize(GTK_LABEL(lyrify_lyric), PANGO_ELLIPSIZE_NONE);
		gtk_label_set_max_width_chars(GTK_LABEL(lyrify_lyric), -1);
		gtk_widget_get_preferred_width(lyrify_lyric, NULL, &lyric_w);
		gtk_widget_get_preferred_height_for_width(lyrify_lyric, lyric_w, NULL, &lyric_h);
	}

	// Ancho mínimo para que quepan translate + gear + close encima.
	int gear_min = 72;
	int w = lyric_w + pad_x;
	if (lyrify_settings.multiline) {
		GdkRectangle geo;
		int max_w = 720;
		if (lyrify_monitor_geo(&geo) && geo.width > 200) {
			max_w = (int)(geo.width * 0.72);
			if (max_w < 320) max_w = 320;
			if (max_w > 960) max_w = 960;
		}
		if (w > max_w) {
			w = max_w;
			if (lyrify_lyric != NULL) {
				gtk_widget_get_preferred_height_for_width(lyrify_lyric, w - pad_x, NULL, &lyric_h);
			}
		}
	}
	if (w < gear_min) w = gear_min;
	int h = lyric_h + chrome_h + pad_y;
	if (h < 28) h = 28;
	*out_w = w;
	*out_h = h;
}

static void lyrify_apply_lyric_wrap(void) {
	if (lyrify_lyric == NULL) return;
	if (lyrify_settings.multiline) {
		gtk_label_set_line_wrap(GTK_LABEL(lyrify_lyric), TRUE);
		gtk_label_set_line_wrap_mode(GTK_LABEL(lyrify_lyric), PANGO_WRAP_WORD_CHAR);
	} else {
		gtk_label_set_line_wrap(GTK_LABEL(lyrify_lyric), FALSE);
	}
}

static void lyrify_flatten_newlines(char *s) {
	if (s == NULL) return;
	for (char *p = s; *p; p++) {
		if (*p == '\n' || *p == '\r') *p = ' ';
	}
}

static void lyrify_apply_size(void) {
	if (lyrify_window == NULL) return;
	if (lyrify_settings.size_mode == 1) {
		gtk_widget_set_size_request(lyrify_window,
			lyrify_settings.fixed_w, lyrify_settings.fixed_h);
		lyrify_move_anchored(lyrify_settings.fixed_w, lyrify_settings.fixed_h);
	} else {
		gtk_widget_set_size_request(lyrify_window, -1, -1);
		int w = 720, h = 96;
		lyrify_compute_auto_size(&w, &h);
		lyrify_move_anchored(w, h);
	}
}

static void lyrify_sync_translate_btn(void) {
	if (lyrify_btn_translate == NULL) return;
	GtkStyleContext *ctx = gtk_widget_get_style_context(lyrify_btn_translate);
	int active = lyrify_lyrics_lang != 0;
	if (active) {
		gtk_style_context_add_class(ctx, "lyrify-translate-on");
		gtk_widget_set_tooltip_text(lyrify_btn_translate,
			tr("Desactivar autotraducir (mostrar original)",
			   "Disable auto-translate (show original)"));
	} else {
		gtk_style_context_remove_class(ctx, "lyrify-translate-on");
		gtk_widget_set_tooltip_text(lyrify_btn_translate,
			tr("Activar autotraducir", "Enable auto-translate"));
	}
}

static void lyrify_on_translate_clicked(GtkButton *b, gpointer data) {
	(void)b; (void)data;
	int idx = goLyrifyToggleTranslate();
	if (idx < 0) idx = 0;
	if (idx > 6) idx = 6;
	lyrify_lyrics_lang = idx;
	lyrify_lyrics_lang_saved = idx;
	if (dlg_lyrics_lang != NULL) {
		gtk_combo_box_set_active(GTK_COMBO_BOX(dlg_lyrics_lang), idx);
	}
	lyrify_sync_translate_btn();
}

static void lyrify_update_chrome_visibility(void) {
	// Iconos en overlay: show/hide no mueve la letra ni cambia el tamaño.
	if (lyrify_top != NULL) {
		if (lyrify_pointer_inside) gtk_widget_show(lyrify_top);
		else gtk_widget_hide(lyrify_top);
	}
	int chrome_before = 0;
	if (lyrify_chrome != NULL && gtk_widget_get_visible(lyrify_chrome)) chrome_before = 1;
	if (lyrify_chrome != NULL) {
		int show = 0;
		if (lyrify_settings.show_title == 2) show = 1;
		else if (lyrify_settings.show_title == 1 && lyrify_pointer_inside) show = 1;
		if (show) gtk_widget_show(lyrify_chrome);
		else gtk_widget_hide(lyrify_chrome);
	}
	int chrome_after = 0;
	if (lyrify_chrome != NULL && gtk_widget_get_visible(lyrify_chrome)) chrome_after = 1;
	// Solo redimensionar si cambió el chrome (título/controles), no por los iconos.
	if (chrome_before != chrome_after) {
		lyrify_apply_size();
	}
}

static gboolean lyrify_on_draw(GtkWidget *widget, cairo_t *cr, gpointer data) {
	(void)widget; (void)data;
	cairo_set_source_rgba(cr,
		lyrify_settings.bg_r, lyrify_settings.bg_g, lyrify_settings.bg_b, lyrify_settings.bg_a);
	cairo_set_operator(cr, CAIRO_OPERATOR_SOURCE);
	cairo_paint(cr);
	return FALSE;
}

static gboolean lyrify_persist_position_cb(gpointer data) {
	(void)data;
	lyrify_pos_save_timer = 0;
	if (lyrify_window == NULL || !lyrify_user_placed) return FALSE;
	gint x = 0, y = 0;
	gtk_window_get_position(GTK_WINDOW(lyrify_window), &x, &y);
	lyrify_saved_x = x;
	lyrify_saved_y = y;
	lyrify_have_saved_pos = 1;
	goLyrifySavePosition(x, y, 1);
	return FALSE;
}

static void lyrify_schedule_persist_position(void) {
	if (lyrify_pos_save_timer != 0) {
		g_source_remove(lyrify_pos_save_timer);
	}
	lyrify_pos_save_timer = g_timeout_add(350, lyrify_persist_position_cb, NULL);
}

static void lyrify_place_initial(GtkWindow *win) {
	gint w = 0, h = 0;
	gtk_window_get_size(win, &w, &h);
	if (w < 2 || h < 2) {
		if (lyrify_settings.size_mode == 1) {
			w = lyrify_settings.fixed_w;
			h = lyrify_settings.fixed_h;
		} else {
			lyrify_compute_auto_size(&w, &h);
		}
	}
	if (lyrify_have_saved_pos && lyrify_user_placed) {
		lyrify_edge_mode = LYRIFY_EDGE_CENTER;
		lyrify_resizing = 1;
		gtk_window_resize(win, w, h);
		gtk_window_move(win, lyrify_saved_x, lyrify_saved_y);
		lyrify_resizing = 0;
		lyrify_snap_to_edge_if_needed();
		return;
	}
	lyrify_user_placed = 0;
	lyrify_edge_mode = LYRIFY_EDGE_CENTER;
	lyrify_move_anchored(w, h);
}

static gboolean lyrify_on_configure(GtkWidget *widget, GdkEventConfigure *event, gpointer data) {
	(void)widget; (void)data;
	if (lyrify_resizing) return FALSE;
	if (lyrify_user_placed) {
		lyrify_snap_to_edge_if_needed();
		if (event != NULL) {
			lyrify_saved_x = event->x;
			lyrify_saved_y = event->y;
		}
		lyrify_schedule_persist_position();
	}
	return FALSE;
}

void lyrify_overlay_set_position(int x, int y, int user_placed) {
	lyrify_saved_x = x;
	lyrify_saved_y = y;
	lyrify_user_placed = user_placed ? 1 : 0;
	lyrify_have_saved_pos = user_placed ? 1 : 0;
}

static gboolean lyrify_on_enter(GtkWidget *widget, GdkEventCrossing *event, gpointer data) {
	(void)widget; (void)event; (void)data;
	lyrify_pointer_inside = 1;
	lyrify_update_chrome_visibility();
	return FALSE;
}

static gboolean lyrify_on_leave(GtkWidget *widget, GdkEventCrossing *event, gpointer data) {
	(void)widget; (void)data;
	if (event != NULL && event->detail == GDK_NOTIFY_INFERIOR) return FALSE;
	lyrify_pointer_inside = 0;
	lyrify_update_chrome_visibility();
	return FALSE;
}

static gboolean lyrify_on_button_press(GtkWidget *widget, GdkEventButton *event, gpointer data) {
	(void)data;
	if (event->button == 1 && event->type == GDK_BUTTON_PRESS) {
		GtkWidget *target = gtk_get_event_widget((GdkEvent*)event);
		if (GTK_IS_BUTTON(target) || gtk_widget_get_ancestor(target, GTK_TYPE_BUTTON) != NULL) {
			return FALSE;
		}
		lyrify_user_placed = 1;
		gtk_window_begin_move_drag(GTK_WINDOW(widget), (gint)event->button,
			(gint)event->x_root, (gint)event->y_root, event->time);
		return TRUE;
	}
	return FALSE;
}

static void lyrify_on_prev(GtkButton *b, gpointer data) { (void)b; (void)data; goLyrifyControl(0); }
static void lyrify_on_play(GtkButton *b, gpointer data) { (void)b; (void)data; goLyrifyControl(1); }
static void lyrify_on_next(GtkButton *b, gpointer data) { (void)b; (void)data; goLyrifyControl(2); }

static GtkWidget* lyrify_make_btn(const char *label, const char *cls, GCallback cb) {
	GtkWidget *btn = gtk_button_new_with_label(label);
	gtk_style_context_add_class(gtk_widget_get_style_context(btn), cls);
	gtk_widget_set_focus_on_click(btn, FALSE);
	g_signal_connect(btn, "clicked", cb, NULL);
	return btn;
}

static void lyrify_settings_to_ui(void);
static void lyrify_open_settings(GtkButton *b, gpointer data);
static void lyrify_read_dialog_into_settings(void);
static gboolean lyrify_settings_try_close(void);

static void lyrify_mark_settings_dirty(void) { lyrify_settings_dirty = 1; }

static void lyrify_commit_settings_saved(void) {
	lyrify_settings_saved = lyrify_settings;
	lyrify_tray_mode_saved = lyrify_tray_mode;
	lyrify_lyrics_lang_saved = lyrify_lyrics_lang;
	lyrify_lyrics_offset_saved = lyrify_lyrics_offset_ms;
	lyrify_ui_pref_saved = lyrify_ui_pref;
	lyrify_ui_lang_saved = lyrify_ui_lang;
	lyrify_click_through_saved = lyrify_click_through;
	lyrify_settings_dirty = 0;
}

static void lyrify_persist_settings(void) {
	goLyrifySaveSettings(
		lyrify_settings.font_size,
		lyrify_settings.lyric_color,
		lyrify_settings.bg_color,
		lyrify_settings.fg_a,
		lyrify_settings.bg_a,
		lyrify_settings.link_opacity,
		lyrify_settings.show_title,
		lyrify_settings.size_mode,
		lyrify_settings.fixed_w,
		lyrify_settings.fixed_h,
		lyrify_tray_mode,
		lyrify_lyrics_lang,
		lyrify_lyrics_offset_ms,
		lyrify_ui_pref,
		lyrify_settings.multiline,
		lyrify_click_through
	);
	lyrify_commit_settings_saved();
	lyrify_sync_translate_btn();
}

static void lyrify_apply_visual(void) {
	lyrify_apply_css();
	lyrify_apply_lyric_wrap();
	lyrify_update_chrome_visibility();
	if (lyrify_settings.size_mode == 0) {
		lyrify_apply_size();
	}
	if (lyrify_window != NULL) {
		gtk_widget_queue_draw(lyrify_window);
	}
}

static void lyrify_preview_from_dialog(void) {
	lyrify_read_dialog_into_settings();
	lyrify_apply_visual();
	lyrify_mark_settings_dirty();
}

static void lyrify_read_dialog_into_settings(void) {
	if (dlg_font == NULL) return;
	lyrify_settings.font_size = (int)gtk_spin_button_get_value(GTK_SPIN_BUTTON(dlg_font));
	lyrify_settings.fg_a = clamp01(gtk_range_get_value(GTK_RANGE(dlg_lyric_op)) / 100.0);
	lyrify_settings.bg_a = clamp01(gtk_range_get_value(GTK_RANGE(dlg_bg_op)) / 100.0);
	lyrify_settings.link_opacity = gtk_toggle_button_get_active(GTK_TOGGLE_BUTTON(dlg_link)) ? 1 : 0;
	lyrify_settings.show_title = gtk_combo_box_get_active(GTK_COMBO_BOX(dlg_show));
	lyrify_settings.size_mode = gtk_combo_box_get_active(GTK_COMBO_BOX(dlg_size));
	lyrify_settings.fixed_w = (int)gtk_spin_button_get_value(GTK_SPIN_BUTTON(dlg_fixed_w));
	lyrify_settings.fixed_h = (int)gtk_spin_button_get_value(GTK_SPIN_BUTTON(dlg_fixed_h));
	if (dlg_multiline != NULL) {
		lyrify_settings.multiline = gtk_toggle_button_get_active(GTK_TOGGLE_BUTTON(dlg_multiline)) ? 1 : 0;
	}
	if (dlg_click_through != NULL) {
		lyrify_click_through = gtk_toggle_button_get_active(GTK_TOGGLE_BUTTON(dlg_click_through)) ? 1 : 0;
	}
	lyrify_tray_mode = gtk_combo_box_get_active(GTK_COMBO_BOX(dlg_tray));
	if (lyrify_tray_mode < 0) lyrify_tray_mode = 0;
	lyrify_lyrics_lang = gtk_combo_box_get_active(GTK_COMBO_BOX(dlg_lyrics_lang));
	if (lyrify_lyrics_lang < 0) lyrify_lyrics_lang = 0;
	if (dlg_lyrics_offset != NULL) {
		lyrify_lyrics_offset_ms = (int)gtk_spin_button_get_value(GTK_SPIN_BUTTON(dlg_lyrics_offset));
	}
	if (dlg_ui_lang != NULL) {
		lyrify_ui_pref = gtk_combo_box_get_active(GTK_COMBO_BOX(dlg_ui_lang));
		if (lyrify_ui_pref < 0 || lyrify_ui_pref > 2) lyrify_ui_pref = 0;
		lyrify_resolve_ui_lang();
	}

	const char *lc = gtk_entry_get_text(GTK_ENTRY(dlg_lyric_color));
	const char *bc = gtk_entry_get_text(GTK_ENTRY(dlg_bg_color));
	double r, g, b;
	if (parse_hex_color(lc, &r, &g, &b)) {
		lyrify_settings.fg_r = r; lyrify_settings.fg_g = g; lyrify_settings.fg_b = b;
		strncpy(lyrify_settings.lyric_color, lc, sizeof(lyrify_settings.lyric_color) - 1);
		lyrify_settings.lyric_color[sizeof(lyrify_settings.lyric_color) - 1] = 0;
	}
	if (parse_hex_color(bc, &r, &g, &b)) {
		lyrify_settings.bg_r = r; lyrify_settings.bg_g = g; lyrify_settings.bg_b = b;
		strncpy(lyrify_settings.bg_color, bc, sizeof(lyrify_settings.bg_color) - 1);
		lyrify_settings.bg_color[sizeof(lyrify_settings.bg_color) - 1] = 0;
	}
}

static void lyrify_on_settings_apply(GtkButton *b, gpointer data) {
	(void)b; (void)data;
	lyrify_read_dialog_into_settings();
	lyrify_tray_set_wanted(lyrify_tray_mode == 2 ? 0 : 1);
	lyrify_setup_tray(); // por si se activó con posterioridad al arranque
	lyrify_apply_visual();
	lyrify_apply_click_through();
	lyrify_persist_settings();
}

static void lyrify_settings_hide(void) {
	if (lyrify_settings_dialog != NULL) {
		gtk_widget_hide(lyrify_settings_dialog);
	}
	lyrify_force_pip();
}

static void lyrify_settings_discard(void) {
	lyrify_settings = lyrify_settings_saved;
	lyrify_tray_mode = lyrify_tray_mode_saved;
	lyrify_lyrics_lang = lyrify_lyrics_lang_saved;
	lyrify_lyrics_offset_ms = lyrify_lyrics_offset_saved;
	lyrify_ui_pref = lyrify_ui_pref_saved;
	lyrify_ui_lang = lyrify_ui_lang_saved;
	lyrify_click_through = lyrify_click_through_saved;
	lyrify_settings_dirty = 0;
	lyrify_tray_set_wanted(lyrify_tray_mode == 2 ? 0 : 1);
	lyrify_apply_visual();
	lyrify_apply_click_through();
	lyrify_settings_to_ui();
}

static gboolean lyrify_settings_try_close(void) {
	if (!lyrify_settings_dirty) {
		lyrify_settings_hide();
		return TRUE;
	}
	GtkWidget *md = gtk_message_dialog_new(
		GTK_WINDOW(lyrify_settings_dialog),
		GTK_DIALOG_MODAL,
		GTK_MESSAGE_WARNING,
		GTK_BUTTONS_NONE,
		"Hay cambios sin guardar.");
	gtk_message_dialog_format_secondary_text(
		GTK_MESSAGE_DIALOG(md),
		"Si cerrás ahora se descartan. Podés guardar o seguir editando.");
	gtk_dialog_add_buttons(
		GTK_DIALOG(md),
		"Seguir editando", GTK_RESPONSE_CANCEL,
		"Descartar", GTK_RESPONSE_REJECT,
		"Guardar y cerrar", GTK_RESPONSE_ACCEPT,
		NULL);
	gtk_window_set_keep_above(GTK_WINDOW(md), TRUE);
	int resp = gtk_dialog_run(GTK_DIALOG(md));
	gtk_widget_destroy(md);
	if (resp == GTK_RESPONSE_ACCEPT) {
		lyrify_on_settings_apply(NULL, NULL);
		lyrify_settings_hide();
		return TRUE;
	}
	if (resp == GTK_RESPONSE_REJECT) {
		lyrify_settings_discard();
		lyrify_settings_hide();
		return TRUE;
	}
	return FALSE;
}

static void lyrify_on_settings_close(GtkButton *b, gpointer data) {
	(void)b; (void)data;
	lyrify_settings_try_close();
}

static gboolean lyrify_on_settings_delete(GtkWidget *widget, GdkEvent *event, gpointer data) {
	(void)widget; (void)event; (void)data;
	lyrify_settings_try_close();
	return TRUE; // siempre interceptamos; hide lo hace try_close
}

static void set_scale_value_quiet(GtkWidget *scale, gulong handler, double value) {
	if (scale == NULL) return;
	if (handler != 0) g_signal_handler_block(scale, handler);
	gtk_range_set_value(GTK_RANGE(scale), value);
	if (handler != 0) g_signal_handler_unblock(scale, handler);
}

static void lyrify_on_link_toggled(GtkToggleButton *btn, gpointer data) {
	(void)data;
	int linked = gtk_toggle_button_get_active(btn) ? 1 : 0;
	lyrify_settings.link_opacity = linked;
	if (linked) {
		link_anchor_lyric = clamp01(gtk_range_get_value(GTK_RANGE(dlg_lyric_op)) / 100.0);
		link_anchor_bg = clamp01(gtk_range_get_value(GTK_RANGE(dlg_bg_op)) / 100.0);
		link_master = 0.0;
		if (dlg_both_op != NULL) {
			gtk_widget_set_sensitive(dlg_both_op, TRUE);
			gtk_range_set_value(GTK_RANGE(dlg_both_op), 0.0);
		}
	} else if (dlg_both_op != NULL) {
		gtk_widget_set_sensitive(dlg_both_op, FALSE);
	}
	lyrify_mark_settings_dirty();
}

static void lyrify_on_lyric_op_changed(GtkRange *range, gpointer data) {
	(void)data;
	double v = clamp01(gtk_range_get_value(range) / 100.0);
	if (lyrify_settings.link_opacity) {
		double d = v - lyrify_settings.fg_a;
		lyrify_settings.fg_a = v;
		lyrify_settings.bg_a = clamp01(lyrify_settings.bg_a + d);
		set_scale_value_quiet(dlg_bg_op, dlg_bg_op_handler, lyrify_settings.bg_a * 100.0);
	} else {
		lyrify_settings.fg_a = v;
	}
	lyrify_apply_visual();
	lyrify_mark_settings_dirty();
}

static void lyrify_on_bg_op_changed(GtkRange *range, gpointer data) {
	(void)data;
	double v = clamp01(gtk_range_get_value(range) / 100.0);
	if (lyrify_settings.link_opacity) {
		double d = v - lyrify_settings.bg_a;
		lyrify_settings.bg_a = v;
		lyrify_settings.fg_a = clamp01(lyrify_settings.fg_a + d);
		set_scale_value_quiet(dlg_lyric_op, dlg_lyric_op_handler, lyrify_settings.fg_a * 100.0);
	} else {
		lyrify_settings.bg_a = v;
	}
	lyrify_apply_visual();
	lyrify_mark_settings_dirty();
}

static void lyrify_on_both_op_changed(GtkRange *range, gpointer data) {
	(void)data;
	if (!lyrify_settings.link_opacity) return;
	double master = gtk_range_get_value(range); // -50..50 percent points
	double d = (master - link_master) / 100.0;
	link_master = master;
	lyrify_settings.fg_a = clamp01(lyrify_settings.fg_a + d);
	lyrify_settings.bg_a = clamp01(lyrify_settings.bg_a + d);
	set_scale_value_quiet(dlg_lyric_op, dlg_lyric_op_handler, lyrify_settings.fg_a * 100.0);
	set_scale_value_quiet(dlg_bg_op, dlg_bg_op_handler, lyrify_settings.bg_a * 100.0);
	lyrify_apply_visual();
	lyrify_mark_settings_dirty();
}

static void lyrify_on_settings_widget_changed(GtkWidget *w, gpointer data) {
	(void)w; (void)data;
	lyrify_mark_settings_dirty();
}

// Tamaño de letra: preview en vivo (CSS + auto-size) al girar el spin.
static void lyrify_on_font_changed(GtkWidget *w, gpointer data) {
	(void)w; (void)data;
	if (dlg_font == NULL) return;
	int v = (int)gtk_spin_button_get_value(GTK_SPIN_BUTTON(dlg_font));
	if (v < 14) v = 14;
	if (v > 72) v = 72;
	if (v == lyrify_settings.font_size) return;
	lyrify_settings.font_size = v;
	lyrify_mark_settings_dirty();
	lyrify_apply_css();
	if (lyrify_settings.size_mode == 0) {
		lyrify_apply_size();
	}
	if (lyrify_window != NULL) {
		gtk_widget_queue_draw(lyrify_window);
	}
}

static GtkWidget* add_labeled_row(GtkWidget *grid, int row, const char *label, GtkWidget *child) {
	GtkWidget *l = gtk_label_new(label);
	gtk_widget_set_halign(l, GTK_ALIGN_START);
	gtk_grid_attach(GTK_GRID(grid), l, 0, row, 1, 1);
	gtk_grid_attach(GTK_GRID(grid), child, 1, row, 1, 1);
	gtk_widget_set_hexpand(child, TRUE);
	return child;
}

static void lyrify_hex_to_rgba(const char *hex, GdkRGBA *out) {
	double r = 1, g = 1, b = 1;
	if (hex != NULL) parse_hex_color(hex, &r, &g, &b);
	out->red = r;
	out->green = g;
	out->blue = b;
	out->alpha = 1.0;
}

typedef struct {
	GtkWidget *swatch;
	GtkWidget *entry;
	const char *title;
	const char *default_hex;
	int target; // 0 = letra, 1 = fondo
	gulong changed_handler;
} LyrifyColorRow;

static void lyrify_sync_color_widgets(LyrifyColorRow *row, const char *hex) {
	if (row == NULL || row->entry == NULL || hex == NULL) return;
	// Evitar que "changed" reescriba lyrify_settings (p. ej. al poblar el diálogo).
	if (row->changed_handler != 0) {
		g_signal_handler_block(row->entry, row->changed_handler);
	}
	gtk_entry_set_text(GTK_ENTRY(row->entry), hex);
	if (row->changed_handler != 0) {
		g_signal_handler_unblock(row->entry, row->changed_handler);
	}
	if (row->swatch != NULL) gtk_widget_queue_draw(row->swatch);
}

static void lyrify_preview_color_hex(LyrifyColorRow *row, const char *hex) {
	if (row == NULL || hex == NULL || row->entry == NULL) return;
	double r, g, b;
	if (!parse_hex_color(hex, &r, &g, &b)) return;
	char norm[16];
	color_to_hex(r, g, b, norm, sizeof(norm));
	const char *cur = gtk_entry_get_text(GTK_ENTRY(row->entry));
	if (cur == NULL || g_ascii_strcasecmp(cur, norm) != 0) {
		lyrify_sync_color_widgets(row, norm);
	} else if (row->swatch != NULL) {
		gtk_widget_queue_draw(row->swatch);
	}
	if (row->target == 0) {
		lyrify_settings.fg_r = r;
		lyrify_settings.fg_g = g;
		lyrify_settings.fg_b = b;
		strncpy(lyrify_settings.lyric_color, norm, sizeof(lyrify_settings.lyric_color) - 1);
		lyrify_settings.lyric_color[sizeof(lyrify_settings.lyric_color) - 1] = 0;
	} else {
		lyrify_settings.bg_r = r;
		lyrify_settings.bg_g = g;
		lyrify_settings.bg_b = b;
		strncpy(lyrify_settings.bg_color, norm, sizeof(lyrify_settings.bg_color) - 1);
		lyrify_settings.bg_color[sizeof(lyrify_settings.bg_color) - 1] = 0;
	}
	lyrify_apply_visual();
	lyrify_mark_settings_dirty();
}

static gboolean lyrify_swatch_draw(GtkWidget *widget, cairo_t *cr, gpointer data) {
	LyrifyColorRow *row = data;
	GtkAllocation alloc;
	gtk_widget_get_allocation(widget, &alloc);
	GdkRGBA rgba;
	const char *hex = (row != NULL && row->entry != NULL)
		? gtk_entry_get_text(GTK_ENTRY(row->entry))
		: LYRIFY_DEFAULT_LYRIC_COLOR;
	lyrify_hex_to_rgba(hex, &rgba);
	cairo_rectangle(cr, 0, 0, alloc.width, alloc.height);
	cairo_set_source_rgb(cr, rgba.red, rgba.green, rgba.blue);
	cairo_fill(cr);
	cairo_set_source_rgba(cr, 1, 1, 1, 0.35);
	cairo_set_line_width(cr, 1.0);
	cairo_rectangle(cr, 0.5, 0.5, alloc.width - 1.0, alloc.height - 1.0);
	cairo_stroke(cr);
	return FALSE;
}

static void lyrify_on_color_chooser_notify(GObject *obj, GParamSpec *pspec, gpointer data) {
	(void)pspec;
	LyrifyColorRow *row = data;
	if (row == NULL) return;
	GdkRGBA rgba;
	gtk_color_chooser_get_rgba(GTK_COLOR_CHOOSER(obj), &rgba);
	char hex[16];
	color_to_hex(rgba.red, rgba.green, rgba.blue, hex, sizeof(hex));
	lyrify_preview_color_hex(row, hex);
}

static int lyrify_run_color_editor(LyrifyColorRow *row, GdkRGBA *inout) {
	if (row == NULL || inout == NULL) return 0;
	char backup[16];
	strncpy(backup, gtk_entry_get_text(GTK_ENTRY(row->entry)), sizeof(backup) - 1);
	backup[sizeof(backup) - 1] = 0;

	GtkWindow *parent = lyrify_settings_dialog != NULL
		? GTK_WINDOW(lyrify_settings_dialog)
		: GTK_WINDOW(lyrify_window);
	GtkWidget *dialog = gtk_color_chooser_dialog_new(row->title, parent);
	g_object_set(dialog, "show-editor", TRUE, NULL);
	gtk_color_chooser_set_use_alpha(GTK_COLOR_CHOOSER(dialog), FALSE);
	gtk_color_chooser_set_rgba(GTK_COLOR_CHOOSER(dialog), inout);
	gtk_window_set_modal(GTK_WINDOW(dialog), TRUE);
	gtk_window_set_keep_above(GTK_WINDOW(dialog), TRUE);
	g_signal_connect(dialog, "notify::rgba", G_CALLBACK(lyrify_on_color_chooser_notify), row);

	int resp = gtk_dialog_run(GTK_DIALOG(dialog));
	if (resp == GTK_RESPONSE_OK) {
		gtk_color_chooser_get_rgba(GTK_COLOR_CHOOSER(dialog), inout);
		char hex[16];
		color_to_hex(inout->red, inout->green, inout->blue, hex, sizeof(hex));
		lyrify_preview_color_hex(row, hex);
	} else {
		// Cancelar: volver al color previo al abrir el picker.
		lyrify_preview_color_hex(row, backup);
	}
	gtk_widget_destroy(dialog);
	return resp == GTK_RESPONSE_OK;
}

static void lyrify_on_color_pick_clicked(GtkButton *b, gpointer data) {
	(void)b;
	LyrifyColorRow *row = data;
	if (row == NULL || row->entry == NULL) return;
	GdkRGBA rgba;
	lyrify_hex_to_rgba(gtk_entry_get_text(GTK_ENTRY(row->entry)), &rgba);
	lyrify_run_color_editor(row, &rgba);
}

static gboolean lyrify_on_swatch_press(GtkWidget *widget, GdkEventButton *event, gpointer data) {
	(void)widget;
	if (event == NULL || event->button != 1) return FALSE;
	lyrify_on_color_pick_clicked(NULL, data);
	return TRUE;
}

static void lyrify_on_color_entry_apply(GtkEntry *entry, gpointer data) {
	LyrifyColorRow *row = data;
	if (row == NULL) return;
	lyrify_preview_color_hex(row, gtk_entry_get_text(entry));
}

static void lyrify_on_color_entry_changed(GtkEditable *editable, gpointer data) {
	LyrifyColorRow *row = data;
	if (row == NULL) return;
	const char *text = gtk_entry_get_text(GTK_ENTRY(editable));
	double r, g, b;
	if (!parse_hex_color(text, &r, &g, &b)) return;
	if (row->swatch != NULL) gtk_widget_queue_draw(row->swatch);
	lyrify_preview_color_hex(row, text);
}

static gboolean lyrify_on_color_entry_focus_out(GtkWidget *widget, GdkEvent *event, gpointer data) {
	(void)event;
	lyrify_on_color_entry_apply(GTK_ENTRY(widget), data);
	return FALSE;
}

static void lyrify_on_color_reset(GtkButton *b, gpointer data) {
	(void)b;
	LyrifyColorRow *row = data;
	if (row == NULL || row->default_hex == NULL) return;
	lyrify_preview_color_hex(row, row->default_hex);
}

static GtkWidget* lyrify_make_color_row(
	GtkWidget *grid,
	int row,
	const char *label,
	const char *picker_title,
	const char *default_hex,
	int target,
	GtkWidget **out_entry,
	GtkWidget **out_swatch
) {
	GtkWidget *box = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);

	*out_swatch = gtk_drawing_area_new();
	gtk_widget_set_size_request(*out_swatch, 36, 28);
	gtk_widget_set_tooltip_text(*out_swatch, "Click para abrir rueda y deslizadores");
	gtk_widget_add_events(*out_swatch, GDK_BUTTON_PRESS_MASK);

	*out_entry = gtk_entry_new();
	gtk_entry_set_width_chars(GTK_ENTRY(*out_entry), 9);
	gtk_entry_set_max_length(GTK_ENTRY(*out_entry), 7);
	gtk_entry_set_placeholder_text(GTK_ENTRY(*out_entry), default_hex);
	gtk_widget_set_tooltip_text(*out_entry, "Color en hexadecimal (#RRGGBB)");

	GtkWidget *pick = gtk_button_new_with_label("Elegir");
	gtk_widget_set_tooltip_text(pick, "Abrir rueda de colores y deslizadores");
	gtk_style_context_add_class(gtk_widget_get_style_context(pick), "lyrify-dialog-close");

	GtkWidget *reset = gtk_button_new_with_label("Default");
	gtk_widget_set_tooltip_text(reset, "Restablecer al color por defecto");
	gtk_style_context_add_class(gtk_widget_get_style_context(reset), "lyrify-dialog-close");

	gtk_box_pack_start(GTK_BOX(box), *out_swatch, FALSE, FALSE, 0);
	gtk_box_pack_start(GTK_BOX(box), *out_entry, TRUE, TRUE, 0);
	gtk_box_pack_start(GTK_BOX(box), pick, FALSE, FALSE, 0);
	gtk_box_pack_start(GTK_BOX(box), reset, FALSE, FALSE, 0);
	add_labeled_row(grid, row, label, box);

	LyrifyColorRow *meta = g_new0(LyrifyColorRow, 1);
	meta->swatch = *out_swatch;
	meta->entry = *out_entry;
	meta->title = picker_title;
	meta->default_hex = default_hex;
	meta->target = target;
	g_object_set_data_full(G_OBJECT(box), "lyrify-color-row", meta, g_free);

	g_signal_connect(*out_swatch, "draw", G_CALLBACK(lyrify_swatch_draw), meta);
	g_signal_connect(*out_swatch, "button-press-event", G_CALLBACK(lyrify_on_swatch_press), meta);
	g_signal_connect(pick, "clicked", G_CALLBACK(lyrify_on_color_pick_clicked), meta);
	g_signal_connect(*out_entry, "activate", G_CALLBACK(lyrify_on_color_entry_apply), meta);
	meta->changed_handler = g_signal_connect(
		*out_entry, "changed", G_CALLBACK(lyrify_on_color_entry_changed), meta);
	g_signal_connect(*out_entry, "focus-out-event", G_CALLBACK(lyrify_on_color_entry_focus_out), meta);
	g_signal_connect(reset, "clicked", G_CALLBACK(lyrify_on_color_reset), meta);

	// No poner el default en el entry acá: el signal "changed" pisaba los colores
	// ya cargados desde config. settings_to_ui completa el valor real.
	return box;
}

static void lyrify_on_report_bug(GtkButton *b, gpointer data) {
	(void)b; (void)data;
	goLyrifyReportBug();
}

static void lyrify_on_launch_window(GtkButton *b, gpointer data) {
	(void)b; (void)data;
	goLyrifyLaunchWindow();
}

static void lyrify_clear_settings_dialog_refs(void) {
	lyrify_settings_dialog = NULL;
	dlg_font = NULL;
	dlg_lyric_op = NULL;
	dlg_bg_op = NULL;
	dlg_both_op = NULL;
	dlg_link = NULL;
	dlg_show = NULL;
	dlg_size = NULL;
	dlg_tray = NULL;
	dlg_lyrics_lang = NULL;
	dlg_lyrics_offset = NULL;
	dlg_multiline = NULL;
	dlg_click_through = NULL;
	dlg_ui_lang = NULL;
	dlg_deps_label = NULL;
	dlg_fixed_w = NULL;
	dlg_fixed_h = NULL;
	dlg_lyric_color = NULL;
	dlg_bg_color = NULL;
	dlg_lyric_swatch = NULL;
	dlg_bg_swatch = NULL;
	dlg_lyric_op_handler = 0;
	dlg_bg_op_handler = 0;
}

static void lyrify_on_reset_prefs(GtkButton *b, gpointer data) {
	(void)b; (void)data;
	GtkWidget *md = gtk_message_dialog_new(
		GTK_WINDOW(lyrify_settings_dialog),
		GTK_DIALOG_MODAL,
		GTK_MESSAGE_WARNING,
		GTK_BUTTONS_NONE,
		"%s",
		tr("¿Restablecer todas las preferencias?", "Reset all preferences?"));
	gtk_message_dialog_format_secondary_text(
		GTK_MESSAGE_DIALOG(md),
		"%s",
		tr("Se volverá a los valores por defecto (idioma de interfaz según el sistema). Esta acción guarda de inmediato.",
		   "This restores defaults (UI language from the OS) and saves immediately."));
	gtk_dialog_add_buttons(
		GTK_DIALOG(md),
		tr("Cancelar", "Cancel"), GTK_RESPONSE_CANCEL,
		tr("Restablecer", "Reset"), GTK_RESPONSE_ACCEPT,
		NULL);
	gtk_window_set_keep_above(GTK_WINDOW(md), TRUE);
	int resp = gtk_dialog_run(GTK_DIALOG(md));
	gtk_widget_destroy(md);
	if (resp != GTK_RESPONSE_ACCEPT) return;
	if (!goLyrifyResetPreferences()) {
		return;
	}
	lyrify_apply_visual();
	if (lyrify_settings_dialog != NULL) {
		gtk_widget_destroy(lyrify_settings_dialog);
		lyrify_clear_settings_dialog_refs();
	}
}

static void lyrify_build_settings_dialog(void) {
	if (lyrify_settings_dialog != NULL) return;

	lyrify_settings_dialog = gtk_window_new(GTK_WINDOW_TOPLEVEL);
	gtk_window_set_title(GTK_WINDOW(lyrify_settings_dialog), tr("Lyrify - Configuración", "Lyrify - Settings"));
	gtk_window_set_transient_for(GTK_WINDOW(lyrify_settings_dialog), GTK_WINDOW(lyrify_window));
	gtk_window_set_default_size(GTK_WINDOW(lyrify_settings_dialog), 460, 520);
	gtk_container_set_border_width(GTK_CONTAINER(lyrify_settings_dialog), 14);
	g_signal_connect(lyrify_settings_dialog, "delete-event", G_CALLBACK(lyrify_on_settings_delete), NULL);

	GtkWidget *vbox = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
	gtk_container_add(GTK_CONTAINER(lyrify_settings_dialog), vbox);

	GtkWidget *notebook = gtk_notebook_new();
	gtk_box_pack_start(GTK_BOX(vbox), notebook, TRUE, TRUE, 0);

	GtkWidget *grid_app = lyrify_new_settings_grid();
	gtk_notebook_append_page(GTK_NOTEBOOK(notebook), grid_app,
		gtk_label_new(tr("Apariencia", "Appearance")));

	dlg_font = gtk_spin_button_new_with_range(14, 72, 1);
	add_labeled_row(grid_app, 0, tr("Tamaño de letra", "Font size"), dlg_font);
	lyrify_make_color_row(
		grid_app, 1, tr("Color de letra", "Lyric color"), tr("Color de letra", "Lyric color"),
		LYRIFY_DEFAULT_LYRIC_COLOR, 0, &dlg_lyric_color, &dlg_lyric_swatch);
	lyrify_make_color_row(
		grid_app, 2, tr("Color de fondo", "Background color"), tr("Color de fondo", "Background"),
		LYRIFY_DEFAULT_BG_COLOR, 1, &dlg_bg_color, &dlg_bg_swatch);
	dlg_lyric_op = gtk_scale_new_with_range(GTK_ORIENTATION_HORIZONTAL, 0, 100, 1);
	gtk_scale_set_draw_value(GTK_SCALE(dlg_lyric_op), TRUE);
	add_labeled_row(grid_app, 3, tr("Opacidad letra %", "Lyric opacity %"), dlg_lyric_op);
	dlg_bg_op = gtk_scale_new_with_range(GTK_ORIENTATION_HORIZONTAL, 0, 100, 1);
	gtk_scale_set_draw_value(GTK_SCALE(dlg_bg_op), TRUE);
	add_labeled_row(grid_app, 4, tr("Opacidad fondo %", "Background opacity %"), dlg_bg_op);
	dlg_link = gtk_check_button_new_with_label(tr("Vincular opacidades", "Link opacities"));
	gtk_grid_attach(GTK_GRID(grid_app), dlg_link, 0, 5, 2, 1);
	dlg_both_op = gtk_scale_new_with_range(GTK_ORIENTATION_HORIZONTAL, -50, 50, 1);
	gtk_scale_set_draw_value(GTK_SCALE(dlg_both_op), TRUE);
	gtk_range_set_value(GTK_RANGE(dlg_both_op), 0);
	add_labeled_row(grid_app, 6, "Ambas (±)", dlg_both_op);

	GtkWidget *grid_beh = lyrify_new_settings_grid();
	gtk_notebook_append_page(GTK_NOTEBOOK(notebook), grid_beh,
		gtk_label_new(tr("Posición", "Position")));
	dlg_show = gtk_combo_box_text_new();
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_show), tr("Nunca (solo letra)", "Never (lyrics only)"));
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_show), tr("Al pasar el mouse", "On hover"));
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_show), tr("Siempre", "Always"));
	add_labeled_row(grid_beh, 0, tr("Mostrar título", "Show title"), dlg_show);
	dlg_size = gtk_combo_box_text_new();
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_size), tr("Auto (según letra)", "Auto (fit lyrics)"));
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_size), tr("Fijo", "Fixed"));
	add_labeled_row(grid_beh, 1, tr("Tamaño del recuadro", "Overlay size"), dlg_size);
	dlg_fixed_w = gtk_spin_button_new_with_range(120, 1600, 5);
	add_labeled_row(grid_beh, 2, tr("Ancho fijo", "Fixed width"), dlg_fixed_w);
	dlg_fixed_h = gtk_spin_button_new_with_range(36, 600, 2);
	add_labeled_row(grid_beh, 3, tr("Alto fijo", "Fixed height"), dlg_fixed_h);
	dlg_tray = gtk_combo_box_text_new();
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_tray), tr("Auto (recomendado)", "Auto (recommended)"));
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_tray), tr("Activado", "Enabled"));
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_tray), tr("Desactivado", "Disabled"));
	add_labeled_row(grid_beh, 4, tr("Icono en bandeja", "Tray icon"), dlg_tray);

	GtkWidget *grid_lyr = lyrify_new_settings_grid();
	gtk_notebook_append_page(GTK_NOTEBOOK(notebook), grid_lyr,
		gtk_label_new(tr("Letras", "Lyrics")));
	dlg_lyrics_lang = gtk_combo_box_text_new();
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_lyrics_lang), "Original");
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_lyrics_lang), "Español");
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_lyrics_lang), "English");
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_lyrics_lang), "中文");
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_lyrics_lang), "Italiano");
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_lyrics_lang), "Français");
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_lyrics_lang), "Deutsch");
	add_labeled_row(grid_lyr, 0, tr("Idioma de letra", "Lyrics language"), dlg_lyrics_lang);
	dlg_lyrics_offset = gtk_spin_button_new_with_range(-10000, 10000, 50);
	gtk_spin_button_set_value(GTK_SPIN_BUTTON(dlg_lyrics_offset), lyrify_lyrics_offset_ms);
	add_labeled_row(grid_lyr, 1, tr("Desfase letra (ms)", "Lyrics offset (ms)"), dlg_lyrics_offset);
	dlg_multiline = gtk_check_button_new_with_label(tr("Letra en varias líneas", "Multi-line lyrics"));
	gtk_widget_set_tooltip_text(dlg_multiline,
		tr("Desactivado: una sola línea y el overlay se ajusta al ancho.",
		   "Off: single line; overlay width follows the lyric."));
	gtk_grid_attach(GTK_GRID(grid_lyr), dlg_multiline, 0, 2, 2, 1);
	dlg_click_through = gtk_check_button_new_with_label(
		tr("No interceptar clics (click-through)", "Click-through (don't steal clicks)"));
	gtk_widget_set_tooltip_text(dlg_click_through,
		tr("Los clics pasan a la ventana de abajo. Usá la bandeja o --settings para volver a controlar el overlay.",
		   "Clicks pass through to the window below. Use the tray or --settings to control the overlay again."));
	gtk_grid_attach(GTK_GRID(grid_lyr), dlg_click_through, 0, 3, 2, 1);

	GtkWidget *grid_sys = lyrify_new_settings_grid();
	gtk_notebook_append_page(GTK_NOTEBOOK(notebook), grid_sys,
		gtk_label_new(tr("Sistema", "System")));
	dlg_ui_lang = gtk_combo_box_text_new();
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_ui_lang), tr("Autodetectar sistema", "Detect system language"));
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_ui_lang), "Español");
	gtk_combo_box_text_append_text(GTK_COMBO_BOX_TEXT(dlg_ui_lang), "English");
	add_labeled_row(grid_sys, 0, tr("Idioma de la interfaz", "UI language"), dlg_ui_lang);
	dlg_deps_label = gtk_label_new(
		lyrify_deps_notice[0] ? lyrify_deps_notice : tr("Sin avisos pendientes.", "No pending notices."));
	gtk_label_set_line_wrap(GTK_LABEL(dlg_deps_label), TRUE);
	gtk_label_set_xalign(GTK_LABEL(dlg_deps_label), 0.0);
	gtk_grid_attach(GTK_GRID(grid_sys), dlg_deps_label, 0, 1, 2, 1);
	GtkWidget *btn_window = gtk_button_new_with_label(tr("Abrir modo ventana", "Open window mode"));
	gtk_widget_set_tooltip_text(btn_window,
		tr("Abre Lyrify en ventana dedicada (binario lyrify-window).",
		   "Opens Lyrify in the dedicated window (lyrify-window binary)."));
	gtk_style_context_add_class(gtk_widget_get_style_context(btn_window), "lyrify-dialog-close");
	g_signal_connect(btn_window, "clicked", G_CALLBACK(lyrify_on_launch_window), NULL);
	gtk_grid_attach(GTK_GRID(grid_sys), btn_window, 0, 2, 2, 1);
	GtkWidget *btn_report = gtk_button_new_with_label(tr("Reportar un error", "Report a bug"));
	gtk_style_context_add_class(gtk_widget_get_style_context(btn_report), "lyrify-dialog-close");
	g_signal_connect(btn_report, "clicked", G_CALLBACK(lyrify_on_report_bug), NULL);
	gtk_grid_attach(GTK_GRID(grid_sys), btn_report, 0, 3, 2, 1);
	GtkWidget *btn_reset = gtk_button_new_with_label(tr("Restablecer preferencias", "Reset preferences"));
	gtk_style_context_add_class(gtk_widget_get_style_context(btn_reset), "lyrify-dialog-close");
	g_signal_connect(btn_reset, "clicked", G_CALLBACK(lyrify_on_reset_prefs), NULL);
	gtk_grid_attach(GTK_GRID(grid_sys), btn_reset, 0, 4, 2, 1);

	dlg_lyric_op_handler = g_signal_connect(dlg_lyric_op, "value-changed", G_CALLBACK(lyrify_on_lyric_op_changed), NULL);
	dlg_bg_op_handler = g_signal_connect(dlg_bg_op, "value-changed", G_CALLBACK(lyrify_on_bg_op_changed), NULL);
	g_signal_connect(dlg_both_op, "value-changed", G_CALLBACK(lyrify_on_both_op_changed), NULL);
	g_signal_connect(dlg_link, "toggled", G_CALLBACK(lyrify_on_link_toggled), NULL);
	g_signal_connect(dlg_font, "value-changed", G_CALLBACK(lyrify_on_font_changed), NULL);
	g_signal_connect(dlg_show, "changed", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_size, "changed", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_fixed_w, "value-changed", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_fixed_h, "value-changed", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_tray, "changed", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_lyrics_lang, "changed", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_lyrics_offset, "value-changed", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_multiline, "toggled", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_click_through, "toggled", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);
	g_signal_connect(dlg_ui_lang, "changed", G_CALLBACK(lyrify_on_settings_widget_changed), NULL);

	GtkWidget *actions = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
	gtk_widget_set_halign(actions, GTK_ALIGN_END);
	gtk_box_pack_end(GTK_BOX(vbox), actions, FALSE, FALSE, 0);
	GtkWidget *btn_close = gtk_button_new_with_label(tr("Cerrar", "Close"));
	GtkWidget *btn_apply = gtk_button_new_with_label(tr("Aplicar y guardar", "Apply and save"));
	gtk_style_context_add_class(gtk_widget_get_style_context(btn_close), "lyrify-dialog-close");
	gtk_style_context_add_class(gtk_widget_get_style_context(btn_apply), "lyrify-dialog-close");
	g_signal_connect(btn_close, "clicked", G_CALLBACK(lyrify_on_settings_close), NULL);
	g_signal_connect(btn_apply, "clicked", G_CALLBACK(lyrify_on_settings_apply), NULL);
	gtk_box_pack_end(GTK_BOX(actions), btn_apply, FALSE, FALSE, 0);
	gtk_box_pack_end(GTK_BOX(actions), btn_close, FALSE, FALSE, 0);

	gtk_widget_show_all(lyrify_settings_dialog);
}

static LyrifyColorRow *lyrify_color_row_from_entry(GtkWidget *entry) {
	if (entry == NULL) return NULL;
	GtkWidget *parent = gtk_widget_get_parent(entry);
	if (parent == NULL) return NULL;
	return g_object_get_data(G_OBJECT(parent), "lyrify-color-row");
}

static void lyrify_settings_to_ui(void) {
	if (dlg_font == NULL) return;
	gtk_spin_button_set_value(GTK_SPIN_BUTTON(dlg_font), lyrify_settings.font_size);
	if (dlg_lyric_color != NULL) {
		LyrifyColorRow *row = lyrify_color_row_from_entry(dlg_lyric_color);
		if (row != NULL) {
			lyrify_sync_color_widgets(row, lyrify_settings.lyric_color);
		} else {
			gtk_entry_set_text(GTK_ENTRY(dlg_lyric_color), lyrify_settings.lyric_color);
			if (dlg_lyric_swatch != NULL) gtk_widget_queue_draw(dlg_lyric_swatch);
		}
	}
	if (dlg_bg_color != NULL) {
		LyrifyColorRow *row = lyrify_color_row_from_entry(dlg_bg_color);
		if (row != NULL) {
			lyrify_sync_color_widgets(row, lyrify_settings.bg_color);
		} else {
			gtk_entry_set_text(GTK_ENTRY(dlg_bg_color), lyrify_settings.bg_color);
			if (dlg_bg_swatch != NULL) gtk_widget_queue_draw(dlg_bg_swatch);
		}
	}
	set_scale_value_quiet(dlg_lyric_op, dlg_lyric_op_handler, lyrify_settings.fg_a * 100.0);
	set_scale_value_quiet(dlg_bg_op, dlg_bg_op_handler, lyrify_settings.bg_a * 100.0);
	gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(dlg_link), lyrify_settings.link_opacity ? TRUE : FALSE);
	gtk_combo_box_set_active(GTK_COMBO_BOX(dlg_show), lyrify_settings.show_title);
	gtk_combo_box_set_active(GTK_COMBO_BOX(dlg_size), lyrify_settings.size_mode);
	gtk_spin_button_set_value(GTK_SPIN_BUTTON(dlg_fixed_w), lyrify_settings.fixed_w);
	gtk_spin_button_set_value(GTK_SPIN_BUTTON(dlg_fixed_h), lyrify_settings.fixed_h);
	if (dlg_multiline != NULL) {
		gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(dlg_multiline),
			lyrify_settings.multiline ? TRUE : FALSE);
	}
	if (dlg_click_through != NULL) {
		gtk_toggle_button_set_active(GTK_TOGGLE_BUTTON(dlg_click_through),
			lyrify_click_through ? TRUE : FALSE);
	}
	if (dlg_tray != NULL) gtk_combo_box_set_active(GTK_COMBO_BOX(dlg_tray), lyrify_tray_mode);
	if (dlg_lyrics_lang != NULL) gtk_combo_box_set_active(GTK_COMBO_BOX(dlg_lyrics_lang), lyrify_lyrics_lang);
	if (dlg_lyrics_offset != NULL) gtk_spin_button_set_value(GTK_SPIN_BUTTON(dlg_lyrics_offset), lyrify_lyrics_offset_ms);
	if (dlg_ui_lang != NULL) gtk_combo_box_set_active(GTK_COMBO_BOX(dlg_ui_lang), lyrify_ui_pref);
	if (dlg_deps_label != NULL) {
		gtk_label_set_text(GTK_LABEL(dlg_deps_label),
			lyrify_deps_notice[0] ? lyrify_deps_notice : tr("Sin avisos pendientes.", "No pending notices."));
	}
	gtk_widget_set_sensitive(dlg_both_op, lyrify_settings.link_opacity ? TRUE : FALSE);
	if (lyrify_settings.link_opacity) {
		link_anchor_lyric = lyrify_settings.fg_a;
		link_anchor_bg = lyrify_settings.bg_a;
		link_master = 0.0;
		gtk_range_set_value(GTK_RANGE(dlg_both_op), 0.0);
	}
}

static void lyrify_open_settings(GtkButton *b, gpointer data) {
	(void)b; (void)data;
	// Snapshot antes de construir el diálogo (la 1ª vez puede tocar widgets).
	lyrify_settings_saved = lyrify_settings;
	lyrify_tray_mode_saved = lyrify_tray_mode;
	lyrify_lyrics_lang_saved = lyrify_lyrics_lang;
	lyrify_lyrics_offset_saved = lyrify_lyrics_offset_ms;
	lyrify_ui_pref_saved = lyrify_ui_pref;
	lyrify_ui_lang_saved = lyrify_ui_lang;
	lyrify_click_through_saved = lyrify_click_through;
	lyrify_build_settings_dialog();
	// Por si algún signal durante el build alteró el estado en vivo.
	lyrify_settings = lyrify_settings_saved;
	lyrify_tray_mode = lyrify_tray_mode_saved;
	lyrify_lyrics_lang = lyrify_lyrics_lang_saved;
	lyrify_lyrics_offset_ms = lyrify_lyrics_offset_saved;
	lyrify_ui_pref = lyrify_ui_pref_saved;
	lyrify_ui_lang = lyrify_ui_lang_saved;
	lyrify_click_through = lyrify_click_through_saved;
	lyrify_settings_dirty = 0;
	lyrify_settings_to_ui();
	lyrify_apply_visual();
	gtk_widget_show_all(lyrify_settings_dialog);
	gtk_window_present(GTK_WINDOW(lyrify_settings_dialog));
	if (gtk_widget_get_mapped(lyrify_settings_dialog)) {
		gtk_window_set_keep_above(GTK_WINDOW(lyrify_settings_dialog), TRUE);
	}
}

static gboolean lyrify_idle_open_settings(gpointer data) {
	(void)data;
	if (lyrify_window != NULL && !gtk_widget_get_visible(lyrify_window)) {
		lyrify_overlay_show_win();
	}
	lyrify_open_settings(NULL, NULL);
	return G_SOURCE_REMOVE;
}

void lyrify_overlay_open_settings(void) {
	g_idle_add(lyrify_idle_open_settings, NULL);
}

void lyrify_overlay_set_os_ui_lang(int os_lang) {
	lyrify_ui_os = (os_lang == 0) ? 0 : 1;
	lyrify_resolve_ui_lang();
}

void lyrify_overlay_set_settings(
	int font_size,
	const char *lyric_color,
	const char *bg_color,
	double lyric_opacity,
	double bg_opacity,
	int link_opacity,
	int show_title,
	int size_mode,
	int fixed_w,
	int fixed_h,
	int tray_mode,
	int lyrics_lang,
	int lyrics_offset_ms,
	int ui_pref,
	int multiline
) {
	memset(&lyrify_settings, 0, sizeof(lyrify_settings));
	lyrify_settings.font_size = font_size > 0 ? font_size : 25;
	lyrify_settings.fg_a = clamp01(lyric_opacity);
	lyrify_settings.bg_a = clamp01(bg_opacity);
	lyrify_settings.link_opacity = link_opacity ? 1 : 0;
	lyrify_settings.show_title = show_title;
	lyrify_settings.size_mode = size_mode;
	lyrify_settings.fixed_w = fixed_w > 0 ? fixed_w : 260;
	lyrify_settings.fixed_h = fixed_h > 0 ? fixed_h : 36;
	lyrify_settings.multiline = multiline ? 1 : 0;
	lyrify_tray_mode = tray_mode;
	if (lyrify_tray_mode < 0 || lyrify_tray_mode > 2) lyrify_tray_mode = 0;
	lyrify_lyrics_lang = lyrics_lang;
	if (lyrify_lyrics_lang < 0 || lyrify_lyrics_lang > 6) lyrify_lyrics_lang = 0;
	lyrify_lyrics_offset_ms = lyrics_offset_ms;
	if (lyrify_lyrics_offset_ms < -10000) lyrify_lyrics_offset_ms = -10000;
	if (lyrify_lyrics_offset_ms > 10000) lyrify_lyrics_offset_ms = 10000;
	lyrify_ui_pref = ui_pref;
	if (lyrify_ui_pref < 0 || lyrify_ui_pref > 2) lyrify_ui_pref = 0;
	lyrify_resolve_ui_lang();
	// auto/on → tray; off → sin icono (sigue el daemon D-Bus).
	lyrify_tray_set_wanted(lyrify_tray_mode == 2 ? 0 : 1);
	strncpy(lyrify_settings.lyric_color, lyric_color ? lyric_color : "#E7FF00", sizeof(lyrify_settings.lyric_color) - 1);
	strncpy(lyrify_settings.bg_color, bg_color ? bg_color : "#4B006B", sizeof(lyrify_settings.bg_color) - 1);
	lyrify_settings.lyric_color[sizeof(lyrify_settings.lyric_color) - 1] = 0;
	lyrify_settings.bg_color[sizeof(lyrify_settings.bg_color) - 1] = 0;
	if (!parse_hex_color(lyrify_settings.lyric_color, &lyrify_settings.fg_r, &lyrify_settings.fg_g, &lyrify_settings.fg_b)) {
		lyrify_settings.fg_r = 0.96; lyrify_settings.fg_g = 0.96; lyrify_settings.fg_b = 0.97;
	}
	if (!parse_hex_color(lyrify_settings.bg_color, &lyrify_settings.bg_r, &lyrify_settings.bg_g, &lyrify_settings.bg_b)) {
		lyrify_settings.bg_r = 0.03; lyrify_settings.bg_g = 0.04; lyrify_settings.bg_b = 0.055;
	}
	lyrify_settings_saved = lyrify_settings;
	lyrify_tray_mode_saved = lyrify_tray_mode;
	lyrify_lyrics_lang_saved = lyrify_lyrics_lang;
	lyrify_lyrics_offset_saved = lyrify_lyrics_offset_ms;
	lyrify_ui_pref_saved = lyrify_ui_pref;
	lyrify_ui_lang_saved = lyrify_ui_lang;
	lyrify_settings_dirty = 0;
	lyrify_apply_lyric_wrap();
	lyrify_sync_translate_btn();
}

void lyrify_overlay_set_deps_notice(const char *notice) {
	if (notice == NULL) {
		lyrify_deps_notice[0] = 0;
		return;
	}
	strncpy(lyrify_deps_notice, notice, sizeof(lyrify_deps_notice) - 1);
	lyrify_deps_notice[sizeof(lyrify_deps_notice) - 1] = 0;
	if (dlg_deps_label != NULL) {
		gtk_label_set_text(GTK_LABEL(dlg_deps_label),
			lyrify_deps_notice[0] ? lyrify_deps_notice : tr("Sin avisos pendientes.", "No pending notices."));
	}
}

// Returns 1 if the user asked not to show soft warnings again.
int lyrify_overlay_show_deps_dialog(const char *text, int allow_hide) {
	if (text == NULL || text[0] == 0) return 0;
	GtkWidget *md = gtk_message_dialog_new(
		lyrify_window != NULL ? GTK_WINDOW(lyrify_window) : NULL,
		GTK_DIALOG_MODAL,
		GTK_MESSAGE_WARNING,
		GTK_BUTTONS_OK,
		"%s",
		tr("Dependencias / compatibilidad", "Dependencies / compatibility"));
	gtk_message_dialog_format_secondary_text(GTK_MESSAGE_DIALOG(md), "%s", text);
	GtkWidget *check = NULL;
	if (allow_hide) {
		check = gtk_check_button_new_with_label(
			tr("No mostrar de nuevo (si no es crítico)", "Don't show again (if not critical)"));
		gtk_container_add(GTK_CONTAINER(gtk_dialog_get_content_area(GTK_DIALOG(md))), check);
		gtk_widget_show(check);
	}
	gtk_window_set_keep_above(GTK_WINDOW(md), TRUE);
	gtk_dialog_run(GTK_DIALOG(md));
	int hide = 0;
	if (check != NULL && gtk_toggle_button_get_active(GTK_TOGGLE_BUTTON(check))) {
		hide = 1;
	}
	gtk_widget_destroy(md);
	return hide;
}

static void lyrify_gdk_log_handler(
	const gchar *log_domain,
	GLogLevelFlags log_level,
	const gchar *message,
	gpointer user_data
) {
	(void)log_domain; (void)user_data;
	// Harmless GTK3+Wayland false positive seen on show/map.
	if (message != NULL && strstr(message, "gdk_wayland_window_set_dbus_properties_libgtk_only") != NULL) {
		return;
	}
	g_log_default_handler(log_domain, log_level, message, user_data);
}

void lyrify_overlay_init(void) {
	g_log_set_handler(
		"Gdk",
		(GLogLevelFlags)(G_LOG_LEVEL_CRITICAL | G_LOG_FLAG_FATAL | G_LOG_FLAG_RECURSION),
		lyrify_gdk_log_handler,
		NULL
	);
	gtk_init(NULL, NULL);

	lyrify_hints_applied = 0;
	lyrify_window = gtk_window_new(GTK_WINDOW_TOPLEVEL);
	gtk_window_set_title(GTK_WINDOW(lyrify_window), "Lyrify");
	gtk_window_set_icon_name(GTK_WINDOW(lyrify_window), "lyrify");
	gtk_window_set_decorated(GTK_WINDOW(lyrify_window), FALSE);
	gtk_window_set_resizable(GTK_WINDOW(lyrify_window), FALSE);
	gtk_window_set_accept_focus(GTK_WINDOW(lyrify_window), TRUE);
	// UTILITY ≈ panel flotante / PiP (como el video top-view de Firefox).
	gtk_window_set_type_hint(GTK_WINDOW(lyrify_window), GDK_WINDOW_TYPE_HINT_UTILITY);
	gtk_window_set_default_size(GTK_WINDOW(lyrify_window), 400, 80);
	gtk_widget_set_app_paintable(lyrify_window, TRUE);
	gtk_widget_add_events(lyrify_window,
		GDK_ENTER_NOTIFY_MASK | GDK_LEAVE_NOTIFY_MASK | GDK_BUTTON_PRESS_MASK |
		GDK_FOCUS_CHANGE_MASK | GDK_STRUCTURE_MASK);

	GdkScreen *screen = gtk_widget_get_screen(lyrify_window);
	GdkVisual *visual = gdk_screen_get_rgba_visual(screen);
	if (visual != NULL) gtk_widget_set_visual(lyrify_window, visual);

	g_signal_connect(lyrify_window, "map-event", G_CALLBACK(lyrify_on_map_event), NULL);
	g_signal_connect(lyrify_window, "draw", G_CALLBACK(lyrify_on_draw), NULL);
	g_signal_connect(lyrify_window, "button-press-event", G_CALLBACK(lyrify_on_button_press), NULL);
	g_signal_connect(lyrify_window, "enter-notify-event", G_CALLBACK(lyrify_on_enter), NULL);
	g_signal_connect(lyrify_window, "leave-notify-event", G_CALLBACK(lyrify_on_leave), NULL);
	g_signal_connect(lyrify_window, "focus-out-event", G_CALLBACK(lyrify_on_focus_out), NULL);
	g_signal_connect(lyrify_window, "window-state-event", G_CALLBACK(lyrify_on_window_state), NULL);
	g_signal_connect(lyrify_window, "configure-event", G_CALLBACK(lyrify_on_configure), NULL);
	g_signal_connect(lyrify_window, "delete-event", G_CALLBACK(lyrify_on_delete), NULL);
	g_signal_connect(lyrify_window, "destroy", G_CALLBACK(lyrify_on_destroy), NULL);

	// Overlay: contenido centrado; iconos encima sin desplazar la letra.
	GtkWidget *root = gtk_overlay_new();
	gtk_container_add(GTK_CONTAINER(lyrify_window), root);

	GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
	gtk_container_set_border_width(GTK_CONTAINER(box), 2);
	gtk_container_add(GTK_CONTAINER(root), box);

	lyrify_chrome = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
	gtk_widget_set_halign(lyrify_chrome, GTK_ALIGN_CENTER);
	gtk_box_pack_start(GTK_BOX(box), lyrify_chrome, FALSE, FALSE, 0);

	lyrify_track = gtk_label_new("");
	gtk_style_context_add_class(gtk_widget_get_style_context(lyrify_track), "lyrify-track");
	gtk_label_set_ellipsize(GTK_LABEL(lyrify_track), PANGO_ELLIPSIZE_END);
	gtk_label_set_max_width_chars(GTK_LABEL(lyrify_track), 36);
	gtk_box_pack_start(GTK_BOX(lyrify_chrome), lyrify_track, FALSE, FALSE, 0);

	GtkWidget *prev = lyrify_make_btn("|<", "lyrify-btn", G_CALLBACK(lyrify_on_prev));
	lyrify_btn_play = lyrify_make_btn("||", "lyrify-btn", G_CALLBACK(lyrify_on_play));
	GtkWidget *next = lyrify_make_btn(">|", "lyrify-btn", G_CALLBACK(lyrify_on_next));
	gtk_widget_set_tooltip_text(prev, "Anterior");
	gtk_widget_set_tooltip_text(lyrify_btn_play, "Pausar / reproducir");
	gtk_widget_set_tooltip_text(next, "Siguiente");
	gtk_box_pack_start(GTK_BOX(lyrify_chrome), prev, FALSE, FALSE, 0);
	gtk_box_pack_start(GTK_BOX(lyrify_chrome), lyrify_btn_play, FALSE, FALSE, 0);
	gtk_box_pack_start(GTK_BOX(lyrify_chrome), next, FALSE, FALSE, 0);

	lyrify_lyric = gtk_label_new("—");
	gtk_style_context_add_class(gtk_widget_get_style_context(lyrify_lyric), "lyrify-lyric");
	gtk_label_set_xalign(GTK_LABEL(lyrify_lyric), 0.5);
	gtk_label_set_yalign(GTK_LABEL(lyrify_lyric), 0.5);
	gtk_label_set_line_wrap(GTK_LABEL(lyrify_lyric), FALSE);
	gtk_label_set_justify(GTK_LABEL(lyrify_lyric), GTK_JUSTIFY_CENTER);
	gtk_label_set_ellipsize(GTK_LABEL(lyrify_lyric), PANGO_ELLIPSIZE_NONE);
	gtk_widget_set_halign(lyrify_lyric, GTK_ALIGN_CENTER);
	gtk_widget_set_valign(lyrify_lyric, GTK_ALIGN_CENTER);
	gtk_widget_set_hexpand(lyrify_lyric, TRUE);
	gtk_widget_set_vexpand(lyrify_lyric, TRUE);
	gtk_box_pack_start(GTK_BOX(box), lyrify_lyric, TRUE, TRUE, 0);

	lyrify_top = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 2);
	gtk_widget_set_halign(lyrify_top, GTK_ALIGN_END);
	gtk_widget_set_valign(lyrify_top, GTK_ALIGN_START);
	gtk_widget_set_margin_top(lyrify_top, 1);
	gtk_widget_set_margin_end(lyrify_top, 2);
	lyrify_btn_translate = gtk_button_new_with_label("文A");
	gtk_style_context_add_class(gtk_widget_get_style_context(lyrify_btn_translate), "lyrify-translate");
	gtk_widget_set_focus_on_click(lyrify_btn_translate, FALSE);
	g_signal_connect(lyrify_btn_translate, "clicked", G_CALLBACK(lyrify_on_translate_clicked), NULL);
	GtkWidget *gear = gtk_button_new_from_icon_name("preferences-system-symbolic", GTK_ICON_SIZE_BUTTON);
	gtk_style_context_add_class(gtk_widget_get_style_context(gear), "lyrify-gear");
	gtk_widget_set_focus_on_click(gear, FALSE);
	gtk_widget_set_tooltip_text(gear, tr("Configuración", "Settings"));
	g_signal_connect(gear, "clicked", G_CALLBACK(lyrify_open_settings), NULL);
	GtkWidget *btn_quit = gtk_button_new_from_icon_name("window-close-symbolic", GTK_ICON_SIZE_BUTTON);
	gtk_style_context_add_class(gtk_widget_get_style_context(btn_quit), "lyrify-close");
	gtk_widget_set_focus_on_click(btn_quit, FALSE);
	gtk_widget_set_tooltip_text(btn_quit, tr("Cerrar", "Close"));
	g_signal_connect(btn_quit, "clicked", G_CALLBACK(lyrify_on_close_clicked), NULL);
	gtk_box_pack_end(GTK_BOX(lyrify_top), btn_quit, FALSE, FALSE, 0);
	gtk_box_pack_end(GTK_BOX(lyrify_top), gear, FALSE, FALSE, 0);
	gtk_box_pack_end(GTK_BOX(lyrify_top), lyrify_btn_translate, FALSE, FALSE, 0);
	gtk_overlay_add_overlay(GTK_OVERLAY(root), lyrify_top);

	lyrify_apply_visual();
	lyrify_apply_click_through();
	lyrify_sync_translate_btn();
	lyrify_setup_tray();
	// show_all + present: Go decide luego si ocultar (sin Spotify).
	gtk_widget_show_all(lyrify_window);
	lyrify_pointer_inside = 0;
	lyrify_update_chrome_visibility();
	gtk_window_present(GTK_WINDOW(lyrify_window));
	lyrify_place_initial(GTK_WINDOW(lyrify_window));
}

struct lyrify_ui_update {
	char *track;
	char *lyric;
	int playing;
};

static gboolean lyrify_apply_update(gpointer data) {
	struct lyrify_ui_update *u = data;
	if (lyrify_track != NULL && u->track != NULL) {
		gtk_label_set_text(GTK_LABEL(lyrify_track), u->track);
	}
	if (lyrify_lyric != NULL && u->lyric != NULL) {
		if (!lyrify_settings.multiline) {
			lyrify_flatten_newlines(u->lyric);
		}
		lyrify_apply_lyric_wrap();
		gtk_label_set_text(GTK_LABEL(lyrify_lyric), u->lyric);
	}
	if (lyrify_btn_play != NULL) {
		gtk_button_set_label(GTK_BUTTON(lyrify_btn_play), u->playing ? "||" : ">");
	}
	// Auto size follows lyric width; anchor left/right/center as detected.
	if (lyrify_settings.size_mode == 0) {
		lyrify_apply_size();
	}
	free(u->track);
	free(u->lyric);
	free(u);
	return G_SOURCE_REMOVE;
}

void lyrify_overlay_set_text(const char *track, const char *lyric, int playing) {
	struct lyrify_ui_update *u = malloc(sizeof(*u));
	if (u == NULL) return;
	u->track = NULL;
	u->lyric = NULL;
	if (track != NULL) {
		u->track = strdup(track);
		if (u->track == NULL) {
			free(u);
			return;
		}
	}
	if (lyric != NULL) {
		u->lyric = strdup(lyric);
		if (u->lyric == NULL) {
			free(u->track);
			free(u);
			return;
		}
	}
	u->playing = playing ? 1 : 0;
	g_idle_add(lyrify_apply_update, u);
}

void lyrify_overlay_run(void) { gtk_main(); }

void lyrify_overlay_quit(void) {
	if (lyrify_pip_timer != 0) {
		g_source_remove(lyrify_pip_timer);
		lyrify_pip_timer = 0;
	}
	g_idle_add((GSourceFunc)gtk_main_quit, NULL);
}
*/
import "C"
