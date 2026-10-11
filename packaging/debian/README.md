# Debian / Launchpad (futuro)

**Estado:** esqueleto. Hoy Ubuntu se instala con el [script de usuario](../ubuntu/README.md).

Cuando se autorice el trabajo de empaquetado:

1. Completar `debian/rules`, `changelog`, `copyright` (además del `control` ya presente).
2. `debuild -S` y `dput` al PPA [`~alanjmrt94`](https://launchpad.net/~alanjmrt94).
3. Adjuntar el `.deb` a GitHub Releases (además del tarball de `packaging/release.sh`).

No se sube nada a Launchpad ni a remoto sin pedido explícito.
