#!/usr/bin/env bash
# Instala iconos Lyrify en el tema hicolor (Icon=lyrify del .desktop).
# Por defecto: ~/.local/share/icons/hicolor/
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
ASSETS="${ROOT}/assets"
DESKTOP_SRC="${ROOT}/packaging/autostart/lyrify.desktop"

SIZES=(16 32 48 64 128 256 512)

usage() {
  cat <<'EOF'
Uso: scripts/install_icons.sh [--prefix DIR] [--desktop] [--uninstall] [-h]

  --prefix DIR   Raíz de datos XDG (default: $XDG_DATA_HOME o ~/.local/share).
                 Ejemplo sistema: --prefix /usr/share
  --desktop      También copia lyrify.desktop a applications/ y autostart/
  --uninstall    Quita iconos (y .desktop si se usó --desktop)
  -h, --help     Esta ayuda

Tras instalar, el .desktop puede usar Icon=lyrify.
EOF
}

PREFIX=""
DO_DESKTOP=0
UNINSTALL=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --prefix)
      PREFIX="${2:-}"
      [[ -n "$PREFIX" ]] || { echo "falta valor de --prefix" >&2; exit 1; }
      shift 2
      ;;
    --desktop)
      DO_DESKTOP=1
      shift
      ;;
    --uninstall)
      UNINSTALL=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "opción desconocida: $1" >&2
      usage >&2
      exit 1
      ;;
  esac
done

if [[ -z "$PREFIX" ]]; then
  PREFIX="${XDG_DATA_HOME:-$HOME/.local/share}"
fi
# Permitir --prefix /usr → /usr/share, o --prefix /usr/share tal cual.
if [[ "$PREFIX" == "/usr" ]]; then
  PREFIX="/usr/share"
fi

ICON_ROOT="${PREFIX}/icons/hicolor"
APP_DESKTOP_DIR="${PREFIX}/applications"
AUTOSTART_DIR="${PREFIX}/autostart"

refresh_cache() {
  local dir="$1"
  if command -v gtk-update-icon-cache >/dev/null 2>&1; then
    gtk-update-icon-cache -f -t "$dir" 2>/dev/null || true
  elif command -v xdg-icon-resource >/dev/null 2>&1; then
    # Fuerza relectura en algunos entornos.
    true
  fi
  if command -v update-desktop-database >/dev/null 2>&1 && [[ -d "${APP_DESKTOP_DIR}" ]]; then
    update-desktop-database "${APP_DESKTOP_DIR}" 2>/dev/null || true
  fi
}

uninstall() {
  local removed=0
  for size in "${SIZES[@]}"; do
    local f="${ICON_ROOT}/${size}x${size}/apps/lyrify.png"
    if [[ -f "$f" ]]; then
      rm -f "$f"
      removed=1
      echo "quitado: $f"
    fi
  done
  if [[ "$DO_DESKTOP" -eq 1 ]]; then
    for f in "${APP_DESKTOP_DIR}/lyrify.desktop" "${AUTOSTART_DIR}/lyrify.desktop"; do
      if [[ -f "$f" ]]; then
        rm -f "$f"
        removed=1
        echo "quitado: $f"
      fi
    done
  fi
  refresh_cache "$ICON_ROOT"
  if [[ "$removed" -eq 0 ]]; then
    echo "nada que quitar en ${ICON_ROOT}"
  else
    echo "listo (desinstalado)"
  fi
}

install_icons() {
  for size in "${SIZES[@]}"; do
    local src="${ASSETS}/icon-${size}.png"
    if [[ ! -f "$src" ]]; then
      echo "falta ${src}; ejecutá: make icons" >&2
      exit 1
    fi
    local dest_dir="${ICON_ROOT}/${size}x${size}/apps"
    mkdir -p "$dest_dir"
    install -m 644 "$src" "${dest_dir}/lyrify.png"
    echo "instalado: ${dest_dir}/lyrify.png"
  done

  if [[ "$DO_DESKTOP" -eq 1 ]]; then
    if [[ ! -f "$DESKTOP_SRC" ]]; then
      echo "falta ${DESKTOP_SRC}" >&2
      exit 1
    fi
    mkdir -p "$APP_DESKTOP_DIR" "$AUTOSTART_DIR"
    install -m 644 "$DESKTOP_SRC" "${APP_DESKTOP_DIR}/lyrify.desktop"
    install -m 644 "$DESKTOP_SRC" "${AUTOSTART_DIR}/lyrify.desktop"
    echo "instalado: ${APP_DESKTOP_DIR}/lyrify.desktop"
    echo "instalado: ${AUTOSTART_DIR}/lyrify.desktop"
  fi

  refresh_cache "$ICON_ROOT"
  echo "listo → Icon=lyrify en ${ICON_ROOT}"
}

if [[ "$UNINSTALL" -eq 1 ]]; then
  uninstall
else
  install_icons
fi
