# Debian / `.deb`

**Estado:** paquete local usable. Los archivos Debian están en [`../../debian/`](../../debian/) (raíz del repo). Esta carpeta solo documenta y dispara el build.

## Construir (local)

```bash
make deb
# o: bash packaging/debian/build.sh
```

Artefactos en `dist/deb/` (`*.deb`, `.changes`, `.buildinfo`). No se llama a `dput`.

El build usa el `go` del `PATH` (en esta máquina, `/usr/local/go`). Hace falta `debhelper`, GTK3/X11 y `libayatana-appindicator-glib-dev` en Ubuntu 25.10+.

## Instalar (local)

```bash
sudo apt install ./dist/deb/lyrify_0.6.1-1_amd64.deb
lyrify --version
```

Si `$HOME` no es legible por el usuario `_apt` (p. ej. `drwxr-x---`), `apt` avisa `Permission denied` al abrir el `.deb` desde el directorio personal. La instalación igual termina bien. Para evitar el aviso:

```bash
cp dist/deb/lyrify_0.6.1-1_amd64.deb /tmp/
sudo apt install /tmp/lyrify_0.6.1-1_amd64.deb
```

Sin root se puede inspeccionar el payload:

```bash
dpkg-deb -c dist/deb/lyrify_*.deb
dpkg-deb -x dist/deb/lyrify_*.deb /tmp/lyrify-deb-root
```

El script de usuario [`../ubuntu/install.sh`](../ubuntu/install.sh) sigue válido para `~/.local`.

## Después (bloqueado)

Solo con confirmación explícita de release:

- `debuild -S` y `dput` a `ppa:alanjmrt94/ubuntu-tools`.
- Adjuntar el `.deb` a GitHub Releases.

La licencia PolyForm Noncommercial no es DFSG: un PPA personal puede aceptarla; Debian main no. No se sube nada a Launchpad ni a remoto sin pedido explícito.
