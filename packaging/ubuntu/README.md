# Ubuntu — instalación por script

Canal **actual** de instalación en Ubuntu (sin `.deb` todavía).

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

Preferible a futuro vía **`.deb`** (ver abajo).

## Futuro: `.deb` + Launchpad

Cuando se complete el esqueleto en [`../debian/`](../debian/):

1. Empaquetado nativo Debian (`debuild`)
2. Publicación en PPA Launchpad [`~alanjmrt94`](https://launchpad.net/~alanjmrt94)
3. `sudo apt install lyrify` desde el PPA

Hasta entonces, este script es el instalador soportado en Ubuntu.
