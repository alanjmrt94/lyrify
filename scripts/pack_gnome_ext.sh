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

# version-name visible en Extensions / e.g.o. El entero `version` lo asigna el sitio.
VER="$(tr -d '[:space:]' < "${ROOT}/VERSION")"
python3 - "${STAGE}/metadata.json" "${VER}" <<'PY'
import json, sys
path, ver = sys.argv[1], sys.argv[2]
with open(path, encoding="utf-8") as f:
    meta = json.load(f)
meta["version-name"] = ver
meta.pop("version", None)
with open(path, "w", encoding="utf-8") as f:
    json.dump(meta, f, ensure_ascii=False, indent=2)
    f.write("\n")
PY

gnome-extensions pack --force --out-dir "${SRC}" \
  --extra-source="${STAGE}/icon.png" \
  --extra-source="${STAGE}/LICENSE" \
  "${STAGE}"
echo "→ ${SRC}/${UUID}.shell-extension.zip"
