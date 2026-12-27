package appicon

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
)

//go:embed tray.png icon.png icon.ico
var files embed.FS

// ICOBytes returns the Windows .ico embedded in the binary.
func ICOBytes() []byte {
	b, err := files.ReadFile("icon.ico")
	if err != nil {
		return nil
	}
	return b
}

// EnsureUserIcons writes bundled icons under ~/.local/share/lyrify/icons.
func EnsureUserIcons() (trayPath string, err error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	// Prefer XDG data for icons.
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		data = filepath.Join(home, ".local", "share")
	}
	iconDir := filepath.Join(data, "lyrify", "icons")
	if err := os.MkdirAll(iconDir, 0o755); err != nil {
		return "", err
	}
	for _, name := range []string{"tray.png", "icon.png"} {
		b, err := files.ReadFile(name)
		if err != nil {
			return "", err
		}
		dest := filepath.Join(iconDir, name)
		if err := os.WriteFile(dest, b, 0o644); err != nil {
			return "", err
		}
	}
	_ = dir
	// Bandeja: círculo verde recortado con glifo negro (mejor contraste a ~22 px).
	return filepath.Join(iconDir, "tray.png"), nil
}

// MustTrayPath returns tray icon path or empty on failure.
func MustTrayPath() string {
	p, err := EnsureUserIcons()
	if err != nil {
		fmt.Fprintf(os.Stderr, "lyrify: iconos: %v\n", err)
		return ""
	}
	return p
}
