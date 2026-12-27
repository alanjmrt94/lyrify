//go:build !windows

package wintray

func openNativeSettings() {}

// OpenSettingsAndWait is a no-op outside Windows.
func OpenSettingsAndWait() {}
