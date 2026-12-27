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
- **es / en / zh / it / fr / de** — se traduce toda la letra (Google, sin API key), con segmentos CJK separados; cache en `~/.cache/lyrify/translations/`.
- **Desfase (ms)** — negativo = mostrar la línea un poco antes. Default de instalación: **350**.

Persistencia: `lyricsLanguage`, `lyricsOffsetMs` en `~/.config/lyrify/config.json`.

```bash
go run ./cmd/lyrify --cli --lyrics-lang=es
```

## Relación con Beautiful Lyrics

[Beautiful Lyrics](https://github.com/surfbryce/beautiful-lyrics) es una extensión Spicetify con un servicio privado de letras. De ahí aprovechamos ideas de tipos Line/Static/Syllable y sync por timestamps; **no** usamos su backend en builds normales.

Detalle técnico: [`.cursor/docs/lyrics-providers.md`](../.cursor/docs/lyrics-providers.md).
