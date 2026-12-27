# Ubuntu — instalación por script

Canal de instalación de usuario en Ubuntu. El `.deb` local se construye con `make deb`; el PPA espera confirmación de release.

## Usuario (`~/.local`)

```bash
make install                 # desde la raíz del repo
make install AUTOSTART=1     # + inicio automático
make uninstall
```

Equivalente:

```bash
bash packaging/ubuntu/install.sh
bash packaging/ubuntu/install.sh --autostart
bash packaging/ubuntu/install.sh --uninstall
```

Instala:

| Destino | Contenido |
|---------|-----------|
| `~/.local/bin/lyrify` | Binario |
| `~/.local/share/icons/hicolor/*/apps/lyrify.png` | Iconos |
| `~/.local/share/applications/lyrify.desktop` | Menú aplicaciones (`Icon=lyrify`) |
| `~/.local/share/autostart/…` | Solo con `--autostart` / `AUTOSTART=1` |

Requisitos de build: ver [`docs/ubuntu.md`](../../docs/ubuntu.md). Iconos: `make icons` si faltan PNG en `assets/`.

## Sistema (`/usr`)

```bash
sudo bash packaging/ubuntu/install.sh --prefix /usr
sudo bash packaging/ubuntu/install.sh --prefix /usr --uninstall
```

Cuando exista el `.deb` local, este script sigue válido para `~/.local` sin root.

## `.deb` local

```bash
make deb
sudo apt install ./dist/deb/lyrify_0.6.1-1_amd64.deb
```

Detalle: [`packaging/debian/README.md`](../debian/README.md).

## Después: Launchpad (bloqueado)

Solo con confirmación explícita de release:

1. Publicación en `ppa:alanjmrt94/ubuntu-tools`
2. `sudo apt install lyrify` desde ese PPA

Hasta entonces, este script es el instalador soportado para el usuario.
