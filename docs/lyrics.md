# Letras

Lyrify obtiene el tema desde Spotify (MPRIS/SMTC) y las **letras desde un provider aparte**.

## Por defecto: LRCLIB

API abierta documentada en https://lrclib.net/docs — sin extensión en Spotify y válida en Ubuntu y Windows. Las letras resueltas se cachean en `~/.cache/lyrify/lyrics/` por TrackID.

```bash
make run-cli
# go run ./cmd/lyrify --cli --lyrics=lrclib
```

## Idioma y desfase

En ajustes («Idioma de letra», «Desfase letra») o con `--lyrics-lang=…`:

- **Original** — texto de LRCLIB.
- **es / en / zh / it / fr / de** — se traduce toda la letra con el endpoint no oficial de Google (`clients5.google.com`, sin API key). El texto de la letra sale a ese servicio. Segmentos CJK separados; cache en `~/.cache/lyrify/translations/` (archivos `0600`).
- **Desfase (ms)** — negativo = mostrar la línea un poco antes. Default de instalación: **350**.

Persistencia: `lyricsLanguage`, `lyricsOffsetMs` en `~/.config/lyrify/config.json`.

```bash
go run ./cmd/lyrify --cli --lyrics-lang=es
```

## Mensajes en pantalla

Si no hay letra para mostrar, overlay, ventana y CLI usan el mismo texto (empieza con mayúscula):

| Situación | Mensaje |
|-----------|---------|
| LRCLIB no tiene el tema | `Sin letras para este tema` |
| Fallo de red u otro error al cargar | `No se pudieron cargar las letras` |
| Traducción en curso | `Traduciendo…` |
| No se pudo traducir | `No se pudo traducir — mostrando original` |
| El texto ya parece el idioma pedido | `Letra ya parece <idioma> — mostrando original` |

## Relación con Beautiful Lyrics

[Beautiful Lyrics](https://github.com/surfbryce/beautiful-lyrics) es una extensión Spicetify con un servicio privado de letras. De ahí aprovechamos ideas de tipos Line/Static/Syllable y sync por timestamps; **no** usamos su backend en builds normales.

Detalle técnico: [`.cursor/docs/lyrics-providers.md`](../.cursor/docs/lyrics-providers.md).
