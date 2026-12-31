# Changelog

Notas en inglés: [CHANGELOG.md](CHANGELOG.md).

Todas las notas de versión relevantes de Lyrify. El formato sigue [Keep a Changelog](https://keepachangelog.com/es/1.1.0/) y SemVer.

## [1.0.2] — 2026-12-31

Empaquetado PPA para Jammy y Noble. Todavía no publicado.

### Cambiado
- El source de `jammy` y `noble` incluye Go 1.26.12 para amd64 y arm64, porque esas series no traen Go 1.25.
- `resolute` y `stonking` siguen compilando con el `golang-go` de la distro.
- Las descripciones de catálogo quedan en inglés por defecto (metadata de GNOME, control Debian, `.desktop`, Wails/Windows). El español va en `Comment[es]` / `Name[es]`.
- Notas de versión: inglés en `CHANGELOG.md`, español en `CHANGELOG-es.md`.

## [1.0.1] — 2026-12-30

### Corregido
- CI Windows: el test de escritura atómica ya no exige bits Unix `0600` (`FileMode.Perm()` ahí suele verse `0666`).
- CI: `setup-go` pineado a SHA. GitHub Release **v1.0.1** y PPA (`resolute`, `stonking`).

## [1.0.0] — 2026-12-30

Versión: **1.0.0**. Base publicada: 0.10.1. Incluye el trabajo local 0.10.2–0.10.9. GitHub tag `v1.0.0` y PPA (`resolute`, `stonking`).

### Añadido
- Overlay: opción **click-through** (los clics pasan a la ventana de abajo; se controla desde bandeja o `--settings`).
- Fuente opcional **Web API** (`--source=webapi`): token en `SPOTIFY_ACCESS_TOKEN` o `lyrify --spotify-login` con `SPOTIFY_CLIENT_ID` (OAuth PKCE). MPRIS/SMTC siguen siendo el default.
- Man page `lyrify(1)`.

### Corregido
- Config y cachés: escritura atómica con temporal único, permisos `0600`.
- Ya no se busca `lyrify-window` ni `lyrify` en `PATH`.
- Fetch de letras en segundo plano: el tick de 200 ms no espera a LRCLIB.
- Extensión GNOME: always-on-top solo por WM_CLASS; reintento Ping/Show si el daemon tarda en arrancar.
- SMTC: solo sesiones Spotify (`spotify.exe` / `SpotifyAB.SpotifyMusic`), no cualquier id que contenga «spotify».
- Offset de letra unificado a ±10000 ms en overlay y ventana.
- Icono de bandeja Windows en temporal único; `isChildOf` real en ajustes nativos.
- `install.sh`: `Exec=` entre comillas. `release.sh` construye desde el árbol archivado y falla si no hay binario. `goversioninfo` pineado a v1.4.1.
- Overlay: `malloc`/`strdup` chequeados; `destroy` anula punteros GTK. Ventana Wails: se silencia el `Gdk-CRITICAL` inocuo en Wayland.

### Cambiado
- CI: `-race`, build de `lyrify-window`. Binarios Linux con `-buildmode=pie`. Checkout de CI pineado a SHA.
- `.gitignore` cubre `SHA256SUMS`, `*.sha256` y `*.buildinfo`.
- Docs: traducción de letras usa el endpoint no oficial de Google; las letras salen a ese servicio.

## [0.10.9] — 2026-12-28

Versión: **+1 patch**. Base: 0.10.8. Sin publicar.

### Cambiado
- Docs Ubuntu: el rango conceptual llega a **stonking**. El PPA publicado sigue en `resolute`.
- README: idioma de UI `auto|es|en`.

## [0.10.8] — 2026-12-28

Versión: **+1 patch**. Base: 0.10.7. Sin publicar.

### Cambiado
- CI: `permissions: contents: read` y checkout con `persist-credentials: false`.

## [0.10.7] — 2026-12-28

Versión: **+1 patch**. Base: 0.10.6. Sin publicar.

### Cambiado
- Builds Go con `-trimpath` (CLI, overlay, ventana y exe de Windows).

## [0.10.6] — 2026-12-28

Versión: **+1 patch**. Base: 0.10.5. Sin publicar.

### Cambiado
- `--quit` fuera de Linux es no-op: Windows cierra por bandeja/ventana.

## [0.10.5] — 2026-12-28

Versión: **+1 patch**. Base: 0.10.4. Sin publicar.

### Corregido
- La visibilidad del overlay se lee de un flag atómico; no se consulta GTK desde el hilo D-Bus.

## [0.10.4] — 2026-12-28

Versión: **+1 patch**. Base: 0.10.3. Sin publicar.

### Corregido
- El daemon D-Bus solo acepta Ping/Show/Hide/Quit/OpenSettings del mismo UID.
- Si el nombre ya está tomado, solo pide Show cuando el dueño es el mismo usuario.

## [0.10.3] — 2026-12-28

Versión: **+1 patch**. Base: 0.10.2. Sin publicar.

### Corregido
- El chequeo Ubuntu de GTK/X11/bandeja mira las `.so` de runtime (`ldconfig` / rutas multiarch), no `pkg-config` ni paquetes `-dev`.

## [0.10.2] — 2026-12-28

Versión: **+1 patch** (metadata y CI). Base: 0.10.1. Sin publicar.

### Corregido
- Email del mantenedor en LICENSE, README, packaging Debian y `version.go`: `alanjmartinez94`.

### Cambiado
- CI: job de sanitizer de docs. Helpers locales de PPA/deb e ISOs quedan fuera del árbol público.
- README: enlace a Launchpad/PPA y donaciones.

## [0.10.1] — 2026-12-27

Versión: **+2 minor** (menú de icono en Linux/GNOME y bandeja Windows) y **+1 patch** (el menú de GNOME no se veía con el backend glib). Base: 0.8.19.

### Añadido
- Clic derecho en el icono de la app (bandeja o dock) y en el icono de la extensión GNOME: menú con **Settings** y **Salir**. Settings abre el mismo diálogo del engranaje del overlay.
- Windows: icono en la bandeja del sistema; clic derecho abre **Settings** y **Salir**.

### Corregido
- Bandeja en GNOME: se usa Ayatana AppIndicator3 (`dbusmenu`) para que el menú del icono se vea. El backend glib exporta `org.gtk.Menus` y AppIndicators no lo muestra.

## [0.8.19] — 2026-12-27

Versión: **+3 patch** (correcciones). Base: 0.8.16.

### Corregido
- Overlay, ventana y CLI: los avisos de letras (`Sin letras para este tema`, errores de carga/traducción) empiezan con mayúscula. Documentado en `docs/lyrics.md`.
- PPA: el build de Launchpad usa `golang-go`, módulos `vendor` y cache Go escribible en sbuild.
- PPA: `lyrify-window` se compila con el mismo backend de bandeja que `lyrify` (`tray_glib` en Ubuntu 25.10+).

### Cambiado
- Extensión GNOME: la descripción aclara que es opcional, que hace falta la app y qué aporta (always-on-top en Wayland, abrir/ocultar con Spotify). Lo mismo queda en README y docs de Ubuntu.

## [0.8.16] — 2026-12-27

Versión: **+1 minor** (`lyrify-window` en el `.deb`) y **+16 patch** (correcciones). Base: 0.7.0.

### Añadido
- El paquete Debian instala también `lyrify-window` (modo ventana Wails).

### Corregido
- El overlay y el CLI siguen vivos si LRCLIB o MPRIS fallan de forma transitoria (antes un error de red cerraba la app).
- Si no hay letras, el motor ya no borra el mensaje de error (la UI no queda en `—` sin explicación).
- La ventana Wails muestra letras no sincronizadas.
- El CLI imprime el bloque estático completo.
- En Windows, `lyrify.exe` sin flags abre el CLI/SMTC (el overlay GTK sigue siendo solo Linux).
- SMTC: se liberan las sesiones COM en cada poll.
- SMTC: la posición se interpola con `LastUpdatedTime`.
- MPRIS: cada ~1 s se relee metadata, no solo `Position`.
- MPRIS: si fallan las señales D-Bus se reintenta el watcher.
- LRCLIB: el fallback de búsqueda elige por duración entre resultados con letra.
- LRCLIB: ya no recorta a 3600 s los temas de más de una hora.
- `config.json` se guarda de forma atómica.
- SIGTERM cierra overlay y CLI.
- User-Agent de traducción usa la versión actual.
- La extensión GNOME lanza `~/.local/bin/lyrify` o `/usr/bin/lyrify` con `--overlay`.
- Extensión GNOME: `disable()` desconecta también las señales `unmanaged` de las ventanas.

### Cambiado
- Extensión GNOME: UUID `lyrify@alanjmrt94.github.io`, licencia **GPL-2.0-or-later**, metadata lista para extensions.gnome.org y zip sin `README.md`.
- Docs y planes: GNOME Shell **45–51**. El zip de e.g.o lo sube el autor a mano.

## [0.7.0] — 2026-12-27

### Añadido
- Idioma de interfaz `auto|es|en` (default **`auto`**): sigue el locale del SO (Linux: `LC_ALL`/`LANG`; Windows: `GetUserPreferredUILanguages`). Si el SO no es es/en, inglés. Combo en overlay y ventana: «Autodetectar sistema».
- Caché en disco de letras LRCLIB por TrackID (`~/.cache/lyrify/lyrics/`).
- MPRIS: señales `PropertiesChanged` / `Seeked` e interpolación de posición (refresco de `Position` ~1 s).

### Corregido
- SMTC: los errores WinRT muestran el HRESULT (`0x80040154`) en vez de `FormatMessage failed…`.
- User-Agent de LRCLIB usa la versión actual (`Lyrify v…`).
- CI: Go **1.25.x**, alineado con `go.mod`.

### Cambiado
- Docs de instalación `.deb`: si `$HOME` es `750`, copiar el paquete a `/tmp` evita el aviso `_apt`.
- Icono de bandeja y de la extensión GNOME: marca con círculo verde (`icon.png`), igual que el menú de aplicaciones.
- Bandeja: círculo más grande (menos margen) y glifo negro para que se lea sobre el verde. El panel GNOME usa el mismo recorte, un poco más grande.
- Un solo icono en el panel: la extensión GNOME ya no agrega otro indicador (queda la bandeja de la app). El glifo negro de la bandeja ya no pinta de negro el brillo del círculo verde.

## [0.6.1] — 2026-12-27

### Añadido
- Paquete Debian local (`make deb` → `dist/deb/lyrify_0.6.1-1_amd64.deb`): binario, iconos hicolor y `.desktop`. Sin PPA.

### Cambiado
- Cierre local 2026-12-26: smoke Ubuntu (CLI/overlay/tray/ventana/`make install`) y smoke Windows con Wine (exe/CLI stub/ZIP/NSIS). SMTC no está disponible bajo Wine. Publicación remota queda para confirmación explícita (hoy no hay remoto).
- Defaults de instalación: letra 25 px, `#E7FF00` / `#4B006B`, opacidades 100/45, título nunca, recuadro auto (fijo 260×36), bandeja auto, letra original, desfase 350 ms, UI English (autodetectar SO en Q1). No pisa un `config.json` ya guardado.

## [0.6.0] — 2026-10-11

### Añadido
- Modo **ventana dedicada** (Wails): `--window` / `make build-window` / `make run-window`.
  - Controles prev / play-pause / next y atajos F9–F11 / Space / flechas.
  - Ajustes (idioma de letra e interfaz, desfase, tamaño de fuente, multilínea).
  - Esquina al hover: **文A** (autotraducir) y **⚙**, alineados al overlay.
  - Autoajuste de ancho y alto al texto (línea única por defecto).
  - Lanzar overlay desde la ventana y ventana desde el overlay.
  - Doc: [`docs/window.md`](docs/window.md).
- Playback **SMTC** en Windows vía WinRT (sin CGO); smoke en máquina real pendiente.
- Preferencia `multiline` (default off) compartida overlay + ventana.
- Preview en vivo del tamaño de letra en overlay y ventana.

### Cambiado
- Licencia: de MIT a [PolyForm Noncommercial 1.0.0](LICENSE) (uso/modificación con atribución; sin venta comercial).
- Overlay: iconos de esquina en `GtkOverlay` (no desplazan la letra); estilo sin fondo.
- Overlay: márgenes más justos y letra centrada en vertical.
- Tray Linux: icono embebido en backends AppIndicator (`LYRIFY_TRAY_ICON`).
- README / estado del proyecto actualizados (ventana Wails lista; SMTC implementado).

### Corregido
- Ventana: el autoajuste ya no usa el ancho del viewport (quedaba sobrada o cortaba la letra).
- `make run-window`: build con tags `wails,production` (el tag `dev` de Wails interceptaba flags).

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
