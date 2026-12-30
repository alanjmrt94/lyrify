//go:build !linux

package overlay

// RequestQuit is a no-op outside Linux: Windows uses the tray/window process.
func RequestQuit() error {
	return nil
}

// TryOpenSettings is Linux-only.
func TryOpenSettings() bool {
	return false
}
