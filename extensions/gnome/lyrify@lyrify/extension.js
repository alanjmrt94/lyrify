/*
 * Lyrify — GNOME Shell extension
 * - make_above / stick en ventanas Lyrify (necesario en Wayland)
 * - Al aparecer Spotify MPRIS: Show del daemon o spawn de `lyrify`
 * - Indicador de panel con Mostrar / Ocultar / Salir
 */

import GLib from 'gi://GLib';
import Gio from 'gi://Gio';
import St from 'gi://St';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import * as PanelMenu from 'resource:///org/gnome/shell/ui/panelMenu.js';
import * as PopupMenu from 'resource:///org/gnome/shell/ui/popupMenu.js';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';

const DAEMON_NAME = 'org.lyrify.Daemon';
const DAEMON_PATH = '/org/lyrify/Daemon';
const DAEMON_IFACE = 'org.lyrify.Daemon';
const SPOTIFY_MPRIS = 'org.mpris.MediaPlayer2.spotify';

export default class LyrifyExtension extends Extension {
    enable() {
        this._windows = [];
        this._windowCreatedId = global.display.connect(
            'window-created', this._onWindowCreated.bind(this));

        for (const actor of global.get_window_actors()) {
            const win = actor.meta_window;
            if (win)
                this._watchWindow(win);
        }
        this._raiseAll();

        this._spotifyWatch = Gio.DBus.session.signal_subscribe(
            'org.freedesktop.DBus',
            'org.freedesktop.DBus',
            'NameOwnerChanged',
            '/org/freedesktop/DBus',
            SPOTIFY_MPRIS,
            Gio.DBusSignalFlags.NONE,
            this._onNameOwnerChanged.bind(this));

        this._buildIndicator();
        this._ensureDaemonForSpotify();
    }

    disable() {
        if (this._windowCreatedId) {
            global.display.disconnect(this._windowCreatedId);
            this._windowCreatedId = 0;
        }
        for (const win of this._windows) {
            if (win._lyrifyNotifyId) {
                win.disconnect(win._lyrifyNotifyId);
                win._lyrifyNotifyId = 0;
            }
            if (win._lyrifyManaged) {
                if (win.above)
                    win.unmake_above();
                if (win.on_all_workspaces)
                    win.unstick();
                win._lyrifyManaged = false;
            }
        }
        this._windows = [];

        if (this._spotifyWatch) {
            Gio.DBus.session.signal_unsubscribe(this._spotifyWatch);
            this._spotifyWatch = 0;
        }
        if (this._indicator) {
            this._indicator.destroy();
            this._indicator = null;
        }
    }

    _buildIndicator() {
        this._indicator = new PanelMenu.Button(0.0, 'Lyrify', false);
        this._indicator.add_child(new St.Icon({
            icon_name: 'multimedia-player-symbolic',
            style_class: 'system-status-icon',
        }));

        const showItem = new PopupMenu.PopupMenuItem('Mostrar letras');
        showItem.connect('activate', () => this._callDaemon('Show', true));
        this._indicator.menu.addMenuItem(showItem);

        const hideItem = new PopupMenu.PopupMenuItem('Ocultar');
        hideItem.connect('activate', () => this._callDaemon('Hide', false));
        this._indicator.menu.addMenuItem(hideItem);

        this._indicator.menu.addMenuItem(new PopupMenu.PopupSeparatorMenuItem());

        const quitItem = new PopupMenu.PopupMenuItem('Salir de Lyrify');
        quitItem.connect('activate', () => this._callDaemon('Quit', false));
        this._indicator.menu.addMenuItem(quitItem);

        Main.panel.addToStatusArea(`${this.uuid}-indicator`, this._indicator);
    }

    _onWindowCreated(_display, win) {
        this._watchWindow(win);
        this._raiseIfLyrify(win);
    }

    _watchWindow(win) {
        if (!win || win._lyrifyNotifyId)
            return;
        win._lyrifyNotifyId = win.connect_after(
            'notify::title', () => this._raiseIfLyrify(win));
        win.connect('unmanaged', () => {
            const idx = this._windows.indexOf(win);
            if (idx >= 0)
                this._windows.splice(idx, 1);
        });
        this._windows.push(win);
        this._raiseIfLyrify(win);
    }

    _isLyrify(win) {
        const cls = (win.get_wm_class() || '').toLowerCase();
        const inst = (win.get_wm_class_instance() || '').toLowerCase();
        const title = (win.title || '').toLowerCase();
        return cls === 'lyrify' || inst === 'lyrify' || title === 'lyrify';
    }

    _raiseIfLyrify(win) {
        if (!win || !this._isLyrify(win))
            return;
        win._lyrifyManaged = true;
        if (!win.above)
            win.make_above();
        if (!win.on_all_workspaces)
            win.stick();
    }

    _raiseAll() {
        for (const actor of global.get_window_actors()) {
            const win = actor.meta_window;
            if (win)
                this._raiseIfLyrify(win);
        }
    }

    _onNameOwnerChanged(_conn, _sender, _path, _iface, _signal, params) {
        const unpacked = params.deep_unpack();
        const name = unpacked[0];
        const newOwner = unpacked[2];
        if (name !== SPOTIFY_MPRIS)
            return;
        if (newOwner)
            this._ensureDaemonForSpotify();
        else
            this._callDaemon('Hide', false);
    }

    _ensureDaemonForSpotify() {
        this._nameHasOwner(SPOTIFY_MPRIS).then(has => {
            if (!has)
                return;
            this._callDaemon('Show', true);
        }).catch(e => console.error(`Lyrify: ${e}`));
    }

    _nameHasOwner(name) {
        return Gio.DBus.session.call(
            'org.freedesktop.DBus',
            '/org/freedesktop/DBus',
            'org.freedesktop.DBus',
            'NameHasOwner',
            new GLib.Variant('(s)', [name]),
            null,
            Gio.DBusCallFlags.NONE,
            -1,
            null
        ).then(result => result.deep_unpack()[0]);
    }

    _daemonPing() {
        return Gio.DBus.session.call(
            DAEMON_NAME,
            DAEMON_PATH,
            DAEMON_IFACE,
            'Ping',
            null,
            null,
            Gio.DBusCallFlags.NONE,
            -1,
            null
        );
    }

    _callDaemon(method, spawnIfMissing) {
        this._daemonPing().then(() => {
            return Gio.DBus.session.call(
                DAEMON_NAME,
                DAEMON_PATH,
                DAEMON_IFACE,
                method,
                null,
                null,
                Gio.DBusCallFlags.NONE,
                -1,
                null
            );
        }).catch(() => {
            if (!spawnIfMissing)
                return;
            try {
                GLib.spawn_command_line_async('lyrify');
            } catch (e) {
                console.error(`Lyrify: no se pudo lanzar lyrify: ${e}`);
                Main.notify('Lyrify', 'Instalá el binario lyrify en PATH y volvé a intentar.');
            }
        });
    }
}
