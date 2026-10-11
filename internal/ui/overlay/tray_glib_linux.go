//go:build linux && tray_glib

package overlay

/*
#cgo pkg-config: ayatana-appindicator-glib
#include <ayatana-appindicator.h>
#include <stdio.h>

extern void goLyrifyTrayAction(int action);

static AppIndicator *lyrify_indicator = NULL;
static int lyrify_tray_wanted = 1;
static int lyrify_tray_ready = 0;

static void lyrify_tray_action_cb(GSimpleAction *action, GVariant *param, gpointer data) {
	(void)action;
	(void)param;
	goLyrifyTrayAction(GPOINTER_TO_INT(data));
}

static void lyrify_tray_add_action(GSimpleActionGroup *group, const char *name, int code) {
	GSimpleAction *action = g_simple_action_new(name, NULL);
	g_signal_connect(action, "activate", G_CALLBACK(lyrify_tray_action_cb), GINT_TO_POINTER(code));
	g_action_map_add_action(G_ACTION_MAP(group), G_ACTION(action));
	g_object_unref(action);
}

void lyrify_tray_set_wanted(int wanted) {
	lyrify_tray_wanted = wanted ? 1 : 0;
	if (lyrify_indicator != NULL) {
		app_indicator_set_status(
			lyrify_indicator,
			lyrify_tray_wanted ? APP_INDICATOR_STATUS_ACTIVE : APP_INDICATOR_STATUS_PASSIVE);
	}
}

const char *lyrify_tray_backend_id(void) { return "ayatana-glib"; }

void lyrify_setup_tray(void) {
	if (!lyrify_tray_wanted) return;
	if (lyrify_tray_ready) {
		lyrify_tray_set_wanted(1);
		return;
	}

	const char *icon = g_getenv("LYRIFY_TRAY_ICON");
	if (icon == NULL || icon[0] == 0) icon = "multimedia-player";
	lyrify_indicator = app_indicator_new(
		"lyrify",
		icon,
		APP_INDICATOR_CATEGORY_APPLICATION_STATUS);
	app_indicator_set_status(lyrify_indicator, APP_INDICATOR_STATUS_ACTIVE);
	app_indicator_set_title(lyrify_indicator, "Lyrify");
	app_indicator_set_icon(lyrify_indicator, icon, "Lyrify");
	app_indicator_set_attention_icon(lyrify_indicator, icon, "Lyrify");
	app_indicator_set_tooltip(lyrify_indicator, icon, "Lyrify", "Letras de Spotify");

	GMenu *menu = g_menu_new();
	GSimpleActionGroup *actions = g_simple_action_group_new();
	lyrify_tray_add_action(actions, "show", 0);
	lyrify_tray_add_action(actions, "hide", 1);
	lyrify_tray_add_action(actions, "quit", 2);
	g_menu_append(menu, "Mostrar letras", "indicator.show");
	g_menu_append(menu, "Ocultar", "indicator.hide");
	GMenu *quit_section = g_menu_new();
	g_menu_append(quit_section, "Salir", "indicator.quit");
	g_menu_append_section(menu, NULL, G_MENU_MODEL(quit_section));
	g_object_unref(quit_section);
	app_indicator_set_menu(lyrify_indicator, menu);
	app_indicator_set_actions(lyrify_indicator, actions);
	g_object_unref(menu);
	g_object_unref(actions);
	lyrify_tray_ready = 1;
	fprintf(stderr, "lyrify: bandeja = ayatana-appindicator-glib\n");
}
*/
import "C"
