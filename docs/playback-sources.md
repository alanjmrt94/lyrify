# Fuentes de reproducción

Resumen para contribuidores. Detalle técnico: [`.cursor/docs/playback-sources.md`](../.cursor/docs/playback-sources.md).

| Prioridad | Fuente | Plataforma | Notas |
|-----------|--------|------------|-------|
| 1 | MPRIS / D-Bus | Ubuntu / Linux | Default local; sin OAuth |
| 2 | SMTC | Windows 10 1809+ | Default local; sin OAuth; WinRT sin CGo. Wine no expone SMTC; PC real residual |
| 3 | Spotify Web API | Cuenta / Connect | Opcional; `--source=webapi`. Token: `SPOTIFY_ACCESS_TOKEN` o `lyrify --spotify-login` (`SPOTIFY_CLIENT_ID`, redirect `http://127.0.0.1:43821/callback`) |

En Linux, el cliente Spotify publica `org.mpris.MediaPlayer2.spotify` (mismo enfoque que extensiones GNOME como [spotify-controls](https://github.com/Sonath21/spotify-controls)). El cliente escucha `PropertiesChanged` y `Seeked`, interpola la posición mientras suena y refresca `Position` cada ~1 s.

```bash
# Probar metadata con Spotify abierto
dbus-send --print-reply --dest=org.mpris.MediaPlayer2.spotify \
  /org/mpris/MediaPlayer2 org.freedesktop.DBus.Properties.Get \
  string:org.mpris.MediaPlayer2.Player string:Metadata
```

Flag de desarrollo: `--source=auto|mpris|smtc|webapi|stub`.
