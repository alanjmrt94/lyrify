# Build Windows (10 / 11)

## Requisitos

- Go 1.22+
- En Linux (cross): `sudo apt install gcc-mingw-w64`
- Opcional: [goversioninfo](https://github.com/josephspurrier/goversioninfo) para embebido VERSIONINFO + icono

```bash
# Metadata + icono (genera resource.syso en cmd/lyrify)
go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@latest
cd packaging/windows
goversioninfo -icon=../../assets/icon.ico -o=../../cmd/lyrify/resource.syso versioninfo.json
cd ../..

GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o dist/lyrify.exe ./cmd/lyrify
```

## Firma Authenticode

Si tenés certificado de código:

```bash
# Ejemplo con osslsigncode / signtool (Windows SDK)
signtool sign /fd SHA256 /a /tr http://timestamp.digicert.com dist/lyrify.exe
```

Sin certificado, el `.exe` funciona igual; la firma queda documentada para releases oficiales.

## SMTC

El cliente SMTC en `internal/spotify/smtc_windows.go` es el punto de integración Win10/11. Win7/8/XP quedan fuera de alcance.
