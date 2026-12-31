package wintray

import "testing"

func TestSetWindowOptionsAndOpenSettings(t *testing.T) {
	called := false
	SetWindowOptions(func() { called = true })
	OpenSettings()
	if !called {
		t.Fatal("OpenSettings no llamó al opener de la ventana")
	}
	SetWindowOptions(nil)
	OpenSettings()
	stop := Start(Handler{})
	stop()
	OpenSettingsAndWait()
}
