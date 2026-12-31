#!/usr/bin/env bash
# Instalador de usuario para Ubuntu/Linux (equivalente práctico al Setup de Windows).
# Instala: binario + iconos hicolor + .desktop (menú). Opcional: autostart.
#
# Uso:
#   bash packaging/ubuntu/install.sh
#   bash packaging/ubuntu/install.sh --autostart
#   bash packaging/ubuntu/install.sh --uninstall
#   sudo bash packaging/ubuntu/install.sh --prefix /usr
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
APP=lyrify

PREFIX=""
AUTOSTART=0
UNINSTALL=0
SKIP_BUILD=0
BIN_SRC=""

usage() {
  cat <<'EOF'
Uso: packaging/ubuntu/install.sh [opciones]

  (sin flags)     Instala en ~/.local (bin + iconos + menú aplicaciones)
  --autostart     También copia el .desktop a autostart/
  --prefix DIR    Raíz (default: ~/.local). Sistema: --prefix /usr
  --bin PATH      Usar este binario en lugar de compilar / bin/lyrify
  --skip-build    No compilar; exige bin/lyrify o --bin
  --uninstall     Quita binario, iconos y .desktop de este prefijo
  -h, --help      Ayuda

Tras instalar, asegurate de tener ~/.local/bin en el PATH (Ubuntu suele
incluirlo). El .desktop usa la ruta absoluta al binario.
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
  --prefix)
    PREFIX="${2:-}"
    [[ -n "$PREFIX" ]] || {
      echo "falta valor de --prefix" >&2
      exit 1
    }
    shift 2
    ;;
  --bin)
    BIN_SRC="${2:-}"
    [[ -n "$BIN_SRC" ]] || {
      echo "falta valor de --bin" >&2
      exit 1
    }
    shift 2
    ;;
  --autostart)
    AUTOSTART=1
    shift
    ;;
  --skip-build)
    SKIP_BUILD=1
    shift
    ;;
  --uninstall)
    UNINSTALL=1
    shift
    ;;
  -h | --help)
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
  PREFIX="${HOME}/.local"
fi

# Layout estilo FHS bajo el prefijo de usuario o /usr.
if [[ "$PREFIX" == "/usr" || "$PREFIX" == "/usr/local" ]]; then
  BIN_DIR="${PREFIX}/bin"
  DATA_PREFIX="${PREFIX}/share"
else
  BIN_DIR="${PREFIX}/bin"
  DATA_PREFIX="${PREFIX}/share"
fi

BIN_DEST="${BIN_DIR}/${APP}"
APP_DESKTOP_DIR="${DATA_PREFIX}/applications"
AUTOSTART_DIR="${DATA_PREFIX}/autostart"

write_desktop() {
  local dest="$1"
  local for_autostart="$2"
  mkdir -p "$(dirname "$dest")"
  # Exec con ruta absoluta; Icon=lyrify (hicolor).
  {
    echo "[Desktop Entry]"
    echo "Type=Application"
    echo "Name=Lyrify"
    echo "Comment=Spotify lyrics in an overlay (tray)"
    echo "Comment[es]=Letras de Spotify en overlay (tray)"
    echo "Exec=\"${BIN_DEST}\""
    echo "Icon=lyrify"
    echo "Terminal=false"
    echo "Categories=AudioVideo;Player;"
    echo "StartupNotify=false"
    echo "Actions=Settings;Quit;"
    if [[ "$for_autostart" -eq 1 ]]; then
      echo "X-GNOME-Autostart-enabled=true"
    fi
    echo
    echo "[Desktop Action Settings]"
    echo "Name=Settings"
    echo "Name[es]=Ajustes"
    echo "Exec=\"${BIN_DEST}\" --settings"
    echo
    echo "[Desktop Action Quit]"
    echo "Name=Quit"
    echo "Name[es]=Salir"
    echo "Exec=\"${BIN_DEST}\" --quit"
  } >"$dest"
  chmod 644 "$dest"
}

uninstall_all() {
  rm -f "${BIN_DEST}"
  echo "quitado: ${BIN_DEST} (si existía)"

  bash "${ROOT}/scripts/install_icons.sh" --uninstall --prefix "${DATA_PREFIX}"

  rm -f "${APP_DESKTOP_DIR}/lyrify.desktop"
  rm -f "${AUTOSTART_DIR}/lyrify.desktop"
  echo "quitado: .desktop en applications/ y autostart/"

  if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "${APP_DESKTOP_DIR}" 2>/dev/null || true
  fi
  echo "listo (desinstalado de ${PREFIX})"
}

install_all() {
  local src=""
  if [[ -n "$BIN_SRC" ]]; then
    src="$BIN_SRC"
  elif [[ -x "${ROOT}/bin/${APP}" ]]; then
    src="${ROOT}/bin/${APP}"
  elif [[ "$SKIP_BUILD" -eq 1 ]]; then
    echo "lyrify: no hay binario; compilá con make build o pasá --bin" >&2
    exit 1
  else
    echo "lyrify: compilando…"
    make -C "$ROOT" build
    src="${ROOT}/bin/${APP}"
  fi

  if [[ ! -x "$src" ]]; then
    echo "lyrify: binario no ejecutable: $src" >&2
    exit 1
  fi

  if [[ ! -f "${ROOT}/assets/icon-48.png" ]]; then
    echo "lyrify: faltan iconos — make icons" >&2
    exit 1
  fi

  mkdir -p "$BIN_DIR"
  install -m 755 "$src" "$BIN_DEST"
  echo "instalado: ${BIN_DEST}"

  bash "${ROOT}/scripts/install_icons.sh" --prefix "${DATA_PREFIX}"

  write_desktop "${APP_DESKTOP_DIR}/lyrify.desktop" 0
  echo "instalado: ${APP_DESKTOP_DIR}/lyrify.desktop"

  if [[ "$AUTOSTART" -eq 1 ]]; then
    write_desktop "${AUTOSTART_DIR}/lyrify.desktop" 1
    echo "instalado: ${AUTOSTART_DIR}/lyrify.desktop (autostart)"
  fi

  if command -v update-desktop-database >/dev/null 2>&1; then
    update-desktop-database "${APP_DESKTOP_DIR}" 2>/dev/null || true
  fi

  echo "listo → ${BIN_DEST}"
  echo "  Icon=lyrify en ${DATA_PREFIX}/icons/hicolor/"
  if [[ ":$PATH:" != *":${BIN_DIR}:"* ]]; then
    echo "  avisó: ${BIN_DIR} no está en PATH; el menú igual usa la ruta absoluta."
  fi
}

if [[ "$UNINSTALL" -eq 1 ]]; then
  uninstall_all
else
  install_all
fi
