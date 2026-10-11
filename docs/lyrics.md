# Letras

Lyrify obtiene el tema desde Spotify (MPRIS/SMTC) y las **letras desde un provider aparte**.

## Por defecto: LRCLIB

API abierta documentada en https://lrclib.net/docs — sin extensión en Spotify y válida en Ubuntu y Windows.

```bash
make run-cli
# go run ./cmd/lyrify --cli --lyrics=lrclib
```

## Idioma: original o español

En ajustes del overlay («Idioma de letra») o con `--lyrics-lang=original|es`:

- **Original** — texto tal como viene de LRCLIB.
- **Español** — al cargar el tema se traduce **toda** la letra de inglés a español (Google Translate, sin API key), se cachea en `~/.cache/lyrify/translations/` y se muestra la versión en español **en lugar** del original. Los timestamps no cambian.

Si la letra no parece inglés o la traducción falla, se deja el original y un mensaje breve.

Persistencia: `overlay.lyricsLanguage` en `~/.config/lyrify/config.json`.

```bash
go run ./cmd/lyrify --cli --lyrics-lang=es
```

## Relación con Beautiful Lyrics

[Beautiful Lyrics](https://github.com/surfbryce/beautiful-lyrics) es una extensión Spicetify con un servicio privado de letras. De ahí aprovechamos ideas de tipos Line/Static/Syllable y sync por timestamps; **no** usamos su backend en builds normales.

Detalle técnico: [`.cursor/docs/lyrics-providers.md`](../.cursor/docs/lyrics-providers.md).
