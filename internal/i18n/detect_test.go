package i18n

import "testing"

func TestLocaleToUI(t *testing.T) {
	cases := map[string]string{
		"es_AR.UTF-8": "es",
		"es":          "es",
		"en_US.utf8":  "en",
		"C":           "",
		"":            "",
		"fr_FR":       "",
		"es:en":       "es",
	}
	for in, want := range cases {
		if got := localeToUI(in); got != want {
			t.Fatalf("%q → %q, want %q", in, got, want)
		}
	}
}

func TestNormalizeAndResolveUIPref(t *testing.T) {
	if NormalizeUIPref("") != UILangAuto || NormalizeUIPref("auto") != UILangAuto {
		t.Fatal("empty/auto")
	}
	if NormalizeUIPref("ES") != "es" || NormalizeUIPref("english") != "en" {
		t.Fatal("explicit langs")
	}
	t.Setenv("LC_ALL", "es_AR.UTF-8")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	t.Setenv("LANGUAGE", "")
	if ResolveUILang("auto") != "es" {
		t.Fatalf("auto → %s", ResolveUILang("auto"))
	}
	if ResolveUILang("en") != "en" {
		t.Fatal("explicit en should win over OS")
	}
	t.Setenv("LC_ALL", "C")
	t.Setenv("LC_MESSAGES", "C")
	t.Setenv("LANG", "C")
	if plat := detectOSLanguagePlatform(); plat != "" {
		if DetectOSLanguage() != plat {
			t.Fatalf("platform locale %s, got %s", plat, DetectOSLanguage())
		}
	} else if DetectOSLanguage() != "en" {
		t.Fatalf("fallback want en, got %s", DetectOSLanguage())
	}
}

func TestLangIDToUI(t *testing.T) {
	if langIDToUI(0x0c0a) != "es" { // es-ES
		t.Fatal("spanish LANGID")
	}
	if langIDToUI(0x0409) != "en" { // en-US
		t.Fatal("english LANGID")
	}
	if langIDToUI(0x040c) != "" { // fr-FR
		t.Fatal("unsupported LANGID")
	}
}

func TestSetLanguageAuto(t *testing.T) {
	t.Setenv("LC_ALL", "es_AR.UTF-8")
	SetLanguage(UILangAuto)
	if Language() != ES {
		t.Fatalf("auto → %s", Language())
	}
	SetLanguage("en")
	if Language() != EN {
		t.Fatalf("en → %s", Language())
	}
	SetLanguage("en")
}
