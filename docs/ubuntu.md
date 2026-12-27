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

Detalle de empaquetado: [`packaging/README.md`](../packaging/README.md) (script de usuario; `.deb` local con `make deb`; PPA `ubuntu-tools` después de confirmar el release). Lyrify es multi-OS: el repo queda fuera del paraguas ubuntu-tools; el `.deb` irá al mismo PPA.

Al arrancar, si faltan piezas no críticas se muestra un aviso (se puede ocultar). Lo crítico (GTK) se reporta siempre en la pestaña Sistema.

Idioma de interfaz: `auto` (locale del SO; si no es español ni inglés → inglés), `es` o `en`. Default de fábrica: `auto`.
