# Lyrify

<small>by [alanjmrt94](https://github.com/alanjmrt94) &lt;alanjmartinez94@gmail.com&gt; · Launchpad: [~alanjmrt94](https://launchpad.net/~alanjmrt94) · PPA: [ubuntu-tools](https://launchpad.net/~alanjmrt94/+archive/ubuntu/ubuntu-tools) · <a href="README-es.md"><img src="https://flagcdn.com/w20/ar.png" width="20" alt="Leer versión en Español" /> Leer en Español</a></small>

Source-available desktop app that reads what Spotify is playing and shows **real-time lyrics**, line by line, with minimal system impact.

**Version:** 1.0.2 — PPA packaging for Jammy/Noble with a bundled Go toolchain, and English catalog descriptions. Not published yet. The latest published version is 1.0.1.

Built for **Ubuntu (Linux)** and **Windows**. Written in **Go** (native binaries) with desktop UI via **Wails** (dedicated window) and **GTK3** (Linux overlay).

![Lyrify overlay on top of Spotify on Ubuntu](assets/screenshots/sample-ubuntu.png)

*Lyrify overlay above Spotify on Ubuntu.*

## Concept

Lyrify detects the current track and playback position in Spotify, fetches synced lyrics, and scrolls them smoothly. It can sit as an overlay on top of games or other apps, as a dedicated window, or as a terminal client.

## Features

- **Exact sync** — aligns lyrics with real track progress.
- **Cross-platform** — Ubuntu (GNOME and similar) and Windows.
- **Source available** — public code; use, build and modify with attribution (noncommercial).
- **Lightweight** — compiled Go binary; no Electron.
- **Three modes** — overlay, window, or CLI.

## Playback sources

| Priority | Source | When |
|----------|--------|------|
| 1 | **MPRIS** (D-Bus) | Ubuntu — desktop Spotify *(MVP)* |
| 2 | **SMTC** | Windows — local media session |
| 3 | **Web API** | Optional — Spotify Connect / other device |

On Linux, OAuth is not required for the normal case: the local client is read, same idea as MPRIS-based GNOME extensions ([pattern example](https://github.com/Sonath21/spotify-controls)).

More detail: [`docs/playback-sources.md`](docs/playback-sources.md) (Spanish).

## UI modes

| Mode | Flag | Description |
|------|------|-------------|
| Floating overlay | *(default)* / `--overlay` | Always-on-top, borderless, above other windows |
| Terminal (CLI) | `--cli` | Lyrics in the console |
| Dedicated window | `--window` | Wails: lyrics, controls, settings ([`docs/window.md`](docs/window.md)) |

- Playback: `--source=auto|mpris|smtc|webapi|stub`
- Lyrics: `--lyrics=auto|lrclib|stub` (`auto` = LRCLIB)
- Language: `--lyrics-lang=original|es` (also in overlay settings; EN→ES via Google Translate + cache)
- UI language: Spanish and English. Default `auto` (system locale; if not ES/EN → English). Combo in overlay and window: “Autodetect system”.

Lyrics do **not** come from Spotify Premium or Beautiful Lyrics. See [`docs/lyrics.md`](docs/lyrics.md) (Spanish). If LRCLIB has no match, the overlay and window show **Sin letras para este tema**.

## Stack

- **Go** — core, sync, and CLI
- **GTK3 (Linux)** — always-on-top overlay
- Frontend / **Wails** — dedicated window (`make build-window`)

## Project status

- [x] Module layout and entrypoint
- [x] Spotify/lyrics stubs + sync engine + CLI
- [x] Playback source factory (MPRIS / SMTC / Web API) and `.cursor/` docs
- [x] Real MPRIS client (Ubuntu) — track/position from desktop Spotify
- [x] Real lyrics via **LRCLIB** (no Spicetify extension)
- [x] Always-on-top overlay on Linux (GTK)
- [x] Daemon/tray + D-Bus + GNOME Shell extension — supports GNOME Shell **45–51**; [extensions.gnome.org/extension/12533/lyrify](https://extensions.gnome.org/extension/12533/lyrify/)
- [-] SMTC client (Windows) — WinRT implemented; Wine smoke: exe/CLI/ZIP/NSIS OK, SMTC not available under Wine; real Windows PC later
- [x] Dedicated Wails window (`--window`) — controls, i18n, settings, tight auto-fit
- [x] Local `.deb` — packaging ready (`make deb`)
- [x] Optional Web API (`--source=webapi`, `--spotify-login`)
- [x] Publish v1.0.1 — GitHub Release, PPA (`resolute`, `stonking`)
- [x] Extension on [extensions.gnome.org/extension/12533/lyrify](https://extensions.gnome.org/extension/12533/lyrify/)

Plans: [`.cursor/plans/roadmap.md`](.cursor/plans/roadmap.md) · close-out: [`.cursor/plans/10-cierre-local.md`](.cursor/plans/10-cierre-local.md).

## Requirements

- Go 1.25+
- Ubuntu: desktop Spotify (for MPRIS) + usual build tools
- Overlay build deps: GTK3, X11, and a tray library (auto-detected by `make build`):
  - Ubuntu **21.04+**: `libayatana-appindicator3-dev` (preferred: GNOME reads `dbusmenu`)
  - Ubuntu **20.04**: `libappindicator3-dev`
  - Fallback: `libayatana-appindicator-glib-dev` (`TRAY=glib`; GNOME does not show the menu)
  - Override: `make build TRAY=ayatana3|glib|legacy|none`
- Wails window: `libgtk-3-dev` + `libwebkit2gtk-4.1-dev` (or 4.0) → `make build-window`
- Web API (optional, later): app on [Spotify Developer](https://developer.spotify.com/)

## Quick start

With desktop Spotify open on Ubuntu — floating overlay:

```bash
cd Lyrify
make run
# or: go run ./cmd/lyrify --overlay
```

CLI:

```bash
make run-cli
```

Without Spotify (sample data):

```bash
make run-cli-stub
```

Build:

```bash
make build
./bin/lyrify          # overlay (default)
./bin/lyrify --cli

make build-window
./bin/lyrify-window --window
# or: make run-window
```

Ubuntu package from the PPA (`resolute`, `stonking`):

```bash
sudo add-apt-repository ppa:alanjmrt94/ubuntu-tools
sudo apt update
sudo apt install lyrify
```

On Linux the overlay mimics **Firefox Picture-in-Picture / top view**: `UTILITY` window + `keep_above` + EWMH `_NET_WM_STATE_ABOVE`/`STICKY` on **XWayland** (`GDK_BACKEND=x11`). It stays visible when focusing other windows.

Lyrify **detects** the session (`wayland` / `x11`) and picks the backend itself; it **ignores** an inherited `GDK_BACKEND` (Cursor/VS Code set it to `wayland` and break stacking). Overrides: `LYRIFY_GDK_BACKEND=x11|wayland`, `LYRIFY_WAYLAND=1`, `LYRIFY_X11=1`. Technical notes: [`.cursor/docs/overlay-linux.md`](.cursor/docs/overlay-linux.md) (Spanish).

**Daemon + tray:** closing the overlay while Spotify is open sends it to the **status area**; without Spotify, it quits. It shows again when Spotify opens (MPRIS). D-Bus: `org.lyrify.Daemon`. Companion GNOME extension (always-on-top on Wayland; the icon stays on the app tray): [Lyrify on extensions.gnome.org](https://extensions.gnome.org/extension/12533/lyrify/) · source in [`extensions/gnome/lyrify@alanjmrt94.github.io`](extensions/gnome/lyrify@alanjmrt94.github.io/).

- By default only the **lyric line** is shown (compact gear and close).
- Gear → settings: lyric/background opacity (linkable), colors, font size, title mode, box size.
- Right-click the tray or dock icon: **Opciones** and **Salir**. On Windows the same menu is on the notification-area icon.
- Title + controls: never / on hover / always (also `--controls`).
- Config saved in `~/.config/lyrify/config.json`.
- **Auto** size: snapped to left edge → grows/shrinks on the right; right edge → on the left; otherwise centered resize.
- Drag with the left button (outside buttons) to move.

### GNOME extension (optional)

The extension is **optional**. Lyrics come from the Lyrify app, which you install separately (`~/.local/bin` or `/usr/bin`). On Ubuntu the app alone already reads Spotify over MPRIS, shows the overlay, and uses the tray.

What the extension adds:

- **Always-on-top** overlay on every workspace, more reliable on Wayland.
- Starts Lyrify when Spotify appears.
- Hides it when Spotify closes.
- The icon stays on the app tray.

Supports **GNOME Shell 45–51**. UUID: `lyrify@alanjmrt94.github.io`. License: GPL-2.0-or-later.

Recommended install: [https://extensions.gnome.org/extension/12533/lyrify/](https://extensions.gnome.org/extension/12533/lyrify/)

```bash
UUID=lyrify@alanjmrt94.github.io
mkdir -p ~/.local/share/gnome-shell/extensions/$UUID
cp -a extensions/gnome/$UUID/{metadata.json,extension.js,icon.png,LICENSE} \
  ~/.local/share/gnome-shell/extensions/$UUID/
gnome-extensions enable $UUID
# On Wayland: log out once the first time
make pack-gnome-ext   # zip for extensions.gnome.org
```

## Layout

```
Lyrify/
├── .cursor/              # Agent rules, technical docs, plans
├── cmd/lyrify/
├── internal/
│   ├── spotify/          # mpris | smtc | webapi | stub
│   ├── lyrics/
│   ├── translate/        # EN→ES (Google) + cache
│   ├── sync/
│   └── ui/{cli,overlay,window}/
├── extensions/gnome/     # Companion Shell extension
├── packaging/            # Ubuntu script, Windows NSIS/ZIP, debian (future)
├── frontend/
├── docs/
├── Makefile
├── README.md             # English
└── README-es.md          # Spanish
```

## Development

```bash
make tidy && make test && make build
```

- Code identifiers: **English** · Product UI / Spanish docs: **Spanish** (`README-es.md`) · Commits: Conventional Commits
- Cursor agents: rules in `.cursor/rules/`, docs in `.cursor/docs/`, plans in `.cursor/plans/`

## Roadmap (summary)

1. Ubuntu local close — done (extension needs logout to load)  
2. Windows smoke with Wine — done (SMTC not in Wine)  
3. Local `.deb`; install with `sudo apt install ./dist/deb/lyrify_1.0.1-1_amd64.deb`  
4. Publish v1.0.1 — GitHub Release and PPA; extension on [e.g.o](https://extensions.gnome.org/extension/12533/lyrify/)  
5. Wails unification, native Windows overlay, real Windows PC smoke  

## Contributors

- **Ideas & art:** [Laura Vedda](https://www.instagram.com/lau0796/)

## Donations

If this tool helps you, you can support the work here:

[https://cafecito.app/alanjmrt94](https://cafecito.app/alanjmrt94)

## Changelog

All versions, changes and fixes: **[CHANGELOG.md](CHANGELOG.md)**. Spanish notes: [CHANGELOG-es.md](CHANGELOG-es.md).

## License

The app is licensed under [PolyForm Noncommercial 1.0.0](LICENSE): you may use,
compile, modify and share for **noncommercial** purposes, always keeping the
original author notice. **Selling** this software (or works based on it) is
not allowed.

The GNOME Shell extension (`extensions/gnome/`) is licensed under
**GPL-2.0-or-later**, so it is compatible with GNOME Shell and
extensions.gnome.org.
