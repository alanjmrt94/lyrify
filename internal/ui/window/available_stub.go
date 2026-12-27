//go:build !wails

package window

// Available reports whether this binary includes the Wails window.
func Available() bool { return false }
