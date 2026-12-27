// Package wintray muestra el icono de bandeja en Windows (clic derecho: Opciones / Salir).
package wintray

import "sync"

// Handler receives tray menu actions.
type Handler struct {
	OnOptions func()
	OnQuit    func()
}

var (
	windowMu      sync.Mutex
	windowOptions func()
)

// SetWindowOptions registers the Wails settings opener while the window is alive.
func SetWindowOptions(fn func()) {
	windowMu.Lock()
	windowOptions = fn
	windowMu.Unlock()
}

func currentWindowOptions() func() {
	windowMu.Lock()
	defer windowMu.Unlock()
	return windowOptions
}

// OpenSettings shows the window panel when available, otherwise the native dialog.
func OpenSettings() {
	if fn := currentWindowOptions(); fn != nil {
		fn()
		return
	}
	openNativeSettings()
}
