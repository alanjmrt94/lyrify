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
