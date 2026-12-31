# Ubuntu — dependencias (focal → stonking)

Lyrify se prueba conceptualmente en Ubuntu **20.04 (focal)** hasta **26.10 (stonking)**. El PPA publica `resolute` y `stonking`. El empaquetado local siguiente suma `jammy` y `noble` con Go 1.26 incluido en el source; todavía no está subido.

## Runtime / build overlay

| Componente | Paquetes típicos |
|------------|------------------|
| GTK3 | `libgtk-3-dev` (build), `libgtk-3-0` (runtime) |
| X11 | `libx11-dev` / `libx11-6` |
| Bandeja 21.04+ | `libayatana-appindicator3-dev` (preferido: GNOME lee `dbusmenu`) |
| Bandeja 20.04 | `libappindicator3-dev` |
| Fallback glib | `libayatana-appindicator-glib-dev` (`TRAY=glib`; el menú de GNOME no aparece) |

```bash
# Ejemplo genérico
sudo apt install golang-go pkg-config libgtk-3-dev libx11-dev \
  libayatana-appindicator3-dev   # o appindicator3 en 20.04; glib solo como fallback
make build
make install            # ~/.local/bin + iconos + menú
# make install AUTOSTART=1
```

Detalle de empaquetado: [`packaging/README.md`](../packaging/README.md) (script de usuario; `.deb` local con `make deb`; PPA `ubuntu-tools`). Lyrify es multi-OS: el repo queda fuera del paraguas ubuntu-tools; el `.deb` va al mismo PPA.

Al arrancar, si faltan piezas no críticas se muestra un aviso (se puede ocultar). Lo crítico (GTK) se reporta siempre en la pestaña Sistema.

Idioma de interfaz: `auto` (locale del SO; si no es español ni inglés → inglés), `es` o `en`. Default de fábrica: `auto`.

## Extensión GNOME (opcional)

La extensión es opcional. Las letras las muestra la app `lyrify`, que hay que instalar igual (`~/.local/bin` o `/usr/bin`). La app sola ya lee Spotify por MPRIS, muestra el overlay y usa la bandeja.

Ventajas: overlay siempre encima y en todos los escritorios (más firme en Wayland), abrir Lyrify cuando aparece Spotify y ocultarlo al cerrarlo. Clic derecho en el icono de la extensión, de la bandeja o del dock: **Opciones** y **Salir**.

Companion: [https://extensions.gnome.org/extension/12533/lyrify/](https://extensions.gnome.org/extension/12533/lyrify/) · código en [`extensions/gnome/lyrify@alanjmrt94.github.io`](../extensions/gnome/lyrify@alanjmrt94.github.io/). Compatible con **GNOME Shell 45, 46, 47, 48, 49, 50 y 51**. En GNOME 44 o anterior hace falta ESM, así que no carga. En esta máquina se probó Shell **50.1**.

En Wayland, GNOME no lista una UUID nueva hasta **cerrar sesión**. La extensión pide el binario `lyrify` en `~/.local/bin`, `/usr/bin` o `/usr/local/bin` (no busca en `PATH`).
