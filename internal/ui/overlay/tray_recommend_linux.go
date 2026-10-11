//go:build linux

package overlay

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// RecommendedTrayPackage suggests an apt package for the running Ubuntu (20–26).
func RecommendedTrayPackage() string {
	ver := ubuntuVersionID()
	major, minor := parseUbuntuVersion(ver)
	switch {
	case major > 25 || (major == 25 && minor >= 10):
		return "libayatana-appindicator-glib2"
	case major >= 21:
		return "libayatana-appindicator3-1"
	case major == 20:
		return "libappindicator3-1"
	default:
		return "libayatana-appindicator3-1"
	}
}

// RecommendedTrayDevPackage is the -dev package needed to rebuild with tray support.
func RecommendedTrayDevPackage() string {
	ver := ubuntuVersionID()
	major, minor := parseUbuntuVersion(ver)
	switch {
	case major > 25 || (major == 25 && minor >= 10):
		return "libayatana-appindicator-glib-dev"
	case major >= 21:
		return "libayatana-appindicator3-dev"
	case major == 20:
		return "libappindicator3-dev"
	default:
		return "libayatana-appindicator3-dev"
	}
}

func ubuntuVersionID() string {
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "VERSION_ID=") {
			return strings.Trim(strings.TrimPrefix(line, "VERSION_ID="), `"`)
		}
	}
	return ""
}

func parseUbuntuVersion(v string) (major, minor int) {
	parts := strings.Split(v, ".")
	if len(parts) >= 1 {
		major, _ = strconv.Atoi(parts[0])
	}
	if len(parts) >= 2 {
		minor, _ = strconv.Atoi(parts[1])
	}
	return major, minor
}

func logTrayBackend() {
	id := CTrayBackendID()
	fmt.Fprintf(os.Stderr, "lyrify: backend de bandeja compilado = %s\n", id)
	if id == "none" {
		fmt.Fprintf(os.Stderr,
			"lyrify: para habilitar icono de bandeja: sudo apt install %s && make build\n",
			RecommendedTrayDevPackage())
	}
}
