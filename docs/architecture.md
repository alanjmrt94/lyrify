# Arquitectura de Lyrify

Versión ampliada para agentes: [`.cursor/docs/architecture.md`](../.cursor/docs/architecture.md).

## Visión

Lyrify separa el **núcleo** (playback + letras + sincronización) de las **interfaces** (CLI, overlay, ventana).

## Fuentes de playback (prioridad)

1. **MPRIS** (Ubuntu/Linux) — cliente Spotify local vía D-Bus
2. **SMTC** (Windows) — Media Session local
3. **Web API** — opcional, más adelante (Spotify Connect)

Detalle: [`docs/playback-sources.md`](./playback-sources.md) y [`.cursor/docs/playback-sources.md`](../.cursor/docs/playback-sources.md).

## Capas

```
cmd/lyrify          Entrypoint (--cli, --overlay, --source)
internal/spotify    Client + mpris|smtc|webapi|stub
internal/lyrics     Proveedor de letras sincronizadas
internal/sync       Motor línea ↔ ProgressMs
internal/ui/*       CLI / overlay / ventana
frontend/           UI Wails
```

## Flujo de datos

1. `spotify.Client` obtiene canción y `ProgressMs`.
2. `lyrics.Provider` resuelve letras con timestamps.
3. `sync.Engine` emite `Frame` (~200 ms).
4. La UI pinta la línea activa.

## UI

- Overlay Linux: GTK3 (`--overlay`, default).
- Ventana dedicada: Wails (`--window`); ver [`docs/window.md`](./window.md).
- CLI: terminal, ideal para desarrollo y usuarios avanzados en Ubuntu. En Windows el `.exe` por defecto usa CLI + icono de bandeja (**Opciones** / **Salir**).
- Extensión GNOME (opcional): `extensions/gnome/lyrify@alanjmrt94.github.io/`, Shell **45–51**. La app muestra las letras; la extensión refuerza always-on-top en Wayland, abre Lyrify con Spotify y habla con el daemon.
