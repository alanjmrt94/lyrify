package deps

import (
	"strings"
	"testing"
)

func TestAptInstallHintAndSummary(t *testing.T) {
	findings := []Finding{
		{ID: "gtk3", Critical: true, Package: "libgtk-3-0", Message: "Falta GTK3"},
		{ID: "gtk3-dup", Critical: true, Package: "libgtk-3-0", Message: "duplicado"},
		{ID: "x11", Package: "libx11-6", Message: "Falta X11"},
	}
	if AptInstallHint(nil) != "" {
		t.Fatal("sin findings el hint debe quedar vacío")
	}
	if SummaryText(nil) != "" {
		t.Fatal("sin findings el resumen debe quedar vacío")
	}
	hint := AptInstallHint(findings)
	sum := SummaryText(findings)
	if hint != "" {
		if !strings.Contains(hint, "libgtk-3-0") || !strings.Contains(hint, "libx11-6") {
			t.Fatalf("hint=%q", hint)
		}
		if strings.Count(hint, "libgtk-3-0") != 1 {
			t.Fatalf("paquete duplicado en hint=%q", hint)
		}
		if !strings.Contains(sum, "crítico") || !strings.Contains(sum, "Sugerido:") {
			t.Fatalf("summary=%q", sum)
		}
	}
	_ = CheckUbuntu()
}
