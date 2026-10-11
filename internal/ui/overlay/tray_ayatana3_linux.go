//go:build linux && (tray_ayatana3 || (!tray_glib && !tray_legacy && !tray_none))

package overlay

/*
#cgo pkg-config: ayatana-appindicator3-0.1
#cgo CFLAGS: -Wno-deprecated-declarations
#include <gtk/gtk.h>
#include <libayatana-appindicator/app-indicator.h>
#include <stdio.h>
#include <stddef.h>
#include <string.h>

extern void goLyrifyTrayAction(int action);
int lyrify_tray_resolve_icon(char *theme_dir, size_t theme_n, char *icon_name, size_t name_n);

static AppIndicator *lyrify_indicator = NULL;
static int lyrify_tray_wanted = 1;
static int lyrify_tray_ready = 0;

static void lyrify_tray_show(GtkMenuItem *item, gpointer data) {
	(void)item; (void)data;
	goLyrifyTrayAction(0);
}
static void lyrify_tray_hide(GtkMenuItem *item, gpointer data) {
	(void)item; (void)data;
	goLyrifyTrayAction(1);
}
static void lyrify_tray_quit(GtkMenuItem *item, gpointer data) {
	(void)item; (void)data;
	goLyrifyTrayAction(2);
}

static GLogFunc lyrify_prev_log_handler = NULL;

static void lyrify_ayatana_log_handler(
	const gchar *log_domain,
	GLogLevelFlags log_level,
	const gchar *message,
	gpointer user_data
) {
	if (message != NULL && strstr(message, "libayatana-appindicator is deprecated") != NULL) {
		return;
	}
	if (lyrify_prev_log_handler != NULL) {
		lyrify_prev_log_handler(log_domain, log_level, message, user_data);
		return;
	}
	g_log_default_handler(log_domain, log_level, message, user_data);
}

void lyrify_tray_set_wanted(int wanted) {
	lyrify_tray_wanted = wanted ? 1 : 0;
	if (lyrify_indicator != NULL) {
		app_indicator_set_status(
			lyrify_indicator,
			lyrify_tray_wanted ? APP_INDICATOR_STATUS_ACTIVE : APP_INDICATOR_STATUS_PASSIVE);
	}
}

const char *lyrify_tray_backend_id(void) { return "ayatana3"; }

void lyrify_setup_tray(void) {
	if (!lyrify_tray_wanted) return;
	if (lyrify_tray_ready) {
		lyrify_tray_set_wanted(1);
		return;
	}

	if (lyrify_prev_log_handler == NULL) {
		lyrify_prev_log_handler = g_log_set_default_handler(lyrify_ayatana_log_handler, NULL);
	}

	char theme_dir[512];
	char icon_name[128];
	int custom = lyrify_tray_resolve_icon(theme_dir, sizeof(theme_dir), icon_name, sizeof(icon_name));
	if (custom && theme_dir[0] != 0) {
		lyrify_indicator = app_indicator_new_with_path(
			"lyrify",
			icon_name,
			APP_INDICATOR_CATEGORY_APPLICATION_STATUS,
			theme_dir);
	} else {
		lyrify_indicator = app_indicator_new(
			"lyrify",
			icon_name,
			APP_INDICATOR_CATEGORY_APPLICATION_STATUS);
	}
	app_indicator_set_status(lyrify_indicator, APP_INDICATOR_STATUS_ACTIVE);
	app_indicator_set_title(lyrify_indicator, "Lyrify");
	if (custom && theme_dir[0] != 0) {
		app_indicator_set_icon_theme_path(lyrify_indicator, theme_dir);
	}
	app_indicator_set_icon_full(lyrify_indicator, icon_name, "Lyrify");
	app_indicator_set_attention_icon_full(lyrify_indicator, icon_name, "Lyrify");

	GtkWidget *menu = gtk_menu_new();
	GtkWidget *show_item = gtk_menu_item_new_with_label("Mostrar letras");
	GtkWidget *hide_item = gtk_menu_item_new_with_label("Ocultar");
	GtkWidget *quit_item = gtk_menu_item_new_with_label("Salir");
	g_signal_connect(show_item, "activate", G_CALLBACK(lyrify_tray_show), NULL);
	g_signal_connect(hide_item, "activate", G_CALLBACK(lyrify_tray_hide), NULL);
	g_signal_connect(quit_item, "activate", G_CALLBACK(lyrify_tray_quit), NULL);
	gtk_menu_shell_append(GTK_MENU_SHELL(menu), show_item);
	gtk_menu_shell_append(GTK_MENU_SHELL(menu), hide_item);
	gtk_menu_shell_append(GTK_MENU_SHELL(menu), gtk_separator_menu_item_new());
	gtk_menu_shell_append(GTK_MENU_SHELL(menu), quit_item);
	gtk_widget_show_all(menu);
	app_indicator_set_menu(lyrify_indicator, GTK_MENU(menu));
	lyrify_tray_ready = 1;
	fprintf(stderr, "lyrify: bandeja = ayatana-appindicator3 (compatible Ubuntu 21–26)\n");
}
*/
import "C"
