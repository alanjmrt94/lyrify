//go:build linux

package deps

import (
	"fmt"
	"os/exec"
	"strings"
)

// Finding describes a missing or recommended package.
type Finding struct {
	ID       string
	Critical bool
	Package  string
	Message  string
}

// CheckUbuntu looks for GTK/tray build-time libraries used at runtime.
func CheckUbuntu() []Finding {
	var out []Finding
	checks := []struct {
		id, pkg, pc string
		critical    bool
		msgES       string
	}{
		{"gtk3", "libgtk-3-0", "gtk+-3.0", true, "Falta GTK3 (necesario para el overlay)."},
		{"x11", "libx11-6", "x11", false, "Falta X11; en Wayland el overlay usa XWayland."},
		{"ayatana-glib", "libayatana-appindicator-glib1", "ayatana-appindicator-glib", false, "Bandeja moderna (ayatana-glib) no detectada."},
		{"ayatana3", "libayatana-appindicator3-1", "ayatana-appindicator3-0.1", false, "Bandeja Ayatana3 no detectada."},
		{"appindicator", "libappindicator3-1", "appindicator3-0.1", false, "Bandeja legacy appindicator3 no detectada."},
	}
	for _, c := range checks {
		if pkgConfigExists(c.pc) {
			continue
		}
		out = append(out, Finding{
			ID:       c.id,
			Critical: c.critical,
			Package:  c.pkg,
			Message:  c.msgES,
		})
	}
	// Tray soft: only warn if NONE of the tray pcs exist.
	hasTray := pkgConfigExists("ayatana-appindicator-glib") ||
		pkgConfigExists("ayatana-appindicator3-0.1") ||
		pkgConfigExists("appindicator3-0.1")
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

func pkgConfigExists(name string) bool {
	cmd := exec.Command("pkg-config", "--exists", name)
	return cmd.Run() == nil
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
