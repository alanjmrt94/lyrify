# Changelog

Spanish notes: [CHANGELOG-es.md](CHANGELOG-es.md).

All notable changes to Lyrify. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and SemVer.

## [1.0.2] — 2026-12-31

PPA packaging for Jammy and Noble. Not published yet.

### Changed
- The `jammy` and `noble` source includes Go 1.26.12 for amd64 and arm64, because those series do not ship Go 1.25.
- `resolute` and `stonking` still build with the distro `golang-go`.
- Catalog descriptions default to English (GNOME metadata, Debian control, `.desktop`, Wails/Windows). Spanish stays in `Comment[es]` / `Name[es]`.
- Release notes: English in `CHANGELOG.md`, Spanish in `CHANGELOG-es.md`.

## [1.0.1] — 2026-12-30

### Fixed
- Windows CI: the atomic-write test no longer requires Unix `0600` bits (`FileMode.Perm()` there usually looks like `0666`).
- CI: `setup-go` pinned to SHA. GitHub Release **v1.0.1** and PPA (`resolute`, `stonking`).

## [1.0.0] — 2026-12-30

Version: **1.0.0**. Published base: 0.10.1. Includes local work 0.10.2–0.10.9. GitHub tag `v1.0.0` and PPA (`resolute`, `stonking`).

### Added
- Overlay: **click-through** option (clicks pass to the window below; controlled from the tray or `--settings`).
- Optional **Web API** source (`--source=webapi`): token in `SPOTIFY_ACCESS_TOKEN` or `lyrify --spotify-login` with `SPOTIFY_CLIENT_ID` (OAuth PKCE). MPRIS/SMTC remain the default.
- Man page `lyrify(1)`.

### Fixed
- Config and caches: atomic write with a unique temp file, `0600` permissions.
- No longer looks up `lyrify-window` or `lyrify` on `PATH`.
- Background lyrics fetch: the 200 ms tick does not wait for LRCLIB.
- GNOME extension: always-on-top by WM_CLASS only; Ping/Show retry if the daemon is slow to start.
- SMTC: Spotify sessions only (`spotify.exe` / `SpotifyAB.SpotifyMusic`), not any id that contains “spotify”.
- Lyric offset unified to ±10000 ms in overlay and window.
- Windows tray icon in a unique temp file; real `isChildOf` in native settings.
- `install.sh`: quoted `Exec=`. `release.sh` builds from the archived tree and fails if there is no binary. `goversioninfo` pinned to v1.4.1.
- Overlay: checked `malloc`/`strdup`; `destroy` nulls GTK pointers. Wails window: the harmless Wayland `Gdk-CRITICAL` is silenced.

### Changed
- CI: `-race`, `lyrify-window` build. Linux binaries with `-buildmode=pie`. CI checkout pinned to SHA.
- `.gitignore` covers `SHA256SUMS`, `*.sha256` and `*.buildinfo`.
- Docs: lyric translation uses the unofficial Google endpoint; lyrics are sent to that service.

## [0.10.9] — 2026-12-28

Version: **+1 patch**. Base: 0.10.8. Unpublished.

### Changed
- Ubuntu docs: the conceptual range reaches **stonking**. The published PPA remains on `resolute`.
- README: UI language `auto|es|en`.

## [0.10.8] — 2026-12-28

Version: **+1 patch**. Base: 0.10.7. Unpublished.

### Changed
- CI: `permissions: contents: read` and checkout with `persist-credentials: false`.

## [0.10.7] — 2026-12-28

Version: **+1 patch**. Base: 0.10.6. Unpublished.

### Changed
- Go builds with `-trimpath` (CLI, overlay, window and Windows exe).

## [0.10.6] — 2026-12-28

Version: **+1 patch**. Base: 0.10.5. Unpublished.

### Changed
- `--quit` is a no-op outside Linux: Windows closes via tray/window.

## [0.10.5] — 2026-12-28

Version: **+1 patch**. Base: 0.10.4. Unpublished.

### Fixed
- Overlay visibility is read from an atomic flag; GTK is not queried from the D-Bus thread.

## [0.10.4] — 2026-12-28

Version: **+1 patch**. Base: 0.10.3. Unpublished.

### Fixed
- The D-Bus daemon only accepts Ping/Show/Hide/Quit/OpenSettings from the same UID.
- If the name is already taken, Show is requested only when the owner is the same user.

## [0.10.3] — 2026-12-28

Version: **+1 patch**. Base: 0.10.2. Unpublished.

### Fixed
- The Ubuntu GTK/X11/tray check looks at runtime `.so` files (`ldconfig` / multiarch paths), not `pkg-config` or `-dev` packages.

## [0.10.2] — 2026-12-28

Version: **+1 patch** (metadata and CI). Base: 0.10.1. Unpublished.

### Fixed
- Maintainer email in LICENSE, README, Debian packaging and `version.go`: `alanjmartinez94`.

### Changed
- CI: docs sanitizer job. Local PPA/deb helpers and ISOs stay out of the public tree.
- README: Launchpad/PPA link and donations.

## [0.10.1] — 2026-12-27

Version: **+2 minor** (icon menu on Linux/GNOME and Windows tray) and **+1 patch** (the GNOME menu was not visible with the glib backend). Base: 0.8.19.

### Added
- Right-click on the app icon (tray or dock) and on the GNOME extension icon: menu with **Settings** and **Quit**. Settings opens the same dialog as the overlay gear.
- Windows: system tray icon; right-click opens **Settings** and **Quit**.

### Fixed
- Tray on GNOME: uses Ayatana AppIndicator3 (`dbusmenu`) so the icon menu is visible. The glib backend exports `org.gtk.Menus` and AppIndicators do not show it.

## [0.8.19] — 2026-12-27

Version: **+3 patch** (fixes). Base: 0.8.16.

### Fixed
- Overlay, window and CLI: lyric notices (`No lyrics for this track`, load/translate errors) start with a capital letter. Documented in `docs/lyrics.md`.
- PPA: the Launchpad build uses `golang-go`, `vendor` modules and a writable Go cache in sbuild.
- PPA: `lyrify-window` is built with the same tray backend as `lyrify` (`tray_glib` on Ubuntu 25.10+).

### Changed
- GNOME extension: the description states that it is optional, that the app is required, and what it adds (always-on-top on Wayland, show/hide with Spotify). The same text is in the README and Ubuntu docs.

## [0.8.16] — 2026-12-27

Version: **+1 minor** (`lyrify-window` in the `.deb`) and **+16 patch** (fixes). Base: 0.7.0.

### Added
- The Debian package also installs `lyrify-window` (Wails window mode).

### Fixed
- Overlay and CLI stay alive if LRCLIB or MPRIS fail transiently (previously a network error closed the app).
- If there are no lyrics, the engine no longer clears the error message (the UI is not left on `—` without explanation).
- The Wails window shows unsynced lyrics.
- The CLI prints the full static block.
- On Windows, `lyrify.exe` with no flags opens the CLI/SMTC (the GTK overlay remains Linux-only).
- SMTC: COM sessions are released on every poll.
- SMTC: position is interpolated with `LastUpdatedTime`.
- MPRIS: metadata is re-read about every 1 s, not only `Position`.
- MPRIS: if D-Bus signals fail, the watcher is retried.
- LRCLIB: search fallback picks by duration among results that have lyrics.
- LRCLIB: no longer clips tracks longer than one hour to 3600 s.
- `config.json` is saved atomically.
- SIGTERM closes overlay and CLI.
- Translation User-Agent uses the current version.
- The GNOME extension launches `~/.local/bin/lyrify` or `/usr/bin/lyrify` with `--overlay`.
- GNOME extension: `disable()` also disconnects window `unmanaged` signals.

### Changed
- GNOME extension: UUID `lyrify@alanjmrt94.github.io`, license **GPL-2.0-or-later**, metadata ready for extensions.gnome.org and zip without `README.md`.
- Docs and plans: GNOME Shell **45–51**. The e.g.o zip is uploaded by the author by hand.

## [0.7.0] — 2026-12-27

### Added
- UI language `auto|es|en` (default **`auto`**): follows the OS locale (Linux: `LC_ALL`/`LANG`; Windows: `GetUserPreferredUILanguages`). If the OS is not es/en, English. Combo in overlay and window: “Autodetect system”.
- On-disk LRCLIB lyrics cache by TrackID (`~/.cache/lyrify/lyrics/`).
- MPRIS: `PropertiesChanged` / `Seeked` signals and position interpolation (`Position` refresh ~1 s).

### Fixed
- SMTC: WinRT errors show the HRESULT (`0x80040154`) instead of `FormatMessage failed…`.
- LRCLIB User-Agent uses the current version (`Lyrify v…`).
- CI: Go **1.25.x**, aligned with `go.mod`.

### Changed
- `.deb` install docs: if `$HOME` is `750`, copying the package to `/tmp` avoids the `_apt` warning.
- Tray and GNOME extension icon: mark with a green circle (`icon.png`), matching the applications menu.
- Tray: larger circle (less margin) and black glyph so it reads on green. The GNOME panel uses the same crop, a bit larger.
- A single panel icon: the GNOME extension no longer adds another indicator (the app tray remains). The black tray glyph no longer paints the green circle highlight black.

## [0.6.1] — 2026-12-27

### Added
- Local Debian package (`make deb` → `dist/deb/lyrify_0.6.1-1_amd64.deb`): binary, hicolor icons and `.desktop`. No PPA.

### Changed
- Local close-out 2026-12-26: Ubuntu smoke (CLI/overlay/tray/window/`make install`) and Windows smoke with Wine (exe/CLI stub/ZIP/NSIS). SMTC is not available under Wine. Remote publication waits for explicit confirmation (there is no remote today).
- Install defaults: lyrics 25 px, `#E7FF00` / `#4B006B`, opacities 100/45, title never, auto box (fixed 260×36), auto tray, original lyrics, 350 ms offset, UI English (OS autodetect in Q1). Does not overwrite an existing `config.json`.

## [0.6.0] — 2026-10-11

### Added
- **Dedicated window** mode (Wails): `--window` / `make build-window` / `make run-window`.
  - prev / play-pause / next controls and F9–F11 / Space / arrow shortcuts.
  - Settings (lyric and UI language, offset, font size, multiline).
  - Hover corner: **文A** (autotranslate) and **⚙**, aligned with the overlay.
  - Width and height auto-fit to the text (single line by default).
  - Launch overlay from the window and window from the overlay.
  - Doc: [`docs/window.md`](docs/window.md).
- **SMTC** playback on Windows via WinRT (no CGO); smoke on a real machine pending.
- Shared `multiline` preference (default off) for overlay + window.
- Live lyric-size preview in overlay and window.

### Changed
- License: from MIT to [PolyForm Noncommercial 1.0.0](LICENSE) (use/modify with attribution; no commercial sale).
- Overlay: corner icons in `GtkOverlay` (they do not shift the lyrics); no-background style.
- Overlay: tighter margins and vertically centered lyrics.
- Linux tray: icon embedded in AppIndicator backends (`LYRIFY_TRAY_ICON`).
- README / project status updated (Wails window ready; SMTC implemented).

### Fixed
- Window: auto-fit no longer uses the viewport width (it was leftover or clipped the lyrics).
- `make run-window`: build with `wails,production` tags (Wails `dev` tag intercepted flags).

## [0.5.0] — 2026-10-11

### Added
- Final icon set (app, light/dark tray, GitHub) regenerable with `make icons`.
- Windows **NSIS** installer + portable ZIP (`make dist-windows`).
- Ubuntu install script (`make install` / `packaging/ubuntu/install.sh`): binary, hicolor, menu.
- Idea and art credit: [Laura Vedda](https://www.instagram.com/lau0796/).

### Changed
- `.desktop` uses `Icon=lyrify` (hicolor theme icons).
- Packaging documentation unified in `packaging/README.md` (`.deb`/Launchpad pending).

### Fixed
- `overlay.ErrAlreadyRunning` available outside Linux (Windows build).

## [0.4.0] — 2026-10-11

### Added
- GitHub Actions CI (Linux overlay + basic Windows tests).
- Windows metadata (`packaging/windows`) + Authenticode signing notes.
- `packaging/release.sh` (tarball + sha256 + optional GPG) and Debian/Launchpad scaffold.

## [0.3.1] — 2026-10-11

### Added
- Icons in `assets/` (+ `make icons`) and embedded for the tray.

## [0.3.0] — 2026-10-11

### Added
- Ubuntu dependency check (focal→resolute) at startup.
- Dialog + notice on the System tab; option not to show non-critical notices.
- Doc `docs/ubuntu.md`.

## [0.2.1] — 2026-10-11

### Added
- Tabbed settings: Appearance, Position, Lyrics, System.
- UI language es/en.
- “Report a bug” button (GitHub issue + mailto).

## [0.2.0] — 2026-10-11

### Added
- Lyric offset (`lyricsOffsetMs`) to advance/delay sync.
- Translation to es / en / zh / it / fr / de (Google + per-language cache).
- CJK segments inside Latin lines are translated separately.

## [0.1.1] — 2026-10-11

### Fixed
- The overlay no longer “drops” on mouse hover or line change (anchored by the top).
- With the tray disabled (or `none` backend), closing the overlay ends the process.

### Added
- Last overlay position is saved and restored (`posX` / `posY` / `userPlaced`).

## [0.1.0] — 2026-10-11

### Added
- Go project skeleton + Linux GTK overlay + CLI.
- MPRIS playback (desktop Spotify) and lyrics via LRCLIB.
- D-Bus daemon, tray (Ayatana/glib) and companion GNOME extension.
- EN→ES translation (Google Translate + local cache).
- Config in `~/.config/lyrify/config.json`.
- Versioning (`VERSION`, `--version`) and author `alanjmrt94`.

[1.0.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v1.0.1
[1.0.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v1.0.0
[0.10.9]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.9
[0.10.8]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.8
[0.10.7]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.7
[0.10.6]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.6
[0.10.5]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.5
[0.10.4]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.4
[0.10.3]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.3
[0.10.2]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.2
[0.10.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.10.1
[0.8.19]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.8.19
[0.8.16]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.8.16
[0.7.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.7.0
[0.6.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.6.1
[0.6.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.6.0
[0.5.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.5.0
[0.4.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.4.0
[0.3.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.3.1
[0.3.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.3.0
[0.2.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.2.1
[0.2.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.2.0
[0.1.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.1.1
[0.1.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.1.0
