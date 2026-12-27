# Assets de Lyrify

Ideas y artístico del glifo/iconos: [Laura Vedda](https://www.instagram.com/lau0796/).

> `icon.svg` es un placeholder viejo; la fuente real es el set en `source/`.

## Fuentes (no se commitean)

`assets/source/` está en `.gitignore`:

| Archivo | Descripción |
|---------|-------------|
| `original-sketch.jpg` | Boceto a lápiz del glifo |
| `glyph-icon-set.jpg` | Set 2×2 final (1024×1024) |
| `quadrants/*.png` | Cuadrantes extraídos al regenerar |

## Set 2×2 (origen)

| Cuadrante | Contenido | Uso |
|-----------|-----------|-----|
| Arriba-izq. | Glifo blanco sobre negro | Tray (paneles oscuros) |
| Arriba-der. | Glifo negro sobre blanco | Tray (paneles claros) |
| Abajo-izq. | Círculo verde sobre blanco | App (referencia) |
| Abajo-der. | Círculo verde sobre negro | App (master) |

## Generados (sí se versionan)

Regenerar: `make icons` (Python + Pillow).

### App / binario / acceso directo / GitHub

| Archivo | Tamaño | Uso |
|---------|--------|-----|
| `icon.png` | 512×512 | Principal (embebido, Linux) |
| `icon-16.png` … `icon-512.png` | 16–512 | hicolor / escalado |
| `icon.ico` | 16/32/48/256 | `.exe` Windows (`goversioninfo`) |
| `github.png` | 1024×1024 | Avatar / branding GitHub (alfa) |
| `github-dark.png` | 1024×1024 | Misma marca con fondo oscuro |
| `icon-master.png` | 512×512 | Master con fondo transparente |

### Tray (AppIndicator)

| Archivo | Tamaño | Uso |
|---------|--------|-----|
| `tray.png` | 64×64 | Bandeja: círculo verde recortado, glifo **negro** |
| `panel-icon.png` | 64×64 | Recorte del círculo verde (reserva; el panel usa la bandeja) |
| `tray-16.png` … `tray-48.png` | 16–48 | Densidades |
| `tray-dark.png` / `tray-dark-*.png` | 16–48 | Glifo negro (paneles claros) |
| `tray-master.png` / `tray-dark-master.png` | 512 | Masters con alfa |

Los embebidos en el binario viven en `internal/appicon/` (`tray.png`, `icon.png`) y se sincronizan con `make icons`. La bandeja usa `tray.png` (verde + glifo negro, poco margen). El menú de apps sigue con `icon.png`.

### Capturas

| Archivo | Uso |
|---------|-----|
| `screenshots/sample-ubuntu.png` | README: overlay sobre Spotify en Ubuntu |

### Ubuntu (.desktop)

```ini
Icon=lyrify
```

Instalación de usuario (hicolor):

```bash
make install-icons              # ~/.local/share/icons/hicolor/
make install-icons DESKTOP=1    # + applications/ y autostart/
make uninstall-icons            # quitar
```

Sistema / empaquetado:

```bash
sudo make install-icons PREFIX=/usr/share
# o: bash scripts/install_icons.sh --prefix /usr/share
```
