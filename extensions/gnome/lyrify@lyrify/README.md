# Extensión GNOME — Lyrify

Companion de la app **Lyrify** para GNOME Shell (45+).

## Qué hace

- Marca las ventanas de Lyrify como **siempre encima** y en todos los escritorios (`make_above` / `stick`) — necesario en Wayland.
- Cuando aparece Spotify (MPRIS), llama a `org.lyrify.Daemon.Show` o lanza `lyrify` si el daemon no está.
- Sin icono propio en el panel: usa la bandeja de la app (círculo verde) para no duplicar. El menú de la bandeja cubre Mostrar / Ocultar / Salir.

## Requisitos

- Binario `lyrify` en `PATH` (build del repo o paquete).
- Extensión de AppIndicators de Ubuntu/GNOME recomendada para el tray de la app.

## Instalación (desarrollo)

```bash
UUID=lyrify@lyrify
EXT_DIR="$HOME/.local/share/gnome-shell/extensions/$UUID"
mkdir -p "$EXT_DIR"
cp -a extensions/gnome/$UUID/* "$EXT_DIR/"
gnome-extensions enable "$UUID"
```

En Wayland hace falta **cerrar sesión y volver a entrar** la primera vez que instalás la extensión.

## Empaquetar para extensions.gnome.org

```bash
cd extensions/gnome/lyrify@lyrify
gnome-extensions pack --force
# → lyrify@lyrify.shell-extension.zip
```

## Relación con la app

| Pieza | Canal típico |
|-------|----------------|
| App Go (`lyrify`) | GitHub Releases, Flathub, .deb |
| Esta extensión | [extensions.gnome.org](https://extensions.gnome.org) |

La extensión **no** descarga letras sola: habla con el daemon por D-Bus.
