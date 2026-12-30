//go:build linux

package deps

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Finding describes a missing or recommended package.
type Finding struct {
	ID       string
	Critical bool
	Package  string
	Message  string
}

// CheckUbuntu looks for GTK/tray runtime libraries (not -dev / pkg-config).
func CheckUbuntu() []Finding {
	var out []Finding
	checks := []struct {
		id, pkg, soname string
		critical        bool
		msgES           string
	}{
		{"gtk3", "libgtk-3-0", "libgtk-3.so.0", true, "Falta GTK3 (necesario para el overlay)."},
		{"x11", "libx11-6", "libX11.so.6", false, "Falta X11; en Wayland el overlay usa XWayland."},
		{"ayatana-glib", "libayatana-appindicator-glib1", "libayatana-appindicator-glib.so", false, "Bandeja moderna (ayatana-glib) no detectada."},
		{"ayatana3", "libayatana-appindicator3-1", "libayatana-appindicator3.so.1", false, "Bandeja Ayatana3 no detectada."},
		{"appindicator", "libappindicator3-1", "libappindicator3.so.1", false, "Bandeja legacy appindicator3 no detectada."},
	}
	for _, c := range checks {
		if runtimeLibExists(c.soname) {
			continue
		}
		out = append(out, Finding{
			ID:       c.id,
			Critical: c.critical,
			Package:  c.pkg,
			Message:  c.msgES,
		})
	}
	hasTray := runtimeLibExists("libayatana-appindicator-glib.so") ||
		runtimeLibExists("libayatana-appindicator3.so.1") ||
		runtimeLibExists("libappindicator3.so.1")
	if hasTray {
		filtered := out[:0]
		for _, f := range out {
			if strings.HasPrefix(f.ID, "ayatana") || f.ID == "appindicator" {
				continue
			}
			filtered = append(filtered, f)
		}
		out = filtered
	}
	return out
}

func runtimeLibExists(soname string) bool {
	if soname == "" {
		return false
	}
	if ldconfigHas(soname) {
		return true
	}
	dirs := []string{
		"/lib", "/lib64", "/usr/lib", "/usr/lib64",
		"/lib/x86_64-linux-gnu", "/usr/lib/x86_64-linux-gnu",
		"/lib/aarch64-linux-gnu", "/usr/lib/aarch64-linux-gnu",
	}
	for _, dir := range dirs {
		matches, err := filepath.Glob(filepath.Join(dir, soname+"*"))
		if err == nil && len(matches) > 0 {
			return true
		}
		if _, err := os.Stat(filepath.Join(dir, soname)); err == nil {
			return true
		}
	}
	return false
}

func ldconfigHas(soname string) bool {
	cmd := exec.Command("ldconfig", "-p")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), soname)
}

// AptInstallHint builds a suggested apt command for findings.
func AptInstallHint(findings []Finding) string {
	seen := map[string]bool{}
	var pkgs []string
	for _, f := range findings {
		if f.Package == "" || seen[f.Package] {
			continue
		}
		seen[f.Package] = true
		pkgs = append(pkgs, f.Package)
	}
	if len(pkgs) == 0 {
		return ""
	}
	return "sudo apt install " + strings.Join(pkgs, " ")
}

// SummaryText returns a short Spanish summary for settings.
func SummaryText(findings []Finding) string {
	if len(findings) == 0 {
		return ""
	}
	var b strings.Builder
	for _, f := range findings {
		tag := "aviso"
		if f.Critical {
			tag = "crítico"
		}
		fmt.Fprintf(&b, "• [%s] %s (%s)\n", tag, f.Message, f.Package)
	}
	if hint := AptInstallHint(findings); hint != "" {
		fmt.Fprintf(&b, "\nSugerido: %s", hint)
	}
	return strings.TrimSpace(b.String())
}
