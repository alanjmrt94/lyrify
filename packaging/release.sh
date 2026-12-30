#!/usr/bin/env bash
# Empaqueta un release local (sin push). Uso: ./packaging/release.sh [versión]
set -euo pipefail
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"
VER="${1:-$(tr -d '[:space:]' < VERSION)}"
NAME="lyrify-${VER}"
OUT="release/${NAME}"
mkdir -p release
rm -rf "$OUT" "release/${NAME}.tar.gz" "release/${NAME}.tar.gz.sha256" "release/${NAME}.tar.gz.asc"

echo "lyrify: empaquetando v${VER}"
mkdir -p "$OUT"
git archive --format=tar HEAD | tar -x -C "$OUT"

if command -v pkg-config >/dev/null && pkg-config --exists gtk+-3.0; then
  make -C "$OUT" build
  if [[ ! -f "$OUT/bin/lyrify" ]]; then
    echo "lyrify: make build no generó bin/lyrify" >&2
    exit 1
  fi
  cp -a "$OUT/bin/lyrify" "$OUT/lyrify-linux-amd64"
  if pkg-config --exists webkit2gtk-4.1 || pkg-config --exists webkit2gtk-4.0; then
    make -C "$OUT" build-window
    if [[ -f "$OUT/bin/lyrify-window" ]]; then
      cp -a "$OUT/bin/lyrify-window" "$OUT/lyrify-window-linux-amd64"
    fi
  fi
fi

tar -C release -czf "release/${NAME}.tar.gz" "$NAME"
( cd release && sha256sum "${NAME}.tar.gz" > "${NAME}.tar.gz.sha256" )

if command -v gpg >/dev/null 2>&1 && gpg --list-secret-keys --keyid-format LONG 2>/dev/null | grep -q sec; then
  gpg --detach-sign --armor "release/${NAME}.tar.gz" && echo "lyrify: firma GPG OK" || echo "lyrify: GPG falló"
else
  echo "lyrify: sin clave GPG local — omitiendo .asc"
fi

echo "OK → release/${NAME}.tar.gz"
