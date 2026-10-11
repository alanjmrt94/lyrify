//go:build linux

package overlay

import (
	"fmt"
	"os"
	"strings"
)

type displayServer string

const (
	displayX11     displayServer = "x11"
	displayWayland displayServer = "wayland"
	displayUnknown displayServer = "unknown"
)

// configureDisplayBackend elige GDK_BACKEND para el overlay.
//
// Diseño final (GNOME/Ubuntu Wayland):
//   - El overlay corre en XWayland (GDK_BACKEND=x11) para poder usar
//     keep_above + EWMH _NET_WM_STATE_ABOVE (comportamiento tipo PiP).
//   - Se IGNORA un GDK_BACKEND heredado (Cursor/VS Code/Electron lo fijan
//     a "wayland" y rompen el apilado). Overrides explícitos de Lyrify sí valen.
//
// Overrides (en orden):
//  1. LYRIFY_GDK_BACKEND=x11|wayland
//  2. LYRIFY_WAYLAND=1 → wayland nativo
//  3. LYRIFY_X11=1 → x11 / XWayland
func configureDisplayBackend() {
	server := detectDisplayServer()
	inherited := os.Getenv("GDK_BACKEND")

	if v := strings.TrimSpace(os.Getenv("LYRIFY_GDK_BACKEND")); v != "" {
		_ = os.Setenv("GDK_BACKEND", v)
		logDisplayChoice(server, v, "LYRIFY_GDK_BACKEND", inherited)
		return
	}
	if os.Getenv("LYRIFY_WAYLAND") == "1" {
		_ = os.Setenv("GDK_BACKEND", "wayland")
		logDisplayChoice(server, "wayland", "LYRIFY_WAYLAND=1", inherited)
		return
	}
	if os.Getenv("LYRIFY_X11") == "1" {
		_ = os.Setenv("GDK_BACKEND", "x11")
		logDisplayChoice(server, "x11", "LYRIFY_X11=1", inherited)
		return
	}

	switch server {
	case displayWayland:
		// XWayland: apilado always-on-top usable en GNOME. Wayland nativo no
		// permite que una app se ponga sola "always on top" (limitación del protocolo).
		_ = os.Setenv("GDK_BACKEND", "x11")
		logDisplayChoice(server, "x11", "XWayland / PiP", inherited)
	case displayX11:
		if inherited == "" {
			_ = os.Setenv("GDK_BACKEND", "x11")
		}
		logDisplayChoice(server, os.Getenv("GDK_BACKEND"), "sesión X11", inherited)
	default:
		if os.Getenv("DISPLAY") != "" {
			_ = os.Setenv("GDK_BACKEND", "x11")
			logDisplayChoice(server, "x11", "DISPLAY presente", inherited)
			return
		}
		fmt.Fprintf(os.Stderr, "lyrify: no se detectó display (WAYLAND_DISPLAY/DISPLAY vacíos)\n")
	}
}

func detectDisplayServer() displayServer {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("XDG_SESSION_TYPE"))) {
	case "wayland":
		return displayWayland
	case "x11":
		return displayX11
	}
	if os.Getenv("WAYLAND_DISPLAY") != "" {
		return displayWayland
	}
	if os.Getenv("DISPLAY") != "" {
		return displayX11
	}
	return displayUnknown
}

func logDisplayChoice(server displayServer, backend, reason, inherited string) {
	if inherited == "" {
		fmt.Fprintf(os.Stderr, "lyrify: sesión=%s → GDK_BACKEND=%s (%s)\n", server, backend, reason)
		return
	}
	fmt.Fprintf(os.Stderr, "lyrify: sesión=%s → GDK_BACKEND=%s (%s; heredado era %q)\n",
		server, backend, reason, inherited)
}
