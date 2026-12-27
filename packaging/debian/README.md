# Debian / `.deb`

**Estado:** paquete local usable. Los archivos Debian están en [`../../debian/`](../../debian/) (raíz del repo). Esta carpeta solo documenta y dispara el build.

## Construir (local)

```bash
make deb
# o: bash packaging/debian/build.sh
```

Artefactos en `dist/deb/` (`*.deb`, `.changes`, `.buildinfo`). El `make deb` local no llama a `dput`; el PPA se sube aparte.

El build usa el `go` del `PATH` (en esta máquina, `/usr/local/go`). Hace falta `debhelper`, `golang-go`, GTK3/X11, `libayatana-appindicator-glib-dev` y `libwebkit2gtk-4.1-dev` (ventana Wails) en Ubuntu 25.10+. El PPA no tiene red: el fuente se sube con `vendor/` (`go mod vendor`). El paquete instala `lyrify` y `lyrify-window`.

## Instalar (local)

```bash
sudo apt install ./dist/deb/lyrify_0.8.19-1_amd64.deb
lyrify --version
```

Si `$HOME` no es legible por el usuario `_apt` (p. ej. `drwxr-x---`), `apt` avisa `Permission denied` al abrir el `.deb` desde el directorio personal. La instalación igual termina bien. Para evitar el aviso:

```bash
cp dist/deb/lyrify_0.8.19-1_amd64.deb /tmp/
sudo apt install /tmp/lyrify_0.8.19-1_amd64.deb
```

Sin root se puede inspeccionar el payload:

```bash
dpkg-deb -c dist/deb/lyrify_*.deb
dpkg-deb -x dist/deb/lyrify_*.deb /tmp/lyrify-deb-root
```

El script de usuario [`../ubuntu/install.sh`](../ubuntu/install.sh) sigue válido para `~/.local`.

## Launchpad / Releases

- `debuild -S` y `dput` a `ppa:alanjmrt94/ubuntu-tools`.
- Adjuntar el `.deb` a GitHub Releases.

La licencia PolyForm Noncommercial no es DFSG: un PPA personal puede aceptarla; Debian main no. La extensión GNOME (`extensions/gnome/`) va aparte bajo GPL-2.0-or-later.
