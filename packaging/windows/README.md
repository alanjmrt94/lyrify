# Build Windows (10 / 11)

## Artefactos

| Archivo | Descripción |
|---------|-------------|
| `lyrify-VERSION-windows-amd64.zip` | **Portable** — `lyrify.exe` + README |
| `lyrify-VERSION-windows-amd64-setup.exe` | **Instalador NSIS** (sin admin → `%LOCALAPPDATA%\Programs\Lyrify`) |

```bash
make dist-windows          # lee VERSION
make dist-windows VER=0.5.0
# o: bash packaging/windows/build.sh [versión]
```

Salida en `dist/windows/` (+ `.sha256`).

## Requisitos

- Go 1.25+
- `zip`
- [goversioninfo](https://github.com/josephspurrier/goversioninfo) (el script lo instala con `go install` si falta)
- Para el Setup: [NSIS](https://nsis.sourceforge.io/) — Ubuntu: `sudo apt install nsis`
- Cross desde Linux (opcional): no hace falta mingw si `CGO_ENABLED=0`

Icono: `assets/icon.ico` (`make icons` si no existe).

## Qué hace el build

1. Genera `cmd/lyrify/resource.syso` (VERSIONINFO + icono) y lo **borra al terminar** (un `.syso` de Windows rompe el build Linux).
2. Compila `lyrify.exe` (`GOOS=windows`, sin CGO).
3. Empaqueta el ZIP portable.
4. Si hay `makensis`, compila `packaging/windows/lyrify.nsi` → Setup.

## Instalador NSIS

- Sin privilegios de administrador.
- Menú Inicio: acceso directo + desinstalador.
- Registro: `HKCU\Software\Lyrify` y entrada en “Agregar o quitar programas”.
- Script: `packaging/windows/lyrify.nsi`.

## Firma Authenticode

Si tenés certificado de código:

```bash
signtool sign /fd SHA256 /a /tr http://timestamp.digicert.com \
  dist/windows/lyrify-*-setup.exe dist/windows/stage/lyrify.exe
```

Sin certificado el `.exe` funciona; SmartScreen puede avisar en PCs ajenas.

## Bandeja

Al ejecutar `lyrify.exe` aparece un icono en el área de notificación. Clic derecho: **Opciones** y **Salir**.

## SMTC

Cliente WinRT sin CGo (`smtc_windows.go` + `smtc_winrt_windows.go`):

- Lee la sesión de Spotify vía `GlobalSystemMediaTransportControlsSessionManager`.
- Controles: play/pause, next, previous.
- Requiere **Windows 10 1809+** y Spotify de escritorio abierto (con SMTC activo).
- Limitaciones: no hay URI de track (ID sintético); otras apps con “spotify” en el AppUserModelID podrían coincidir; la precisión del timeline depende de Spotify/Windows.

Prueba local (primer filtro, 2026-12-26, Wine 12 Staging): `wine lyrify.exe --version` y `--cli --source=stub --lyrics=stub` OK; ZIP y NSIS `/S` OK. `--source=smtc` falla: Wine no registra SMTC (`0x80040154`). Plan: [`.cursor/plans/02-smtc-windows.md`](../../.cursor/plans/02-smtc-windows.md).

Prueba en PC Windows real (residual): `lyrify.exe --cli` con Spotify reproduciendo.

Win7/8/XP quedan fuera de alcance.

## Manual (sin script)

```bash
go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
cd packaging/windows
goversioninfo -icon=../../assets/icon.ico -o=../../cmd/lyrify/resource.syso versioninfo.json
cd ../..
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/lyrify.exe ./cmd/lyrify
rm -f cmd/lyrify/resource.syso
```
