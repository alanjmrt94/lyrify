# Extensión GNOME — Lyrify

Companion de la app **Lyrify** para GNOME Shell **45–51**.

UUID: `lyrify@alanjmrt94.github.io`

Publicada en [https://extensions.gnome.org/extension/12533/lyrify/](https://extensions.gnome.org/extension/12533/lyrify/).

## Versiones de GNOME

| GNOME Shell | Estado |
|-------------|--------|
| 45, 46, 47, 48, 49, 50, 51 | Declaradas en `metadata.json` |
| 50.1 | Probada en esta máquina (Ubuntu 26.04, Wayland) |
| 44 o anterior | No compatible (la extensión usa ESM) |
| 52 | Todavía no: sigue en desarrollo |

## Qué hace

La extensión es **opcional**. Las letras las muestra la app `lyrify`; hay que instalarla igual. En Ubuntu la app sola ya lee Spotify por MPRIS, muestra el overlay y usa la bandeja.

Ventajas de la extensión:

- Marca las ventanas de Lyrify como **siempre encima** y en todos los escritorios (`make_above` / `stick`), más firme en Wayland.
- Cuando aparece Spotify (MPRIS), llama a `org.lyrify.Daemon.Show` o lanza `lyrify` si el daemon no está.
- Al cerrar Spotify, pide `Hide` al daemon.
- Sin icono propio en el panel: usa la bandeja de la app (círculo verde) para no duplicar. El menú de la bandeja cubre Mostrar / Ocultar / Salir.

## Requisitos

- Binario `lyrify` en `~/.local/bin`, `/usr/bin` o `PATH` (build del repo o paquete).
- Extensión de AppIndicators de Ubuntu/GNOME recomendada para el tray de la app.

## Instalación (desarrollo)

```bash
UUID=lyrify@alanjmrt94.github.io
EXT_DIR="$HOME/.local/share/gnome-shell/extensions/$UUID"
mkdir -p "$EXT_DIR"
cp -a extensions/gnome/$UUID/metadata.json \
      extensions/gnome/$UUID/extension.js \
      extensions/gnome/$UUID/icon.png \
      extensions/gnome/$UUID/LICENSE \
      "$EXT_DIR/"
gnome-extensions enable "$UUID"
```

En Wayland hace falta **cerrar sesión y volver a entrar** la primera vez que instalás la extensión.

## Empaquetar para extensions.gnome.org

```bash
make pack-gnome-ext
# → extensions/gnome/lyrify@alanjmrt94.github.io/lyrify@alanjmrt94.github.io.shell-extension.zip
```

El zip incluye `metadata.json`, `extension.js`, `icon.png` y `LICENSE`. El `README.md` queda solo en el repo. `version-name` sale de `VERSION` (p. ej. `0.8.19`). El entero `version` lo asigna extensions.gnome.org; si falta `version-name`, la ficha muestra `1`.

Antes de subir:

```bash
virtualenv venv
. venv/bin/activate
pip install -U shexli
shexli extensions/gnome/lyrify@alanjmrt94.github.io/lyrify@alanjmrt94.github.io.shell-extension.zip
```

## Relación con la app

| Pieza | Canal típico |
|-------|----------------|
| App Go (`lyrify`) | GitHub Releases, Flathub, .deb |
| Esta extensión | [extensions.gnome.org/extension/12533/lyrify](https://extensions.gnome.org/extension/12533/lyrify/) |

La extensión **no** descarga letras sola: habla con el daemon por D-Bus.

## Licencia

Esta extensión se distribuye bajo **GPL-2.0-or-later** (compatible con GNOME Shell). Ver [`LICENSE`](LICENSE).

La app Go del mismo repo sigue bajo [PolyForm Noncommercial 1.0.0](../../../LICENSE).
