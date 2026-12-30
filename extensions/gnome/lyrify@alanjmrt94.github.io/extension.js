/*
 * Lyrify — extensión de GNOME Shell
 * SPDX-License-Identifier: GPL-2.0-or-later
 *
 * Copyright (C) 2026 alanjmrt94
 *
 * This program is free software; you can redistribute it and/or modify
 * it under the terms of the GNU General Public License as published by
 * the Free Software Foundation; either version 2 of the License, or
 * (at your option) any later version.
 *
 * This program is distributed in the hope that it will be useful,
 * but WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
 * GNU General Public License for more details.
 *
 * - make_above / stick en ventanas Lyrify (necesario en Wayland)
 * - Al aparecer Spotify MPRIS: Show del daemon o spawn de `lyrify`
 * - Icono en el panel: clic derecho → Opciones / Salir
 */

import GLib from 'gi://GLib';
import Gio from 'gi://Gio';
import St from 'gi://St';
import * as Main from 'resource:///org/gnome/shell/ui/main.js';
import * as PanelMenu from 'resource:///org/gnome/shell/ui/panelMenu.js';
import {Extension} from 'resource:///org/gnome/shell/extensions/extension.js';

const DAEMON_NAME = 'org.lyrify.Daemon';
const DAEMON_PATH = '/org/lyrify/Daemon';
const DAEMON_IFACE = 'org.lyrify.Daemon';
const SPOTIFY_MPRIS = 'org.mpris.MediaPlayer2.spotify';

export default class LyrifyExtension extends Extension {
    enable() {
        this._windows = new Map();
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

        this._ensureDaemonForSpotify();
        this._addIndicator();
    }

    disable() {
        if (this._indicator) {
            this._indicator.destroy();
            this._indicator = null;
        }

        if (this._windowCreatedId) {
            global.display.disconnect(this._windowCreatedId);
            this._windowCreatedId = 0;
        }

        if (this._windows) {
            for (const win of [...this._windows.keys()])
                this._unwatchWindow(win, true);
            this._windows = null;
        }

        if (this._spotifyWatch) {
            Gio.DBus.session.signal_unsubscribe(this._spotifyWatch);
            this._spotifyWatch = 0;
        }
    }

    _onWindowCreated(_display, win) {
        this._watchWindow(win);
        this._raiseIfLyrify(win);
    }

    _watchWindow(win) {
        if (!win || !this._windows || this._windows.has(win))
            return;

        const notifyId = win.connect_after(
            'notify::title', () => this._raiseIfLyrify(win));
        const unmanagedId = win.connect(
            'unmanaged', () => this._unwatchWindow(win, false));
        this._windows.set(win, {notifyId, unmanagedId, managed: false});
        this._raiseIfLyrify(win);
    }

    _unwatchWindow(win, restore) {
        const rec = this._windows?.get(win);
        if (!rec)
            return;

        if (rec.notifyId) {
            win.disconnect(rec.notifyId);
            rec.notifyId = 0;
        }
        if (rec.unmanagedId) {
            win.disconnect(rec.unmanagedId);
            rec.unmanagedId = 0;
        }
        if (restore && rec.managed) {
            if (win.above)
                win.unmake_above();
            if (win.on_all_workspaces)
                win.unstick();
        }
        this._windows.delete(win);
    }

    _isLyrify(win) {
        const cls = (win.get_wm_class() || '').toLowerCase();
        const inst = (win.get_wm_class_instance() || '').toLowerCase();
        return cls === 'lyrify' || inst === 'lyrify';
    }

    _raiseIfLyrify(win) {
        if (!win || !this._isLyrify(win))
            return;
        const rec = this._windows?.get(win);
        if (rec)
            rec.managed = true;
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

    _callDaemon(method, spawnIfMissing, attempt) {
        const n = attempt || 0;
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
            if (n === 0 && spawnIfMissing) {
                const bin = this._lyrifyBin();
                if (!bin) {
                    Main.notify('Lyrify', 'Instalá el binario lyrify (~/.local/bin o /usr/bin) y volvé a intentar.');
                    return;
                }
                try {
                    GLib.spawn_command_line_async(`${GLib.shell_quote(bin)} --overlay`);
                } catch (e) {
                    console.error(`Lyrify: no se pudo lanzar lyrify: ${e}`);
                    Main.notify('Lyrify', 'No se pudo lanzar lyrify. Revisá la instalación.');
                    return;
                }
            }
            if (n < 8) {
                GLib.timeout_add(GLib.PRIORITY_DEFAULT, 250, () => {
                    this._callDaemon(method, false, n + 1);
                    return GLib.SOURCE_REMOVE;
                });
            }
        });
    }

    _addIndicator() {
        this._indicator = new PanelMenu.Button(0.0, 'Lyrify', false);
        const icon = new St.Icon({
            gicon: Gio.icon_new_for_string(`${this.path}/icon.png`),
            style_class: 'system-status-icon',
        });
        this._indicator.add_child(icon);
        this._indicator.menu.addAction('Settings', () => this._openSettings());
        this._indicator.menu.addAction('Salir', () => this._quitApp());
        Main.panel.addToStatusArea('lyrify-extension', this._indicator);
    }

    _openSettings() {
        this._daemonPing().then(() => {
            return Gio.DBus.session.call(
                DAEMON_NAME,
                DAEMON_PATH,
                DAEMON_IFACE,
                'OpenSettings',
                null,
                null,
                Gio.DBusCallFlags.NONE,
                -1,
                null
            );
        }).catch(() => {
            const bin = this._lyrifyBin();
            if (!bin) {
                Main.notify('Lyrify', 'Instalá el binario lyrify (~/.local/bin o /usr/bin) y volvé a intentar.');
                return;
            }
            try {
                GLib.spawn_command_line_async(`${GLib.shell_quote(bin)} --settings`);
            } catch (e) {
                console.error(`Lyrify: no se pudo abrir opciones: ${e}`);
                Main.notify('Lyrify', 'No se pudieron abrir las opciones.');
            }
        });
    }

    _quitApp() {
        this._daemonPing().then(() => {
            return Gio.DBus.session.call(
                DAEMON_NAME,
                DAEMON_PATH,
                DAEMON_IFACE,
                'Quit',
                null,
                null,
                Gio.DBusCallFlags.NONE,
                -1,
                null
            );
        }).catch(() => {
            // Sin daemon no hay proceso que cerrar.
        });
    }

    _lyrifyBin() {
        const home = GLib.get_home_dir();
        const candidates = [
            GLib.build_filenamev([home, '.local', 'bin', 'lyrify']),
            '/usr/bin/lyrify',
            '/usr/local/bin/lyrify',
        ];
        for (const path of candidates) {
            if (GLib.file_test(path, GLib.FileTest.IS_EXECUTABLE))
                return path;
        }
        return null;
    }
}
