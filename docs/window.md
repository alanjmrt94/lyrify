# Modo ventana (Wails)

Ventana dedicada con WebView del sistema (`--window` / `make build-window` / `make run-window`).

## Qué hace

- Muestra la línea activa, artista — título y controles de reproducción.
- Si no hay letra, la misma línea muestra el aviso (`Sin letras para este tema`, error de carga o de traducción). Lista en [`docs/lyrics.md`](./lyrics.md).
- Comparte `~/.config/lyrify/config.json` con el overlay (idioma de letra/UI, desfase ±10000 ms, tamaño de fuente, multilínea, click-through del overlay, etc.).
- Idioma de interfaz: `auto` (locale del SO; si no es es/en → inglés), `es` o `en`. Default de fábrica: `auto`.
- Esquina al hover: **文A** (autotraducir) y **⚙** (ajustes), mismo criterio que el overlay GTK.
- En Windows, el icono de la bandeja (clic derecho) ofrece **Opciones** y **Salir**.
- Desde ajustes se puede abrir el overlay flotante; desde el overlay se puede abrir la ventana.

## Autoajuste

- Por defecto la letra va en **una sola línea** (`multiline: false`).
- El tamaño de la ventana se calcula con el ancho real del texto (canvas/`measureText`), no con el ancho del viewport, para que no quede sobrada ni cortada.
- El recuadro `#app` llena el área cliente (sin marco negro alrededor).
- Con multilínea activada se mantiene un ancho estable y crece el alto.

## Tamaño de letra en vivo

Cambiar el spin/input de tamaño aplica al instante. En ventana, cerrar ajustes sin guardar revierte al valor persistido. En overlay, el preview es en vivo y «Aplicar y guardar» persiste (descartar restaura el snapshot).

## Build

```bash
make build-window   # binario bin/lyrify-window (tags wails,production,webkit2_*)
make run-window
```

El tag Wails `dev` intercepta flags; usar el binario de producción como arriba.

En Windows, el primer humo previsto es Wine en Ubuntu; WebView2 puede no estar disponible ahí. El smoke en PC Windows real queda residual.

## Relacionado

- Plan: [`.cursor/plans/09-wails-window.md`](../.cursor/plans/09-wails-window.md)
- Overlay GTK: [`overlay-linux.md`](../.cursor/docs/overlay-linux.md) (agentes) / comportamiento de producto en README
