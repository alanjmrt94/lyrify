package appicon

import (
	"os"
	"path/filepath"
	"testing"
)

func TestICOBytes(t *testing.T) {
	b := ICOBytes()
	if len(b) < 4 {
		t.Fatalf("ico demasiado corto: %d", len(b))
	}
}

func TestEnsureUserIcons(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dir)
	tray, err := EnsureUserIcons()
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(dir, "lyrify", "icons", "tray.png")
	if tray != want {
		t.Fatalf("tray=%q want %q", tray, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "lyrify", "icons", "icon.png")); err != nil {
		t.Fatal(err)
	}
	if MustTrayPath() != want {
		t.Fatalf("MustTrayPath=%q", MustTrayPath())
	}
}
