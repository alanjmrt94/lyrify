#!/usr/bin/env bash
# Construye el .deb local y lo deja en dist/deb/. No sube nada al PPA.
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"

if [[ ! -x debian/rules ]]; then
  echo "lyrify: falta debian/rules ejecutable" >&2
  exit 1
fi

OUT="${ROOT}/dist/deb"
mkdir -p "$OUT"

# dpkg-buildpackage deja artefactos en el directorio padre.
PARENT="$(dirname "$ROOT")"
dpkg-buildpackage -us -uc -b

shopt -s nullglob
moved=0
for f in "$PARENT"/lyrify_*.deb "$PARENT"/lyrify_*.changes "$PARENT"/lyrify_*.buildinfo "$PARENT"/lyrify-dbgsym_*.deb "$PARENT"/lyrify-dbgsym_*.ddeb; do
  mv -f "$f" "$OUT/"
  moved=1
done
if [[ "$moved" -eq 0 ]]; then
  echo "lyrify: no se encontraron artefactos .deb en $PARENT" >&2
  exit 1
fi

ls -lh "$OUT"
echo "OK → $OUT (sin dput / PPA)"
