# Ubuntu — dependencias (focal → resolute)

Lyrify se prueba conceptualmente en Ubuntu **20.04 (focal)** hasta **26.x (resolute)**.

## Runtime / build overlay

| Componente | Paquetes típicos |
|------------|------------------|
| GTK3 | `libgtk-3-dev` (build), `libgtk-3-0` (runtime) |
| X11 | `libx11-dev` / `libx11-6` |
| Bandeja 25.10+ | `libayatana-appindicator-glib-dev` |
| Bandeja 21.04–25.04 | `libayatana-appindicator3-dev` |
| Bandeja 20.04 | `libappindicator3-dev` |

```bash
# Ejemplo genérico
sudo apt install golang-go pkg-config libgtk-3-dev libx11-dev \
  libayatana-appindicator3-dev   # o glib / appindicator3 según release
make build
make install            # ~/.local/bin + iconos + menú
# make install AUTOSTART=1
```

Detalle de empaquetado: [`packaging/README.md`](../packaging/README.md) (script de usuario; `.deb` local con `make deb`; PPA `ubuntu-tools`). Lyrify es multi-OS: el repo queda fuera del paraguas ubuntu-tools; el `.deb` va al mismo PPA.

Al arrancar, si faltan piezas no críticas se muestra un aviso (se puede ocultar). Lo crítico (GTK) se reporta siempre en la pestaña Sistema.

Idioma de interfaz: `auto` (locale del SO; si no es español ni inglés → inglés), `es` o `en`. Default de fábrica: `auto`.

## Extensión GNOME (opcional)

La extensión es opcional. Las letras las muestra la app `lyrify`, que hay que instalar igual (`~/.local/bin` o `/usr/bin`). La app sola ya lee Spotify por MPRIS, muestra el overlay y usa la bandeja.

Ventajas: overlay siempre encima y en todos los escritorios (más firme en Wayland), abrir Lyrify cuando aparece Spotify y ocultarlo al cerrarlo. El icono queda en la bandeja de la app.

Companion: [https://extensions.gnome.org/extension/12533/lyrify/](https://extensions.gnome.org/extension/12533/lyrify/) · código en [`extensions/gnome/lyrify@alanjmrt94.github.io`](../extensions/gnome/lyrify@alanjmrt94.github.io/). Compatible con **GNOME Shell 45, 46, 47, 48, 49, 50 y 51**. En GNOME 44 o anterior hace falta ESM, así que no carga. En esta máquina se probó Shell **50.1**.

En Wayland, GNOME no lista una UUID nueva hasta **cerrar sesión**. La extensión pide el binario `lyrify` en `~/.local/bin` o `/usr/bin`.
