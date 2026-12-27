//go:build !linux

package overlay

import "fmt"

// RequestQuit is Linux-only: the daemon D-Bus lives with the overlay.
func RequestQuit() error {
	return fmt.Errorf("daemon: solo disponible en Linux")
}

// TryOpenSettings is Linux-only.
func TryOpenSettings() bool {
	return false
}
