# Empaquetado Lyrify

| Plataforma | Ahora | Siguiente (local) | Más adelante |
|------------|-------|-------------------|-------------|
| **Windows** | Setup **NSIS** + ZIP portable | Smoke de `.exe`/ZIP con **Wine** | Firma Authenticode; PC Windows real |
| **Ubuntu** | Script de instalación de usuario | **`.deb` local** (`make deb`) | PPA [`ubuntu-tools`](https://launchpad.net/~alanjmrt94/+archive/ubuntu/ubuntu-tools) |

Cierre acordado: [`.cursor/plans/10-cierre-local.md`](../.cursor/plans/10-cierre-local.md). La publicación de v0.7.0 incluye remoto, PPA y Releases.

## Windows

```bash
make dist-windows    # requiere zip; Setup si hay makensis (apt install nsis)
```

Detalle: [`packaging/windows/README.md`](windows/README.md).

Artefactos en `dist/windows/`:

- `lyrify-VERSION-windows-amd64.zip` — portable
- `lyrify-VERSION-windows-amd64-setup.exe` — instalador

## Ubuntu (script)

Instalación local (binario + iconos hicolor + menú aplicaciones):

```bash
make install                 # compila si hace falta → ~/.local
make install AUTOSTART=1     # + arranque automático
make uninstall
```

Detalle: [`packaging/ubuntu/README.md`](ubuntu/README.md).

## Debian / `.deb` (local)

Archivos en [`debian/`](../debian/) (raíz del repo). Build:

```bash
make deb
# → dist/deb/lyrify_0.7.0-1_amd64.deb
```

Instalar en el sistema (pide root):

```bash
sudo apt install ./dist/deb/lyrify_0.7.0-1_amd64.deb
```

Si el home es `750`, `apt` puede avisar `_apt` / `Permission denied`. Copiá el `.deb` a `/tmp` e instalá desde ahí. Detalle en [`debian/README.md`](debian/README.md).

Detalle: [`packaging/debian/README.md`](debian/README.md).

Launchpad (`dput` a `ppa:alanjmrt94/ubuntu-tools`) y GitHub Releases: canal de publicación de v0.7.0. Lyrify no vive en el repo paraguas; el PPA destino es el mismo.
