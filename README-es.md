# Lyrify

<small>por [alanjmrt94](https://github.com/alanjmrt94) &lt;alanjmartinez94@gmail.com&gt; · Launchpad: [~alanjmrt94](https://launchpad.net/~alanjmrt94) · PPA: [ubuntu-tools](https://launchpad.net/~alanjmrt94/+archive/ubuntu/ubuntu-tools) · <a href="README.md"><img src="https://flagcdn.com/w20/us.png" width="20" alt="Read in English" /> Read in English</a></small>

Aplicación de escritorio de **código público** que captura lo que se reproduce en Spotify y muestra las **letras en tiempo real**, línea por línea, con el mínimo impacto en el sistema.

**Versión:** 1.0.2 — empaquetado PPA para Jammy/Noble con Go incluido, y descripciones de catálogo en inglés. Todavía no publicado. La última publicada es 1.0.1.

Optimizada para **Ubuntu (Linux)** y **Windows**. Escrita en **Go** (binarios nativos) con UI desktop vía **Wails**.

![Overlay de Lyrify sobre Spotify en Ubuntu](assets/screenshots/sample-ubuntu.png)

*Overlay de Lyrify encima de Spotify en Ubuntu.*

## Concepto

Lyrify detecta la canción y el segundo exacto de reproducción en Spotify, obtiene letras sincronizadas y las desplaza de forma fluida. Puede vivir como overlay sobre juegos u otras apps, como ventana dedicada, o como cliente en terminal.

## Características

- **Sincronización exacta** — alinea la letra con el progreso real de la pista.
- **Multiplataforma** — Ubuntu (GNOME y similares) y Windows.
- **Código público** — se puede usar, compilar y modificar con atribución (uso no comercial).
- **Ligera** — Go compilado a binario; sin Electron.
- **Tres modos** — overlay, ventana o CLI.

## Fuentes de reproducción

| Prioridad | Fuente | Cuándo |
|-----------|--------|--------|
| 1 | **MPRIS** (D-Bus) | Ubuntu — Spotify de escritorio *(MVP)* |
| 2 | **SMTC** | Windows — sesión multimedia local |
| 3 | **Web API** | Opcional — Spotify Connect / otro dispositivo |

En Linux no hace falta OAuth para el caso normal: se lee el cliente local, igual que extensiones GNOME basadas en MPRIS ([ejemplo de patrón](https://github.com/Sonath21/spotify-controls)).

Más detalle: [`docs/playback-sources.md`](docs/playback-sources.md).

## Modos de interfaz

| Modo | Flag | Descripción |
|------|------|-------------|
| Overlay flotante | *(default)* / `--overlay` | Always-on-top, sin bordes, sobre otras ventanas |
| Terminal (CLI) | `--cli` | Letras en consola |
| Ventana dedicada | `--window` | Wails: letra, controles, ajustes ([`docs/window.md`](docs/window.md)) |

- Playback: `--source=auto|mpris|smtc|webapi|stub`
- Letras: `--lyrics=auto|lrclib|stub` (`auto` = LRCLIB)
- Idioma: `--lyrics-lang=original|es` (también en ajustes del overlay; EN→ES con Google Translate + cache)
- Idioma de la UI: español e inglés. Default `auto` (locale del SO; si no es ES/EN → inglés). Combo en overlay y ventana: «Autodetectar sistema».

Las letras **no** vienen de Spotify Premium ni de Beautiful Lyrics. Ver [`docs/lyrics.md`](docs/lyrics.md). Si LRCLIB no tiene el tema, el overlay y la ventana muestran **Sin letras para este tema**.

## Stack

- **Go** — núcleo, sincronización y CLI
- **GTK3 (Linux)** — overlay always-on-top
- Frontend/`Wails` — ventana dedicada (`make build-window`)

## Estado del proyecto

- [x] Estructura de módulos y entrypoint
- [x] Stubs de Spotify/letras + motor de sync + CLI
- [x] Factory de fuentes (MPRIS / SMTC / Web API) y docs en `.cursor/`
- [x] Cliente MPRIS real (Ubuntu) — lee tema/posición del Spotify de escritorio
- [x] Letras reales vía **LRCLIB** (sin extensión Spicetify)
- [x] Overlay always-on-top en Linux (GTK)
- [x] Daemon/tray + D-Bus + extensión GNOME Shell — compatible con GNOME Shell **45–51**; [extensions.gnome.org/extension/12533/lyrify](https://extensions.gnome.org/extension/12533/lyrify/)
- [-] Cliente SMTC (Windows) — WinRT listo; smoke Wine: exe/CLI/ZIP/NSIS OK, SMTC no está en Wine; PC Windows real más adelante
- [x] Ventana dedicada Wails (`--window`) — controles, i18n, ajustes, autoajuste
- [x] `.deb` local — empaquetado listo (`make deb`)
- [x] Web API opcional (`--source=webapi`, `--spotify-login`)
- [x] Publicar v1.0.1 — GitHub Release y PPA (`resolute`, `stonking`)
- [x] Extensión en [extensions.gnome.org/extension/12533/lyrify](https://extensions.gnome.org/extension/12533/lyrify/)

Planes: [`.cursor/plans/roadmap.md`](.cursor/plans/roadmap.md) · cierre: [`.cursor/plans/10-cierre-local.md`](.cursor/plans/10-cierre-local.md).

## Requisitos

- Go 1.25+
- Ubuntu: Spotify de escritorio (para MPRIS) + tools de build habituales
- Dependencias de build del overlay: GTK3, X11 y una lib de bandeja (auto con `make build`):
  - Ubuntu **21.04+**: `libayatana-appindicator3-dev` (preferido: GNOME lee `dbusmenu`)
  - Ubuntu **20.04**: `libappindicator3-dev`
  - Fallback: `libayatana-appindicator-glib-dev` (`TRAY=glib`; el menú de GNOME no aparece)
  - Forzar: `make build TRAY=ayatana3|glib|legacy|none`
- Ventana Wails: `libgtk-3-dev` + `libwebkit2gtk-4.1-dev` (o 4.0) → `make build-window`
- Web API (opcional, más adelante): app en [Spotify Developer](https://developer.spotify.com/)

## Inicio rápido

Con Spotify de escritorio abierto en Ubuntu — overlay siempre visible:

```bash
cd Lyrify
make run
# o: go run ./cmd/lyrify --overlay
```

CLI:

```bash
make run-cli
```

Sin Spotify (datos de ejemplo):

```bash
make run-cli-stub
```

Compilar:

```bash
make build
./bin/lyrify          # overlay (default)
./bin/lyrify --cli

make build-window
./bin/lyrify-window --window
# o: make run-window
```

Paquete Ubuntu desde el PPA (`resolute`, `stonking`):

```bash
sudo add-apt-repository ppa:alanjmrt94/ubuntu-tools
sudo apt update
sudo apt install lyrify
```

En Linux el overlay imita el **Picture-in-Picture / top-view de Firefox**: ventana `UTILITY` + `keep_above` + EWMH `_NET_WM_STATE_ABOVE`/`STICKY` sobre **XWayland** (`GDK_BACKEND=x11`). Así sigue visible al clickear otras ventanas.

Lyrify **detecta** la sesión (`wayland` / `x11`) y elige el backend solo; **ignora** un `GDK_BACKEND` heredado (Cursor/VS Code lo fijan a `wayland` y rompen el apilado). Overrides: `LYRIFY_GDK_BACKEND=x11|wayland`, `LYRIFY_WAYLAND=1`, `LYRIFY_X11=1`. Detalle técnico: [`.cursor/docs/overlay-linux.md`](.cursor/docs/overlay-linux.md).

**Daemon + tray:** al cerrar el overlay con Spotify abierto va al **área de estado**; sin Spotify, sale. Se muestra al abrir Spotify (MPRIS). D-Bus: `org.lyrify.Daemon`. Extensión GNOME companion (always-on-top en Wayland; el icono queda en la bandeja): [Lyrify en extensions.gnome.org](https://extensions.gnome.org/extension/12533/lyrify/) · código en [`extensions/gnome/lyrify@alanjmrt94.github.io`](extensions/gnome/lyrify@alanjmrt94.github.io/).

- Por defecto solo se ve la **letra** (engranaje y cerrar compactos).
- Click en el engranaje → menú: opacidad letra/fondo (vinculables), colores, tamaño de letra, título, tamaño del recuadro, idioma de letra (original / español).
- Clic derecho en el icono de la bandeja o del dock: **Opciones** y **Salir**. En Windows el mismo menú está en el icono del área de notificación.
- Título + controles: nunca / al hover / siempre (también `--controls`).
- Config guardada en `~/.config/lyrify/config.json`.
- Tamaño **auto**: pegado al borde izquierdo → crece/encoge por la derecha; pegado al derecho → por la izquierda; en cualquier otra posición → reajuste centrado.
- Arrastrá con el botón izquierdo (fuera de botones) para mover.

### Extensión GNOME (opcional)

La extensión es **opcional**. Las letras las muestra la app Lyrify, que hay que instalar igual (`~/.local/bin` o `/usr/bin`). En Ubuntu la app sola ya lee Spotify por MPRIS, muestra el overlay y usa la bandeja.

Ventajas de la extensión:

- Overlay **siempre encima** y en todos los escritorios, más firme en Wayland.
- Abre Lyrify cuando aparece Spotify.
- Lo oculta al cerrar Spotify.
- El icono queda en la bandeja de la app.

Compatible con **GNOME Shell 45–51**. UUID: `lyrify@alanjmrt94.github.io`. Licencia GPL-2.0-or-later.

Instalación recomendada: [https://extensions.gnome.org/extension/12533/lyrify/](https://extensions.gnome.org/extension/12533/lyrify/)

```bash
UUID=lyrify@alanjmrt94.github.io
mkdir -p ~/.local/share/gnome-shell/extensions/$UUID
cp -a extensions/gnome/$UUID/{metadata.json,extension.js,icon.png,LICENSE} \
  ~/.local/share/gnome-shell/extensions/$UUID/
gnome-extensions enable $UUID
# En Wayland: cerrar sesión la primera vez
make pack-gnome-ext   # zip para extensions.gnome.org
```

## Estructura

```
Lyrify/
├── .cursor/              # Reglas, docs técnicas, planes
├── cmd/lyrify/
├── internal/
│   ├── spotify/          # mpris | smtc | webapi | stub
│   ├── lyrics/
│   ├── translate/        # EN→ES (Google) + cache

│   ├── sync/
│   └── ui/{cli,overlay,window}/
├── extensions/gnome/     # Extensión Shell companion
├── packaging/            # Ubuntu script, Windows NSIS/ZIP, debian (futuro)
├── frontend/
├── docs/
├── Makefile
├── README.md             # English
└── README-es.md          # Español
```

## Desarrollo

```bash
make tidy && make test && make build
```

- Código: **inglés** · UI/docs de producto: **español** (este archivo) · Commits: Conventional Commits
- Agentes Cursor: reglas en `.cursor/rules/`, docs en `.cursor/docs/`, planes en `.cursor/plans/`

## Roadmap (resumen)

1. Cierre Ubuntu local — hecho (la extensión pide logout para cargarse)  
2. Smoke Windows con Wine — hecho (SMTC no está en Wine)  
3. `.deb` local; instalar con `sudo apt install ./dist/deb/lyrify_1.0.1-1_amd64.deb`  
4. Publicar v1.0.1 — GitHub Release y PPA; extensión en [e.g.o](https://extensions.gnome.org/extension/12533/lyrify/)  
5. Unificación Wails, overlay nativo Windows, smoke en PC Windows real  

## Contribuidores

- **Ideas y artístico:** [Laura Vedda](https://www.instagram.com/lau0796/)

## Donaciones

Si esta herramienta te sirve, podés apoyar el trabajo acá:

[https://cafecito.app/alanjmrt94](https://cafecito.app/alanjmrt94)

## Novedades

Todas las versiones, cambios y correcciones: **[CHANGELOG-es.md](CHANGELOG-es.md)**. Inglés: [CHANGELOG.md](CHANGELOG.md).

## Licencia

La app se distribuye bajo [PolyForm Noncommercial 1.0.0](LICENSE): podés usar,
compilar, modificar y compartir con fines **no comerciales**, siempre incluyendo
al autor original. **No se permite vender** este software ni obras derivadas
con fines comerciales.

La extensión de GNOME Shell (`extensions/gnome/`) va bajo
**GPL-2.0-or-later**, para ser compatible con GNOME Shell y extensions.gnome.org.
