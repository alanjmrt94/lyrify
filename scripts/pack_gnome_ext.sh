#!/usr/bin/env bash
# Empaqueta la extensión GNOME para extensions.gnome.org.
# Incluye solo los archivos necesarios en runtime + LICENSE.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
UUID="lyrify@alanjmrt94.github.io"
SRC="${ROOT}/extensions/gnome/${UUID}"
STAGE_PARENT="$(mktemp -d)"
STAGE="${STAGE_PARENT}/${UUID}"

cleanup() {
  rm -rf "${STAGE_PARENT}"
}
trap cleanup EXIT

mkdir -p "${STAGE}"
cp "${SRC}/metadata.json" "${SRC}/extension.js" "${SRC}/icon.png" "${SRC}/LICENSE" "${STAGE}/"

gnome-extensions pack --force --out-dir "${SRC}" \
  --extra-source="${STAGE}/icon.png" \
  --extra-source="${STAGE}/LICENSE" \
  "${STAGE}"
echo "→ ${SRC}/${UUID}.shell-extension.zip"
