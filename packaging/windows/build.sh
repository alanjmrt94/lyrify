#!/usr/bin/env bash
# Cross-build Windows: lyrify.exe + ZIP portable + instalador NSIS (si hay makensis).
# Uso: bash packaging/windows/build.sh [versión]
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$ROOT"

VER="${1:-$(tr -d '[:space:]' < VERSION)}"
ARCH="${GOARCH:-amd64}"
OUT="${ROOT}/dist/windows"
STAGE="${OUT}/stage"
ZIP_NAME="lyrify-${VER}-windows-${ARCH}.zip"
SETUP_NAME="lyrify-${VER}-windows-${ARCH}-setup.exe"
EXE_NAME="lyrify.exe"
SYSO="${ROOT}/cmd/lyrify/resource.syso"

cleanup_syso() {
  rm -f "${SYSO}"
}
trap cleanup_syso EXIT

need_cmd() {
  command -v "$1" >/dev/null 2>&1 || {
    echo "lyrify: falta '$1'" >&2
    exit 1
  }
}

need_cmd go
need_cmd zip

export PATH="${PATH}:$(go env GOPATH)/bin"

if [[ ! -f assets/icon.ico ]]; then
  echo "lyrify: falta assets/icon.ico — ejecutá: make icons" >&2
  exit 1
fi

mkdir -p "${STAGE}" "${OUT}"
rm -f "${STAGE}/"* "${OUT}/${ZIP_NAME}" "${OUT}/${SETUP_NAME}" \
  "${OUT}/${ZIP_NAME}.sha256" "${OUT}/${SETUP_NAME}.sha256" 2>/dev/null || true

# --- VERSIONINFO + icono embebido (solo durante este build; .syso rompe Linux) ---
if ! command -v goversioninfo >/dev/null 2>&1; then
  echo "lyrify: instalando goversioninfo…"
  go install github.com/josephspurrier/goversioninfo/cmd/goversioninfo@v1.4.1
fi

# Ajustar FileVersion del JSON en caliente (copia temporal).
VI_TMP="$(mktemp)"
python3 - "${VER}" "${ROOT}/packaging/windows/versioninfo.json" "${VI_TMP}" <<'PY'
import json, sys
ver, src, dst = sys.argv[1], sys.argv[2], sys.argv[3]
parts = [int(x) for x in ver.split(".")]
while len(parts) < 3:
    parts.append(0)
major, minor, patch = parts[0], parts[1], parts[2]
with open(src, encoding="utf-8") as f:
    data = json.load(f)
data["FixedFileInfo"]["FileVersion"].update(
    {"Major": major, "Minor": minor, "Patch": patch, "Build": 0}
)
data["FixedFileInfo"]["ProductVersion"].update(
    {"Major": major, "Minor": minor, "Patch": patch, "Build": 0}
)
data["StringFileInfo"]["FileVersion"] = ver
data["StringFileInfo"]["ProductVersion"] = ver
with open(dst, "w", encoding="utf-8") as f:
    json.dump(data, f, indent=2)
    f.write("\n")
PY

(
  cd packaging/windows
  goversioninfo \
    -icon="${ROOT}/assets/icon.ico" \
    -o="${SYSO}" \
    "${VI_TMP}"
)
rm -f "${VI_TMP}"

echo "lyrify: compilando ${EXE_NAME} (windows/${ARCH}) v${VER}"
GOOS=windows GOARCH="${ARCH}" CGO_ENABLED=0 \
  go build -trimpath -ldflags="-s -w" -o "${STAGE}/${EXE_NAME}" ./cmd/lyrify

cp -a packaging/windows/README-portable.txt "${STAGE}/README-portable.txt"
cp -a assets/icon.ico "${STAGE}/lyrify.ico"

# --- ZIP portable ---
(
  cd "${STAGE}"
  zip -9 -q "${OUT}/${ZIP_NAME}" "${EXE_NAME}" README-portable.txt
)
echo "OK → dist/windows/${ZIP_NAME}"

# --- NSIS (opcional) ---
if command -v makensis >/dev/null 2>&1; then
  # NSIS en Linux espera rutas con barras; File usa backslash en el .nsi vía define.
  SOURCE_WIN="${STAGE}"
  # Convertir a forma que NSIS acepte (barras normales suelen funcionar en makensis Linux).
  makensis -V2 \
    -DVERSION="${VER}" \
    -DSOURCE_DIR="${SOURCE_WIN}" \
    -DOUTFILE="${OUT}/${SETUP_NAME}" \
    -DICON="${STAGE}/lyrify.ico" \
    packaging/windows/lyrify.nsi
  echo "OK → dist/windows/${SETUP_NAME}"
else
  echo "lyrify: avisó — 'makensis' no está instalado; solo se generó el ZIP."
  echo "         Ubuntu: sudo apt install nsis"
  echo "         Luego:  make dist-windows"
fi

# SHA256
(
  cd "${OUT}"
  sha256sum "${ZIP_NAME}" > "${ZIP_NAME}.sha256"
  if [[ -f "${SETUP_NAME}" ]]; then
    sha256sum "${SETUP_NAME}" > "${SETUP_NAME}.sha256"
  fi
)

ls -lh "${OUT}/${ZIP_NAME}"
[[ -f "${OUT}/${SETUP_NAME}" ]] && ls -lh "${OUT}/${SETUP_NAME}"
echo "lyrify: Windows pack listo (v${VER})"
