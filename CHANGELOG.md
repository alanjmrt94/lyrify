# Changelog

Todas las notas de versión relevantes de Lyrify. El formato sigue [Keep a Changelog](https://keepachangelog.com/es/1.1.0/) y SemVer.

## [Unreleased]

### Cambiado
- Licencia: de MIT a [PolyForm Noncommercial 1.0.0](LICENSE) (uso/modificación con atribución; sin venta comercial).

## [0.5.0] — 2026-10-11

### Añadido
- Set de iconos finales (app, tray claro/oscuro, GitHub) regenerable con `make icons`.
- Instalador Windows **NSIS** + ZIP portable (`make dist-windows`).
- Script de instalación Ubuntu (`make install` / `packaging/ubuntu/install.sh`): binario, hicolor, menú.
- Crédito de ideas y artístico: [Laura Vedda](https://www.instagram.com/lau0796/).

### Cambiado
- `.desktop` usa `Icon=lyrify` (iconos en tema hicolor).
- Documentación de empaquetado unificada en `packaging/README.md` (`.deb`/Launchpad pendientes).

### Corregido
- `overlay.ErrAlreadyRunning` disponible fuera de Linux (build Windows).

## [0.4.0] — 2026-10-11

### Añadido
- CI GitHub Actions (Linux overlay + tests Windows básicos).
- Metadata Windows (`packaging/windows`) + notas de firma Authenticode.
- `packaging/release.sh` (tarball + sha256 + GPG opcional) y scaffold Debian/Launchpad.

## [0.3.1] — 2026-10-11

### Añadido
- Iconos en `assets/` (+ `make icons`) y embebidos para la bandeja.

## [0.3.0] — 2026-10-11

### Añadido
- Chequeo de dependencias Ubuntu (focal→resolute) al arranque.
- Diálogo + aviso en pestaña Sistema; opción de no mostrar avisos no críticos.
- Doc `docs/ubuntu.md`.

## [0.2.1] — 2026-10-11

### Añadido
- Ajustes en pestañas: Apariencia, Posición, Letras, Sistema.
- Idioma de interfaz es/en.
- Botón «Reportar un error» (GitHub issue + mailto).

## [0.2.0] — 2026-10-11

### Añadido
- Desfase de letra (`lyricsOffsetMs`) para adelantar/atrasar el sync.
- Traducción a es / en / zh / it / fr / de (Google + cache por idioma).
- Segmentos CJK dentro de líneas latinas se traducen aparte.

## [0.1.1] — 2026-10-11

### Corregido
- El overlay ya no “baja” al pasar el mouse o al cambiar la línea (ancla por el tope).
- Con bandeja desactivada (o backend `none`), cerrar el overlay termina el proceso.

### Añadido
- Se guarda y restaura la última posición del overlay (`posX` / `posY` / `userPlaced`).

## [0.1.0] — 2026-10-11

### Añadido
- Esqueleto del proyecto Go + overlay GTK Linux + CLI.
- Playback MPRIS (Spotify escritorio) y letras vía LRCLIB.
- Daemon D-Bus, bandeja (Ayatana/glib) y extensión GNOME companion.
- Traducción EN→ES (Google Translate + cache local).
- Config en `~/.config/lyrify/config.json`.
- Versionado (`VERSION`, `--version`) y autor `alanjmrt94`.

[0.5.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.5.0
[0.4.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.4.0
[0.3.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.3.1
[0.3.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.3.0
[0.2.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.2.1
[0.2.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.2.0
[0.1.1]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.1.1
[0.1.0]: https://github.com/alanjmrt94/lyrify/releases/tag/v0.1.0
