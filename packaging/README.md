# Empaquetado Lyrify

| Plataforma | Ahora | Más adelante |
|------------|-------|-------------|
| **Windows** | Setup **NSIS** + ZIP portable | Firma Authenticode |
| **Ubuntu** | Script de instalación de usuario | Paquete **`.deb`** + PPA **Launchpad** |

## Windows

```bash
make dist-windows    # requiere zip; Setup si hay makensis (apt install nsis)
```

Detalle: [`packaging/windows/README.md`](windows/README.md).

Artefactos en `dist/windows/`:

- `lyrify-VERSION-windows-amd64.zip` — portable
- `lyrify-VERSION-windows-amd64-setup.exe` — instalador

## Ubuntu (script)

Instalación local (binario + iconos hicolor + menú aplicaciones):

```bash
make install                 # compila si hace falta → ~/.local
make install AUTOSTART=1     # + arranque automático
make uninstall
```

Detalle: [`packaging/ubuntu/README.md`](ubuntu/README.md).

## Debian / Launchpad (futuro)

Esqueleto en [`packaging/debian/`](debian/). Cuando se complete:

1. `debian/rules`, `changelog`, `copyright`
2. `debuild -S` + `dput` al PPA [`~alanjmrt94`](https://launchpad.net/~alanjmrt94)
3. Releases en GitHub con el `.deb` además del tarball (`packaging/release.sh`)

No se publica nada a Launchpad ni remoto sin pedido explícito.
