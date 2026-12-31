//go:build linux

package overlay

import "testing"

func TestParseUbuntuVersion(t *testing.T) {
	major, minor := parseUbuntuVersion("24.04")
	if major != 24 || minor != 4 {
		t.Fatalf("24.04 → %d.%d", major, minor)
	}
	major, minor = parseUbuntuVersion("")
	if major != 0 || minor != 0 {
		t.Fatalf("vacío → %d.%d", major, minor)
	}
}

func TestUILangPrefRoundTrip(t *testing.T) {
	if uiLangPrefIndex("es") != 1 || uiLangPrefFromIndex(1) != "es" {
		t.Fatal("es")
	}
	if uiLangPrefIndex("en") != 2 || uiLangPrefFromIndex(2) != "en" {
		t.Fatal("en")
	}
	if uiLangPrefIndex("auto") != 0 {
		t.Fatal("auto")
	}
}

func TestRecommendedTrayPackage(t *testing.T) {
	pkg := RecommendedTrayPackage()
	if pkg == "" {
		t.Fatal("paquete de bandeja vacío")
	}
	if RecommendedTrayDevPackage() == "" {
		t.Fatal("paquete -dev vacío")
	}
}
